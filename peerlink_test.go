package net

import (
	"testing"
)

func TestMemPipeRoundTrip(t *testing.T) {
	a, b := MemPipe()
	defer a.Close()
	defer b.Close()

	if err := a.WriteJSON(map[string]any{"type": "ping", "n": float64(1)}); err != nil {
		t.Fatalf("write on a: %v", err)
	}
	var got map[string]any
	if err := b.ReadJSON(&got); err != nil {
		t.Fatalf("read on b: %v", err)
	}
	if got["type"] != "ping" || got["n"] != float64(1) {
		t.Fatalf("a→b mismatch: %+v", got)
	}

	if err := b.WriteJSON(map[string]any{"type": "pong"}); err != nil {
		t.Fatalf("write on b: %v", err)
	}
	if err := a.ReadJSON(&got); err != nil {
		t.Fatalf("read on a: %v", err)
	}
	if got["type"] != "pong" {
		t.Fatalf("b→a mismatch: %+v", got)
	}
}

func TestMemPipeCloseUnblocksPeer(t *testing.T) {
	a, b := MemPipe()
	if err := a.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	var got map[string]any
	if err := b.ReadJSON(&got); err != ErrLinkClosed {
		t.Fatalf("expected ErrLinkClosed on read, got %v", err)
	}
	if err := b.WriteJSON(map[string]any{"type": "x"}); err != ErrLinkClosed {
		t.Fatalf("expected ErrLinkClosed on write, got %v", err)
	}
	// Second close is a no-op, not a panic.
	if err := a.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
}

// TestMemPipeCloseAfterWriteStillDelivers pins the drain-on-close behavior:
// a Close after a Write must not eat the buffered message, matching a
// socket's receive buffer.
func TestMemPipeCloseAfterWriteStillDelivers(t *testing.T) {
	a, b := MemPipe()
	if err := a.WriteJSON(map[string]any{"type": "last"}); err != nil {
		t.Fatalf("write: %v", err)
	}
	a.Close()
	var got map[string]any
	if err := b.ReadJSON(&got); err != nil {
		t.Fatalf("expected buffered message to survive close, got %v", err)
	}
	if got["type"] != "last" {
		t.Fatalf("unexpected payload: %+v", got)
	}
	if err := b.ReadJSON(&got); err != ErrLinkClosed {
		t.Fatalf("expected ErrLinkClosed after drain, got %v", err)
	}
}
