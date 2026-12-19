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

// MeshNode is a peer-to-peer WebSocket mesh node. Use GetMeshNode for the
// process-wide instance; the zero value is not usable as a live node.
type MeshNode struct {
	mu      sync.Mutex
	peers   map[*websocket.Conn]bool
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
	nodeOnce.Do(func() { nodeInstance = &MeshNode{peers: make(map[*websocket.Conn]bool)} })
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
		mn.peers = make(map[*websocket.Conn]bool)
	}
	mn.mu.Unlock()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil { return }
		mn.mu.Lock(); mn.peers[conn] = true; mn.mu.Unlock()
		defer func() { mn.mu.Lock(); delete(mn.peers, conn); mn.mu.Unlock(); conn.Close() }()

		for {
			var msg map[string]interface{}
			if err := conn.ReadJSON(&msg); err != nil { break }
			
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
	})
	go http.ListenAndServe(":"+port, mux)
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
