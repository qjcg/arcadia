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

	ts := httptest.NewServer(&Handler{Logf: t.Logf, AllowPrivate: true})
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

	ts := httptest.NewServer(&Handler{Logf: t.Logf, AllowPrivate: true})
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

func TestPublic(t *testing.T) {
	for addr, want := range map[string]bool{
		"93.184.215.14": true, "2606:2800:21f:cb07:6820:80da:af6b:8b2c": true, "1.1.1.1": true,
		"127.0.0.1": false, "::1": false, "10.1.2.3": false, "172.16.0.1": false, "192.168.1.1": false,
		"169.254.169.254": false, "fe80::1": false, "fd00::1": false, "100.100.100.100": false,
		"0.0.0.0": false, "::": false, "224.0.0.1": false, "255.255.255.255": false,
		"198.18.0.5": false, "::ffff:127.0.0.1": false, "::ffff:10.0.0.1": false,
	} {
		if got := Public(net.ParseIP(addr)); got != want {
			t.Errorf("Public(%s) = %v, want %v", addr, got, want)
		}
	}
}

// dialWisp opens a session on h and reads the initial credit.
func dialWisp(t *testing.T, h *Handler) (*websocket.Conn, context.Context) {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(ts.URL, "http")+"/wisp/", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ws.CloseNow() })
	_, _, _ = ws.Read(ctx)
	return ws, ctx
}

func closeReason(t *testing.T, ctx context.Context, ws *websocket.Conn, id uint32) byte {
	t.Helper()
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

// TestPrivateRefused checks that a default handler will not dial the host,
// by address or by a name that resolves to it.
func TestPrivateRefused(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	accepted := make(chan struct{}, 1)
	go func() {
		if c, err := ln.Accept(); err == nil {
			accepted <- struct{}{}
			c.Close()
		}
	}()
	port := uint16(ln.Addr().(*net.TCPAddr).Port)
	ws, ctx := dialWisp(t, &Handler{Logf: t.Logf})
	for id, host := range map[uint32]string{1: "127.0.0.1", 2: "localhost"} {
		_ = ws.Write(ctx, websocket.MessageBinary, connect(id, port, host))
		if r := closeReason(t, ctx, ws, id); r != CloseUnreachable {
			t.Errorf("%s: reason %d, want %d", host, r, CloseUnreachable)
		}
	}
	select {
	case <-accepted:
		t.Fatal("the proxy connected to a loopback address")
	default:
	}
}

// TestLimits checks the stream cap and the packet size limit.
func TestLimits(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			defer c.Close()
		}
	}()
	port := uint16(ln.Addr().(*net.TCPAddr).Port)
	ws, ctx := dialWisp(t, &Handler{Logf: t.Logf, AllowPrivate: true, MaxStreams: 2, MaxMessage: 64})
	for id := uint32(1); id <= 2; id++ {
		_ = ws.Write(ctx, websocket.MessageBinary, connect(id, port, "127.0.0.1"))
	}
	_ = ws.Write(ctx, websocket.MessageBinary, connect(3, port, "127.0.0.1"))
	if r := closeReason(t, ctx, ws, 3); r != CloseInvalid {
		t.Errorf("third stream: reason %d, want %d", r, CloseInvalid)
	}
	// A packet over the limit ends the session.
	_ = ws.Write(ctx, websocket.MessageBinary, packet(typeData, 1, bytes.Repeat([]byte("x"), 100)))
	for {
		if _, _, err := ws.Read(ctx); err != nil {
			break
		}
	}
	if ctx.Err() != nil {
		t.Fatal("the session stayed open after an oversized packet")
	}
}
