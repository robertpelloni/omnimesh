package net

import "testing"

func TestStaticPresenceLifecycle(t *testing.T) {
	p := &StaticPresence{Peers: []string{"10.0.0.2:8081", "10.0.0.3:8081"}}
	if p.IsRunning() {
		t.Fatal("new StaticPresence must not be running")
	}
	p.Start(8081)
	if !p.IsRunning() {
		t.Fatal("expected running after Start")
	}
	p.Start(8081) // idempotent
	if !p.IsRunning() {
		t.Fatal("expected still running after repeat Start")
	}
	if len(p.Peers) != 2 || p.Peers[0] != "10.0.0.2:8081" {
		t.Fatalf("unexpected peer list: %v", p.Peers)
	}
	p.Stop()
	if p.IsRunning() {
		t.Fatal("expected stopped after Stop")
	}
	p.Stop() // idempotent
}

func TestStaticPresenceNilSafe(t *testing.T) {
	var p *StaticPresence
	p.Start(1) // must not panic
	p.Stop()
	if p.IsRunning() {
		t.Fatal("nil StaticPresence must report not running")
	}
}

// TestDiscoveryBeaconStaticPresence proves the seam: a beacon with a
// StaticPresence never binds UDP :9999, so the test is hermetic and cannot
// collide with the real listener or another test.
func TestDiscoveryBeaconStaticPresence(t *testing.T) {
	sp := &StaticPresence{Peers: []string{"10.0.0.2:8081"}}
	db := &DiscoveryBeacon{Active: true, Presence: sp}

	db.StartBroadcasting(8081)
	if !db.IsBroadcasting() {
		t.Fatal("expected broadcasting via StaticPresence")
	}
	db.StartBroadcasting(8081) // idempotent
	if !db.IsBroadcasting() {
		t.Fatal("expected still broadcasting after repeat Start")
	}

	db.StopBroadcasting()
	if db.IsBroadcasting() {
		t.Fatal("expected stopped after StopBroadcasting")
	}
	if db.Active {
		t.Fatal("expected Active=false after StopBroadcasting")
	}
}
