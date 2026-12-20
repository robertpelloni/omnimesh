package net

import (
	"encoding/json"
	"errors"
	"sync"
)

// PeerLink is a bidirectional JSON message pipe to one peer. The WebSocket
// transport's *websocket.Conn satisfies it unchanged, so MeshNode can hold
// either. MemPipe returns an in-memory implementation so mesh tests run
// without sockets; a future QUIC link (IDEAS.md NAT notes) drops in behind
// the same three methods.
type PeerLink interface {
	// ReadJSON blocks until the next message arrives and decodes it into v.
	// It returns an error once the link is closed or broken.
	ReadJSON(v interface{}) error
	// WriteJSON encodes v as JSON and sends it to the peer. It blocks when
	// the transport's send window is full, the same as a real socket.
	WriteJSON(v interface{}) error
	// Close tears the link down. Safe to call more than once. Either end may
	// close; the other end's ReadJSON and WriteJSON unblock with ErrLinkClosed.
	Close() error
}

// ErrLinkClosed is returned by a PeerLink after either end has closed it.
var ErrLinkClosed = errors.New("peer link closed")

// memLink is one end of an in-memory PeerLink pair. Messages written on one
// end are JSON-encoded and become readable on the other — the same wire
// shape as the WebSocket transport, so tests exercise the real decode path.
// A shared done channel carries the close to both ends, matching a socket
// hanging up.
type memLink struct {
	in   <-chan []byte
	out  chan<- []byte
	done chan struct{}
	once *sync.Once
}

// MemPipe returns two connected in-memory PeerLinks. Writes on one become
// reads on the other. Close on either end unblocks both with ErrLinkClosed
// after any already-buffered messages are drained. The buffer is 16
// messages; WriteJSON blocks once it is full until the peer reads.
func MemPipe() (PeerLink, PeerLink) {
	a2b := make(chan []byte, 16)
	b2a := make(chan []byte, 16)
	done := make(chan struct{})
	once := new(sync.Once)
	return &memLink{in: b2a, out: a2b, done: done, once: once},
		&memLink{in: a2b, out: b2a, done: done, once: once}
}

func (m *memLink) ReadJSON(v interface{}) error {
	select {
	case data := <-m.in:
		return json.Unmarshal(data, v)
	default:
	}
	select {
	case data := <-m.in:
		return json.Unmarshal(data, v)
	case <-m.done:
		// Drain what was already sent before the hangup, like a socket's
		// receive buffer, so a Close after a Write still delivers.
		select {
		case data := <-m.in:
			return json.Unmarshal(data, v)
		default:
			return ErrLinkClosed
		}
	}
}

func (m *memLink) WriteJSON(v interface{}) error {
	// Prefer the closed state over a send that could win the select
	// against done just because the buffer has room.
	select {
	case <-m.done:
		return ErrLinkClosed
	default:
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	select {
	case m.out <- data:
		return nil
	case <-m.done:
		return ErrLinkClosed
	}
}

func (m *memLink) Close() error {
	m.once.Do(func() { close(m.done) })
	return nil
}
