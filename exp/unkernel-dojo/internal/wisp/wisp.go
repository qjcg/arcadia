// Package wisp is a Wisp v1 proxy
// (https://github.com/MercuryWorkshop/wisp-protocol). unkernel's browser
// network backend speaks this protocol: the guest's DNS lookup is answered
// with a stand-in address, and the TCP handshake carries the original
// hostname. This server resolves that name and opens the socket.
//
// Packet: type u8, stream id u32le, payload.
//
//	1 CONNECT  payload: type u8 (1 = TCP), port u16le, hostname
//	2 DATA
//	3 CONTINUE payload: u32le packet credit
//	4 CLOSE    payload: reason u8 (2 = clean)
package wisp

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/coder/websocket"
)

const (
	typeConnect  = 1
	typeData     = 2
	typeContinue = 3
	typeClose    = 4
)

// Close reasons.
const (
	CloseClean       = 2
	CloseNet         = 3
	CloseInvalid     = 65
	CloseUnreachable = 66
	CloseTimeout     = 67
	CloseRefused     = 68
)

const (
	credit      = 4096
	connectWait = 20 * time.Second
	chunk       = 32 * 1024
)

// Handler upgrades a request to a WebSocket and proxies its streams.
type Handler struct {
	// Dial opens the outbound connection; nil means a net.Dialer.
	Dial func(ctx context.Context, network, addr string) (net.Conn, error)
	// Logf logs connections; nil means log.Printf.
	Logf func(format string, args ...any)
}

func packet(typ byte, id uint32, payload []byte) []byte {
	buf := make([]byte, 5+len(payload))
	buf[0] = typ
	binary.LittleEndian.PutUint32(buf[1:], id)
	copy(buf[5:], payload)
	return buf
}

func creditPacket(id uint32) []byte {
	return packet(typeContinue, id, binary.LittleEndian.AppendUint32(nil, credit))
}

// Reason maps a dial or socket error to a Wisp close reason.
func Reason(err error) byte {
	var dnsErr *net.DNSError
	var netErr net.Error
	switch {
	case errors.Is(err, syscall.ECONNREFUSED):
		return CloseRefused
	case errors.As(err, &dnsErr):
		return CloseUnreachable
	case errors.Is(err, syscall.EHOSTUNREACH), errors.Is(err, syscall.ENETUNREACH),
		errors.Is(err, syscall.ETIMEDOUT), errors.Is(err, context.DeadlineExceeded),
		errors.As(err, &netErr) && netErr.Timeout():
		return CloseTimeout
	default:
		return CloseNet
	}
}

type session struct {
	h       *Handler
	ctx     context.Context
	ws      *websocket.Conn
	mu      sync.Mutex
	streams map[uint32]*stream
}

type stream struct {
	queue    chan []byte // data for the socket; nil closes its write side
	cancel   context.CancelFunc
	mu       sync.Mutex
	finished bool
	conn     net.Conn
	end      sync.Once
}

// closeWrite asks the writer to shut the socket's write side once the
// queued data is out.
func (st *stream) closeWrite(ctx context.Context) {
	st.end.Do(func() {
		select {
		case st.queue <- nil:
		case <-ctx.Done():
		}
	})
}

// finish marks the stream done, and reports whether it was the first to.
func (st *stream) finish() bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.finished {
		return false
	}
	st.finished = true
	return true
}

func (st *stream) done() bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.finished
}

func (s *session) send(b []byte) {
	// coder/websocket allows concurrent writers.
	_ = s.ws.Write(s.ctx, websocket.MessageBinary, b)
}

func (s *session) sendClose(id uint32, reason byte) {
	s.send(packet(typeClose, id, []byte{reason}))
}

func (s *session) drop(id uint32) {
	s.mu.Lock()
	delete(s.streams, id)
	s.mu.Unlock()
}

