package net

import (
	"sync"
)

// DiscoveryBeacon announces this node on the LAN and logs remote beacons it
// hears. It does not join discovered peers to the mesh — ListenForPeers logs
// them, and the caller decides what to do. Use GetDiscoveryBeacon for the
// process-wide instance. Set Presence before StartBroadcasting to replace
// the built-in UDP beacon with a pluggable strategy (see StaticPresence,
// UDPPresence).
type DiscoveryBeacon struct {
	Active bool

	// Presence, if set, replaces the built-in UDP broadcast. Nil keeps the
	// default LAN UDP beacon on 255.255.255.255:9999.
	Presence Presence

	mu  sync.Mutex
	udp *UDPPresence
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

// udpLocked returns the built-in UDPPresence, creating it on first use.
// Caller must hold db.mu.
func (db *DiscoveryBeacon) udpLocked() *UDPPresence {
	if db.udp == nil {
		db.udp = &UDPPresence{}
	}
	return db.udp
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
	return db.udpLocked().IsBroadcasting()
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
	u := db.udpLocked()
	db.mu.Unlock()
	u.StartBroadcast(port)
	db.mu.Lock()
	db.Active = u.IsBroadcasting()
	db.mu.Unlock()
}

// StopBroadcasting halts broadcasts and releases the broadcast socket. It
// does not close a listener ListenForPeers opened.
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
	u := db.udpLocked()
	db.mu.Unlock()
	u.StopBroadcast()
	db.mu.Lock()
	db.Active = false
	db.mu.Unlock()
}

// ListenForPeers captures remote beacons and logs them. It does NOT add
// them to the mesh — joining a discovered peer is the caller's job (dial it
// and Attach). The reader goroutine exits when the socket closes or the
// listener is stopped; StopBroadcasting alone does not close a listener
// this method opened.
func (db *DiscoveryBeacon) ListenForPeers() {
	if db == nil {
		return
	}
	db.mu.Lock()
	u := db.udpLocked()
	db.mu.Unlock()
	u.StartListen()
}
