package net

import "testing"

// TestUDPPresenceNilSafe proves every method is nil-safe, matching the
// house convention (nil-receiver tolerance).
func TestUDPPresenceNilSafe(t *testing.T) {
	var u *UDPPresence
	u.Start(0)
	u.StartBroadcast(0)
	u.StartListen()
	u.Stop()
	u.StopBroadcast()
	u.StopListen()
	if u.IsRunning() || u.IsBroadcasting() || u.IsListening() {
		t.Fatal("nil UDPPresence must report not running")
	}
}

// TestUDPPresenceLifecycle proves the Presence seam against a real socket
// without touching :9999: broadcast dials a throwaway loopback port and
// listen binds an ephemeral port. No packet is exchanged.
func TestUDPPresenceLifecycle(t *testing.T) {
	u := &UDPPresence{
		BroadcastAddr: "127.0.0.1:1",
		ListenAddr:    "127.0.0.1:0",
	}
	if u.IsRunning() {
		t.Fatal("new UDPPresence must not be running")
	}

	u.StartBroadcast(8081)
	if !u.IsBroadcasting() {
		t.Fatal("expected broadcasting after StartBroadcast")
	}
	u.StartBroadcast(8081) // idempotent
	if !u.IsRunning() {
		t.Fatal("expected IsRunning while broadcasting")
	}

	u.StartListen()
	if !u.IsListening() {
		t.Fatal("expected listening after StartListen")
	}
	if !u.IsRunning() {
		t.Fatal("expected IsRunning while listening")
	}

	u.StopBroadcast()
	if u.IsBroadcasting() {
		t.Fatal("expected not broadcasting after StopBroadcast")
	}
	if !u.IsListening() {
		t.Fatal("StopBroadcast must not stop the listener")
	}

	u.StopListen()
	if u.IsRunning() {
		t.Fatal("expected not running after both stopped")
	}

	u.Stop() // idempotent
	if u.IsRunning() {
		t.Fatal("expected not running after Stop")
	}
}

// TestUDPPresenceImplementsPresence pins the seam: *UDPPresence is a
// Presence, so it can be assigned to DiscoveryBeacon.Presence.
func TestUDPPresenceImplementsPresence(t *testing.T) {
	var p Presence = &UDPPresence{BroadcastAddr: "127.0.0.1:1", ListenAddr: "127.0.0.1:0"}
	p.Start(8081)
	if !p.IsRunning() {
		t.Fatal("expected Presence.IsRunning after Start")
	}
	p.Stop()
	if p.IsRunning() {
		t.Fatal("expected Presence.IsRunning false after Stop")
	}
}

// TestDiscoveryBeaconUDPPresence proves a beacon driven by UDPPresence
// never touches :9999 — both addrs are loopback throwaways.
func TestDiscoveryBeaconUDPPresence(t *testing.T) {
	up := &UDPPresence{BroadcastAddr: "127.0.0.1:1", ListenAddr: "127.0.0.1:0"}
	db := &DiscoveryBeacon{Active: true, Presence: up}

	db.StartBroadcasting(8081)
	if !db.IsBroadcasting() {
		t.Fatal("expected broadcasting via UDPPresence")
	}
	db.StartBroadcasting(8081) // idempotent

	db.StopBroadcasting()
	if db.IsBroadcasting() {
		t.Fatal("expected stopped after StopBroadcasting")
	}
	db.mu.Lock()
	active := db.Active
	db.mu.Unlock()
	if active {
		t.Fatal("expected Active=false after StopBroadcasting")
	}
}