func (h *Handler) logf(format string, args ...any) {
	if h.Logf != nil {
		h.Logf(format, args...)
		return
	}
	log.Printf(format, args...)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{CompressionMode: websocket.CompressionDisabled})
	if err != nil {
		return
	}
	ws.SetReadLimit(-1)
	ctx, cancel := context.WithCancel(r.Context())
	s := &session{h: h, ctx: ctx, ws: ws, streams: map[uint32]*stream{}}
	defer func() {
		cancel()
		s.mu.Lock()
		for _, st := range s.streams {
			st.cancel()
			st.mu.Lock()
			if st.conn != nil {
				st.conn.Close()
			}
			st.mu.Unlock()
		}
		s.streams = nil
		s.mu.Unlock()
		ws.CloseNow()
	}()
	s.send(creditPacket(0))
	for {
		_, msg, err := ws.Read(ctx)
		if err != nil {
			return
		}
		if len(msg) < 5 {
			continue
		}
		id := binary.LittleEndian.Uint32(msg[1:5])
		payload := msg[5:]
		switch msg[0] {
		case typeConnect:
			s.open(id, payload)
		case typeData:
			s.mu.Lock()
			st := s.streams[id]
			s.mu.Unlock()
			if st == nil || st.done() {
				continue
			}
			select {
			case st.queue <- payload:
			case <-ctx.Done():
				return
			}
			s.send(creditPacket(id))
		case typeClose:
			s.mu.Lock()
			st := s.streams[id]
			s.mu.Unlock()
			if st == nil {
				continue
			}
			st.finish()
			st.closeWrite(ctx)
		}
	}
}

func (s *session) open(id uint32, payload []byte) {
	if id == 0 || len(payload) < 3 || payload[0] != 1 {
		s.sendClose(id, CloseInvalid)
		return
	}
	port := binary.LittleEndian.Uint16(payload[1:3])
	host := string(payload[3:])
	if host == "" || port == 0 {
		s.sendClose(id, CloseInvalid)
		return
	}
	ctx, cancel := context.WithCancel(s.ctx)
	// The queue holds a full credit's worth of packets, so the client never
	// blocks the session while it stays within its credit.
	st := &stream{queue: make(chan []byte, credit+1), cancel: cancel}
	s.mu.Lock()
	s.streams[id] = st
	s.mu.Unlock()
	addr := net.JoinHostPort(host, strconv.Itoa(int(port)))
	go s.run(ctx, id, st, addr)
}

func (s *session) run(ctx context.Context, id uint32, st *stream, addr string) {
	defer st.cancel()
	defer s.drop(id)
	dial := s.h.Dial
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	dctx, dcancel := context.WithTimeout(ctx, connectWait)
	conn, err := dial(dctx, "tcp", addr)
	dcancel()
	if err != nil {
		if st.finish() && ctx.Err() == nil {
			s.h.logf("[wisp] %s %v", addr, err)
			s.sendClose(id, Reason(err))
		}
		return
	}
	defer conn.Close()
	if tcp, ok := conn.(*net.TCPConn); ok {
		_ = tcp.SetNoDelay(true)
	}
	st.mu.Lock()
	st.conn = conn
	st.mu.Unlock()
	s.h.logf("[wisp] %s", addr)

	// Guest to socket. Data sent before the connection opened was queued.
	written := make(chan struct{})
	go func() {
		defer close(written)
		for {
			select {
			case b := <-st.queue:
				if b == nil {
					if cw, ok := conn.(interface{ CloseWrite() error }); ok {
						_ = cw.CloseWrite()
					}
					return
				}
				if _, err := conn.Write(b); err != nil {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	// Socket to guest.
	buf := make([]byte, chunk)
	for {
		n, err := conn.Read(buf)
		if n > 0 {
			s.send(packet(typeData, id, buf[:n]))
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				if st.finish() {
					s.sendClose(id, CloseClean)
				}
				// The guest may still be writing (half-open); wait for its
				// CLOSE, or the session's end, before tearing down.
				select {
				case <-written:
				case <-ctx.Done():
				}
				return
			}
			if st.finish() && ctx.Err() == nil {
				s.h.logf("[wisp] %s %v", addr, err)
				s.sendClose(id, Reason(err))
			}
			return
		}
	}
}
