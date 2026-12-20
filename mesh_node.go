package net

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"gioui.org/f32"
	"github.com/gorilla/websocket"
)

// CheckOrigin decides whether a WebSocket upgrade's Origin is acceptable.
// Default (nil) allows requests with no Origin (non-browser peers) and
// same-hostname Origins (port ignored — local meshes often split HTTP and
// WS across ports). Override for stricter deployments. Set to
// func(*http.Request) bool { return true } to restore the old allow-all.
var CheckOrigin func(r *http.Request) bool

// AllowPeer decides whether an incoming connection may join the mesh. It
// runs first — before both the Origin check and the WebSocket upgrade. Default
// (nil) admits every peer that passes CheckOrigin. Set to a func that
// inspects r (remote address, headers, tokens) to enforce an allowlist;
// the library does not know what a peer identity is, so the consumer
// decides. Returning false yields 403 and no upgrade.
var AllowPeer func(r *http.Request) bool

func defaultCheckOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Hostname(), requestHostname(r.Host))
}

func requestHostname(hostport string) string {
	h, _, err := net.SplitHostPort(hostport)
	if err != nil {
		return hostport
	}
	return h
}

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool {
	if CheckOrigin != nil {
		return CheckOrigin(r)
	}
	return defaultCheckOrigin(r)
}}

// OnCursorUpdate, if set, receives "cursor" messages from peers
// (deviceID is prefixed with "net-"). It replaces a direct call into an
// application input manager that existed in the original BQt tree:
// a generic mesh library must not know about any app's input system,
// so cursor handling is injected by the consumer instead.
var OnCursorUpdate func(deviceID string, x, y float64)

// MeshNode is a peer-to-peer mesh node. Use GetMeshNode for the
// process-wide instance; the zero value is not usable as a live node.
// Peers are PeerLinks — WebSocket by default, or anything else that
// satisfies the interface (see MemPipe).
type MeshNode struct {
	mu      sync.Mutex
	peers   map[PeerLink]bool
	started bool
	port    string
}

// IsRunning reports whether StartNode has taken effect, and on which port.
func (mn *MeshNode) IsRunning() (bool, string) {
	if mn == nil {
		return false, ""
	}
	mn.mu.Lock()
	defer mn.mu.Unlock()
	return mn.started, mn.port
}

var (
	nodeInstance *MeshNode
	nodeOnce     sync.Once
)

// GetMeshNode returns the process-wide mesh node.
func GetMeshNode() *MeshNode {
	nodeOnce.Do(func() { nodeInstance = &MeshNode{peers: make(map[PeerLink]bool)} })
	return nodeInstance
}

func (mn *MeshNode) StartNode(port string, spawnCallback func(string, string, f32.Point, f32.Point, bool), ledgerSync func(string, string)) {
	if mn == nil {
		return
	}
	// Guard: previously this registered on the global mux, so a second call
	// panicked on a duplicate pattern. Now idempotent with a private mux.
	mn.mu.Lock()
	if mn.started {
		mn.mu.Unlock()
		return
	}
	mn.started = true
	mn.port = port
	if mn.peers == nil {
		mn.peers = make(map[PeerLink]bool)
	}
	mn.mu.Unlock()
	mux := http.NewServeMux()
	mux.Handle("/", mn.handler(ledgerSync))
	go http.ListenAndServe(":"+port, mux)
}

// handler is the peer-facing HTTP surface: the allowlist gate, then the
// WebSocket upgrade handed to Attach. Split out from StartNode so tests can
// mount it on an ephemeral server without binding a fixed port.
func (mn *MeshNode) handler(ledgerSync func(string, string)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if AllowPeer != nil && !AllowPeer(r) {
			http.Error(w, "peer not allowed", http.StatusForbidden)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		mn.Attach(conn, ledgerSync)
	})
}

// Attach runs the peer message loop on link until the link fails, then
// unregisters it and closes it. It blocks for the life of the link; callers
// typically run it in a goroutine. The WebSocket handler calls it after the
// upgrade, so *websocket.Conn is the default transport. Any PeerLink (see
// MemPipe) can join the same mesh.
func (mn *MeshNode) Attach(link PeerLink, ledgerSync func(string, string)) {
	if mn == nil || link == nil {
		return
	}
	mn.mu.Lock()
	mn.peers[link] = true
	mn.mu.Unlock()
	defer func() { mn.mu.Lock(); delete(mn.peers, link); mn.mu.Unlock(); link.Close() }()

	for {
		var msg map[string]interface{}
		if err := link.ReadJSON(&msg); err != nil {
			break
		}

		// Comma-ok throughout: unchecked assertions on peer input used
		// to panic the handler; main passes nil callbacks.
		mType, _ := msg["type"].(string)
		if mType == "cursor" {
			dev, _ := msg["deviceId"].(string)
			x, _ := msg["x"].(float64)
			y, _ := msg["y"].(float64)
			if OnCursorUpdate != nil {
				OnCursorUpdate("net-"+dev, x, y)
			}
		} else if mType == "ledger_update" && ledgerSync != nil {
			p, _ := msg["path"].(string)
			c, _ := msg["content"].(string)
			ledgerSync(p, c)
		}
	}
}

// PeerCount reports live mesh connections (dashboard Node Health readout).
func (mn *MeshNode) PeerCount() int {
	if mn == nil {
		return 0
	}
	mn.mu.Lock()
	defer mn.mu.Unlock()
	return len(mn.peers)
}

// Broadcast sends payload as JSON to every connected peer. Safe on a nil
// node and with zero peers.
func (mn *MeshNode) Broadcast(payload interface{}) {
	if mn == nil {
		return
	}
	mn.mu.Lock(); defer mn.mu.Unlock()
	for peer := range mn.peers { peer.WriteJSON(payload) }
}
