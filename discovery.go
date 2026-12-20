package net

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

// DiscoveryBeacon announces this node on the LAN via UDP broadcast and logs
// remote beacons it hears. It does not join discovered peers to the mesh —
// ListenForPeers logs them, and the caller decides what to do. Use
// GetDiscoveryBeacon for the process-wide instance.
// Set Presence before StartBroadcasting to replace the built-in UDP beacon
// with a pluggable strategy (see StaticPresence).
type DiscoveryBeacon struct {
	Active bool

	// Presence, if set, replaces the built-in UDP broadcast. Nil keeps the
	// default LAN UDP beacon on 255.255.255.255:9999.
	Presence Presence

	mu           sync.Mutex
	broadcasting bool
	conn         *net.UDPConn
}

var (
	beaconInstance *DiscoveryBeacon
	beaconOnce     sync.Once
)

// GetDiscoveryBeacon returns the shared beacon. Previously it returned a new
// instance per call, so Active/broadcast state could never be observed or
// stopped coherently.
func GetDiscoveryBeacon() *DiscoveryBeacon {
	beaconOnce.Do(func() { beaconInstance = &DiscoveryBeacon{Active: true} })
	return beaconInstance
}

// IsBroadcasting reports whether the broadcast goroutine is running.
func (db *DiscoveryBeacon) IsBroadcasting() bool {
	if db == nil {
		return false
	}
	if db.Presence != nil {
		return db.Presence.IsRunning()
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.broadcasting
}

// StartBroadcasting pings the network so other BQt nodes can find us.
// Idempotent: repeat calls while broadcasting are no-ops. A failed dial is
// logged and leaves the beacon stopped instead of panicking on a nil conn.
// With Presence set this delegates to it and binds no socket.
func (db *DiscoveryBeacon) StartBroadcasting(port int) {
	if db == nil {
		return
	}
	if db.Presence != nil {
		db.Presence.Start(port)
		db.mu.Lock()
		db.Active = db.Presence.IsRunning()
		db.mu.Unlock()
		return
	}
	db.mu.Lock()
	if db.broadcasting {
		db.mu.Unlock()
		return
	}
	addr, err := net.ResolveUDPAddr("udp", "255.255.255.255:9999")
	if err != nil {
		db.mu.Unlock()
		log.Printf("OMNICLOUD Go: discovery resolve failed: %v", err)
		return
	}
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil || conn == nil {
		db.mu.Unlock()
		log.Printf("OMNICLOUD Go: discovery dial failed: %v", err)
		return
	}
	db.conn = conn
	db.broadcasting = true
	db.Active = true
	db.mu.Unlock()

	go func() {
		for db.IsBroadcasting() {
			conn.Write([]byte(fmt.Sprintf("OMNI_NODE:%d", port)))
			time.Sleep(5 * time.Second)
		}
	}()
	log.Println("OMNICLOUD Go: Zero-Config Discovery Beacon started.")
}

// StopBroadcasting halts broadcasts and releases the socket.
func (db *DiscoveryBeacon) StopBroadcasting() {
	if db == nil {
		return
	}
	if db.Presence != nil {
		db.Presence.Stop()
		db.mu.Lock()
		db.Active = false
		db.mu.Unlock()
		return
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	db.broadcasting = false
	db.Active = false
	if db.conn != nil {
		db.conn.Close()
		db.conn = nil
	}
}

// ListenForPeers captures remote beacons and logs them. It does NOT add
// them to the mesh — joining a discovered peer is the caller's job (dial it
// and Attach). The reader goroutine exits when the socket closes or the
// beacon goes inactive; StopBroadcasting alone does not close a listener
// this method opened.
func (db *DiscoveryBeacon) ListenForPeers() {
	if db == nil {
		return
	}
	addr, _ := net.ResolveUDPAddr("udp", ":9999")
	conn, err := net.ListenUDP("udp", addr)
	if err != nil || conn == nil {
		log.Printf("OMNICLOUD Go: discovery listen failed: %v", err)
		return
	}
	go func() {
		defer conn.Close()
		buf := make([]byte, 1024)
		for db.Active {
			n, remoteAddr, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			log.Printf("OMNICLOUD Go: Discovered remote peer at %s -> %s", remoteAddr, string(buf[:n]))
		}
	}()
}
