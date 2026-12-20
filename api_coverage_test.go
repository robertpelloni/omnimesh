package net

import (
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestCollectNodeHealth(t *testing.T) {
	h := collectNodeHealth()
	if h.Goroutines < 1 {
		t.Errorf("expected at least 1 goroutine, got %d", h.Goroutines)
	}
	if h.CPUUsage != 0 {
		t.Errorf("CPUUsage is reserved and must stay 0, got %v", h.CPUUsage)
	}
}

func TestStartPulse_Stop(t *testing.T) {
	before := runtime.NumGoroutine()
	stop := StartPulse()
	if stop == nil {
		t.Fatal("StartPulse must return a stop func")
	}
	// Stop is idempotent; a second call must not panic on a closed channel.
	stop()
	stop()
	// Give the pulse goroutine a moment to observe done and exit.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= before {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("pulse goroutine did not exit after stop; before=%d after=%d",
		before, runtime.NumGoroutine())
}

// ListenForPeers' failure path (port already bound) must log and return
// rather than panic. Staging that needs :9999 to be bindable first.
func TestListenForPeers_PortBusyDoesNotPanic(t *testing.T) {
	addr, err := net.ResolveUDPAddr("udp", ":9999")
	if err != nil {
		t.Skipf("cannot resolve :9999: %v", err)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		t.Skipf("cannot stage port-busy case (bind :9999 failed): %v", err)
	}
	defer conn.Close()

	db := &DiscoveryBeacon{Active: true}
	db.ListenForPeers()
}

func TestDefaultCheckOrigin(t *testing.T) {
	req := func(origin string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "http://mesh.local:8080/ws", nil)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		return r
	}
	cases := []struct {
		name   string
		origin string
		want   bool
	}{
		{"empty origin is a non-browser peer", "", true},
		{"same hostname, different port", "http://mesh.local:9999", true},
		{"same host and port", "http://mesh.local:8080", true},
		{"hostname match is case-insensitive", "http://MESH.LOCAL:1", true},
		{"different hostname is refused", "http://evil.example", false},
		{"unparseable origin is refused", "://bad", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := defaultCheckOrigin(req(c.origin)); got != c.want {
				t.Errorf("defaultCheckOrigin(origin=%q) = %v, want %v", c.origin, got, c.want)
			}
		})
	}
}

// Round-trips a real WebSocket upgrade to prove the CheckOrigin gate is
// wired end to end, not just present as a declaration.
func TestCheckOriginHookIntegration(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		conn.Close()
	}))
	defer srv.Close()
	u := "ws" + strings.TrimPrefix(srv.URL, "http")

	hdr := func(origin string) http.Header {
		h := http.Header{}
		if origin != "" {
			h.Set("Origin", origin)
		}
		return h
	}

	// Default hook (nil): same-hostname origin is accepted.
	conn, _, err := websocket.DefaultDialer.Dial(u, hdr("http://127.0.0.1:1"))
	if err != nil {
		t.Fatalf("same-hostname origin should be accepted, got %v", err)
	}
	conn.Close()

	// Default hook: different hostname is refused with a failed handshake.
	_, resp, err := websocket.DefaultDialer.Dial(u, hdr("http://evil.example"))
	if err == nil {
		t.Fatal("cross-hostname origin should be refused")
	}
	if resp != nil && resp.StatusCode != http.StatusForbidden {
		t.Errorf("refused upgrade status = %d, want %d", resp.StatusCode, http.StatusForbidden)
	}

	// Exported hook overrides the default: force-reject everything.
	old := CheckOrigin
	CheckOrigin = func(*http.Request) bool { return false }
	defer func() { CheckOrigin = old }()

	if conn, _, err := websocket.DefaultDialer.Dial(u, hdr("http://127.0.0.1:1")); err == nil {
		conn.Close()
		t.Fatal("CheckOrigin hook returning false must refuse the upgrade")
	}
}

// The peer allowlist is a second, independent gate in front of the upgrade.
// Proved end to end: nil admits, true admits, false yields 403 with no
// upgrade, and it holds even when CheckOrigin would have admitted the peer.
func TestAllowPeerHook(t *testing.T) {
	newServer := func(t *testing.T) *httptest.Server {
		t.Helper()
		mn := &MeshNode{peers: make(map[*websocket.Conn]bool)}
		srv := httptest.NewServer(mn.handler(nil))
		t.Cleanup(srv.Close)
		return srv
	}
	dial := func(u string) (*websocket.Conn, *http.Response, error) {
		h := http.Header{}
		h.Set("Origin", "http://127.0.0.1:1")
		return websocket.DefaultDialer.Dial(u, h)
	}
	wsURL := func(srv *httptest.Server) string {
		return "ws" + strings.TrimPrefix(srv.URL, "http")
	}

	// Nil hook: peer is admitted (CheckOrigin alone would also admit).
	srv := newServer(t)
	conn, _, err := dial(wsURL(srv))
	if err != nil {
		t.Fatalf("nil AllowPeer must admit, got %v", err)
	}
	conn.Close()

	// AllowPeer = true: admitted.
	old := AllowPeer
	defer func() { AllowPeer = old }()
	AllowPeer = func(*http.Request) bool { return true }

	srv = newServer(t)
	conn, _, err = dial(wsURL(srv))
	if err != nil {
		t.Fatalf("AllowPeer true must admit, got %v", err)
	}
	conn.Close()

	// AllowPeer = false: refused with 403 and no upgrade, even though
	// CheckOrigin (default) would have admitted the same request.
	AllowPeer = func(*http.Request) bool { return false }
	srv = newServer(t)
	conn, resp, err := dial(wsURL(srv))
	if err == nil {
		conn.Close()
		t.Fatal("AllowPeer false must refuse the upgrade")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		t.Errorf("refused peer status = %d, want %d", status, http.StatusForbidden)
	}
}
