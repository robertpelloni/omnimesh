package net

import "sync/atomic"

// Presence is the pluggable discovery strategy behind DiscoveryBeacon: how
// this node announces itself and how it learns about peers. The LAN UDP
// beacon is the default and stays in DiscoveryBeacon; StaticPresence is a
// socket-free implementation for tests and CI where broadcast is unavailable
// or the :9999 port is contended. A future mDNS presence drops in behind
// the same three methods (see IDEAS.md).
type Presence interface {
	// Start begins announcing on port and discovering peers. Idempotent.
	Start(port int)
	// Stop halts announcement and discovery and releases any socket.
	// Idempotent.
	Stop()
	// IsRunning reports whether the presence is active.
	IsRunning() bool
}

// StaticPresence is a socket-free Presence over a fixed peer list. It
// satisfies the seam so mesh tests never bind UDP :9999. Peers is a plain
// slice the caller reads after Start; the type does not sync or transport.
type StaticPresence struct {
	// Peers is the announced/discovered set. Read it directly; there is no
	// transport to wait on.
	Peers []string

	running atomic.Bool
}

// Start marks the presence running. Nil-safe.
func (s *StaticPresence) Start(port int) {
	if s == nil {
		return
	}
	s.running.Store(true)
}

// Stop marks the presence stopped. Nil-safe.
func (s *StaticPresence) Stop() {
	if s == nil {
		return
	}
	s.running.Store(false)
}

// IsRunning reports whether Start has been called more recently than Stop.
// Nil-safe.
func (s *StaticPresence) IsRunning() bool {
	if s == nil {
		return false
	}
	return s.running.Load()
}
