package wisp

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func connect(id uint32, port uint16, host string) []byte {
	payload := []byte{1}
	payload = binary.LittleEndian.AppendUint16(payload, port)
	return packet(typeConnect, id, append(payload, host...))
}

// TestEcho opens a stream to a TCP echo server through the proxy, sends
// data, reads it back, and half-closes.
func TestEcho(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	eof := make(chan struct{})
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		_, _ = io.Copy(c, c) // echo until the client half-closes
		close(eof)
	}()

	ts := httptest.NewServer(&Handler{Logf: t.Logf})
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(ts.URL, "http")+"/wisp/", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()

	read := func() (byte, uint32, []byte) {
		_, msg, err := ws.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return msg[0], binary.LittleEndian.Uint32(msg[1:5]), msg[5:]
	}
	if typ, id, payload := read(); typ != typeContinue || id != 0 || binary.LittleEndian.Uint32(payload) != credit {
		t.Fatalf("first packet = %d %d %v, want CONTINUE 0 %d", typ, id, payload, credit)
	}
	port := uint16(ln.Addr().(*net.TCPAddr).Port)
	_ = ws.Write(ctx, websocket.MessageBinary, connect(7, port, "127.0.0.1"))
	// Sent before the dial completes: queued, then written.
	_ = ws.Write(ctx, websocket.MessageBinary, packet(typeData, 7, []byte("hello")))

	var got []byte
	sawCredit := false
	for !bytes.Equal(got, []byte("hello")) {
		typ, id, payload := read()
		switch {
		case typ == typeContinue && id == 7:
			sawCredit = true
		case typ == typeData && id == 7:
			got = append(got, payload...)
		default:
			t.Fatalf("unexpected packet %d %d %q", typ, id, payload)
		}
	}
	if !sawCredit {
		if typ, id, _ := read(); typ != typeContinue || id != 7 {
			t.Fatalf("no CONTINUE for stream 7")
		}
	}
	// Half-close: the proxy shuts the socket's write side, so the echo
	// server sees EOF.
	_ = ws.Write(ctx, websocket.MessageBinary, packet(typeClose, 7, []byte{CloseClean}))
	select {
	case <-eof:
	case <-ctx.Done():
		t.Fatal("the TCP server never saw EOF after CLOSE")
	}
}

func TestRefusedAndInvalid(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	port := uint16(ln.Addr().(*net.TCPAddr).Port)
	ln.Close() // nothing listens there now

	ts := httptest.NewServer(&Handler{Logf: t.Logf})
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(ts.URL, "http")+"/wisp", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	_, _, _ = ws.Read(ctx) // initial credit

	reason := func(id uint32) byte {
		for {
			_, msg, err := ws.Read(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if msg[0] == typeClose && binary.LittleEndian.Uint32(msg[1:5]) == id {
				return msg[5]
			}
		}
	}
	_ = ws.Write(ctx, websocket.MessageBinary, connect(0, port, "127.0.0.1"))
	if r := reason(0); r != CloseInvalid {
		t.Errorf("stream 0: reason %d, want %d", r, CloseInvalid)
	}
	_ = ws.Write(ctx, websocket.MessageBinary, connect(3, port, "127.0.0.1"))
	if r := reason(3); r != CloseRefused {
		t.Errorf("refused: reason %d, want %d", r, CloseRefused)
	}
}
