package net

import (
	"sync"
	"testing"
	"time"
)

func TestGetMeshNodeReturnsSingleton(t *testing.T) {
	a := GetMeshNode()
	b := GetMeshNode()
	if a == nil || b == nil {
		t.Fatal("expected mesh node singleton instances to be non-nil")
	}
	if a != b {
		t.Fatal("expected GetMeshNode to return the same singleton instance")
	}
}

func TestMeshNodeBroadcastWithNoPeersDoesNotPanic(t *testing.T) {
	mn := &MeshNode{peers: make(map[PeerLink]bool)}
	mn.Broadcast(map[string]any{"type": "ping"})
}

func TestMeshNodePeerCount(t *testing.T) {
	mn := &MeshNode{peers: make(map[PeerLink]bool)}
	if mn.PeerCount() != 0 {
		t.Fatalf("expected 0 peers, got %d", mn.PeerCount())
	}
	var nilNode *MeshNode
	if nilNode.PeerCount() != 0 {
		t.Fatal("nil node must report 0")
	}
}

func TestMeshNodeStartNodeIdempotent(t *testing.T) {
	mn := &MeshNode{}
	mn.StartNode("0", nil, nil)
	mn.StartNode("0", nil, nil)
	running, port := mn.IsRunning()
	if !running || port != "0" {
		t.Fatalf("want running on port 0, got %v/%q", running, port)
	}
}

func TestAttachRejectsNil(t *testing.T) {
	mn := &MeshNode{peers: make(map[PeerLink]bool)}
	mn.Attach(nil, nil)
	if mn.PeerCount() != 0 {
		t.Fatal("nil link must not register")
	}
}

// TestAttachBroadcastDelivery is the seam's proof: a MemPipe peer reaches
// the same Broadcast path the WebSocket transport uses, with no sockets.
func TestAttachBroadcastDelivery(t *testing.T) {
	mn := &MeshNode{peers: make(map[PeerLink]bool)}
	a, b := MemPipe()
	done := make(chan struct{})
	go func() { mn.Attach(a, nil); close(done) }()

	waitPeers(t, mn, 1)
	mn.Broadcast(map[string]any{"type": "ping", "n": float64(7)})

	var got map[string]any
	if err := b.ReadJSON(&got); err != nil {
		t.Fatalf("expected peer to receive broadcast, got %v", err)
	}
	if got["type"] != "ping" || got["n"] != float64(7) {
		t.Fatalf("unexpected payload: %+v", got)
	}

	if err := b.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	<-done
	if mn.PeerCount() != 0 {
		t.Fatalf("expected peer unregistered after hangup, got %d", mn.PeerCount())
	}
}

func TestAttachCursorDispatch(t *testing.T) {
	fired := make(chan struct{})
	var mu sync.Mutex
	var gotID string
	var gotX, gotY float64
	prev := OnCursorUpdate
	OnCursorUpdate = func(deviceID string, x, y float64) {
		mu.Lock()
		gotID, gotX, gotY = deviceID, x, y
		mu.Unlock()
		close(fired)
	}
	defer func() { OnCursorUpdate = prev }()

	mn := &MeshNode{peers: make(map[PeerLink]bool)}
	a, b := MemPipe()
	done := make(chan struct{})
	go func() { mn.Attach(a, nil); close(done) }()
	waitPeers(t, mn, 1)

	if err := b.WriteJSON(map[string]any{"type": "cursor", "deviceId": "kb1", "x": 1.5, "y": -2.5}); err != nil {
		t.Fatalf("write: %v", err)
	}
	awaitSignal(t, fired, "cursor dispatch")

	mu.Lock()
	id, x, y := gotID, gotX, gotY
	mu.Unlock()
	if id != "net-kb1" || x != 1.5 || y != -2.5 {
		t.Fatalf("cursor dispatch mismatch: %q %v %v", id, x, y)
	}

	b.Close()
	<-done
}

func TestAttachLedgerSync(t *testing.T) {
	fired := make(chan struct{})
	var mu sync.Mutex
	var gotPath, gotContent string
	mn := &MeshNode{peers: make(map[PeerLink]bool)}
	a, b := MemPipe()
	done := make(chan struct{})
	go func() {
		mn.Attach(a, func(p, c string) {
			mu.Lock()
			gotPath, gotContent = p, c
			mu.Unlock()
			close(fired)
		})
		close(done)
	}()
	waitPeers(t, mn, 1)

	if err := b.WriteJSON(map[string]any{"type": "ledger_update", "path": "notes.md", "content": "hello"}); err != nil {
		t.Fatalf("write: %v", err)
	}
	awaitSignal(t, fired, "ledger dispatch")

	mu.Lock()
	p, c := gotPath, gotContent
	mu.Unlock()
	if p != "notes.md" || c != "hello" {
		t.Fatalf("ledger dispatch mismatch: %q %q", p, c)
	}

	b.Close()
	<-done
}

func awaitSignal(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

func waitPeers(t *testing.T, mn *MeshNode, want int) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if mn.PeerCount() == want {
			return
		}
		time.Sleep(time.Millisecond)
	}
	if got := mn.PeerCount(); got != want {
		t.Fatalf("expected %d peers, got %d", want, got)
	}
}
