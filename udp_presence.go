package net

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

// UDPPresence is the LAN UDP implementation of Presence, extracted from
// DiscoveryBeacon's inline path. It broadcasts OMNI_NODE beacons and logs
// remote beacons it hears. Start runs both announce and discover (the
// Presence contract); the granular StartBroadcast/StartListen are exported
// so DiscoveryBeacon can keep its historical split API.
type UDPPresence struct {
	// BroadcastAddr is where announce packets go. Empty means
	// 255.255.255.255:9999.
	BroadcastAddr string
	// ListenAddr is where discovery listens. Empty means :9999.
	ListenAddr string

	mu            sync.Mutex
	bcastRunning  bool
	listenRunning bool
	bconn         *net.UDPConn
	lconn         *net.UDPConn
}

// Start begins announcing and discovering on port. Idempotent.
func (u *UDPPresence) Start(port int) {
	if u == nil {
		return
	}
	u.StartBroadcast(port)
	u.StartListen()
}

// StartBroadcast begins the OMNI_NODE announce loop. Idempotent.
func (u *UDPPresence) StartBroadcast(port int) {
	if u == nil {
		return
	}
	u.mu.Lock()
	if u.bcastRunning {
		u.mu.Unlock()
		return
	}
	dst := u.BroadcastAddr
	if dst == "" {
		dst = "255.255.255.255:9999"
	}
	addr, err := net.ResolveUDPAddr("udp", dst)
	if err != nil {
		u.mu.Unlock()
		log.Printf("OMNICLOUD Go: discovery resolve failed: %v", err)
		return
	}
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil || conn == nil {
		u.mu.Unlock()
		log.Printf("OMNICLOUD Go: discovery dial failed: %v", err)
		return
	}
	u.bconn = conn
	u.bcastRunning = true
	u.mu.Unlock()

	go func() {
		for u.IsBroadcasting() {
			conn.Write([]byte(fmt.Sprintf("OMNI_NODE:%d", port)))
			time.Sleep(5 * time.Second)
		}
	}()
	log.Println("OMNICLOUD Go: Zero-Config Discovery Beacon started.")
}

// StartListen begins the remote-beacon reader. It logs what it hears and
// does NOT join discovered peers to the mesh — that is the caller's job.
// Idempotent.
func (u *UDPPresence) StartListen() {
	if u == nil {
		return
	}
	u.mu.Lock()
	if u.listenRunning {
		u.mu.Unlock()
		return
	}
	src := u.ListenAddr
	if src == "" {
		src = ":9999"
	}
	addr, err := net.ResolveUDPAddr("udp", src)
	if err != nil {
		u.mu.Unlock()
		log.Printf("OMNICLOUD Go: discovery listen resolve failed: %v", err)
		return
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil || conn == nil {
		u.mu.Unlock()
		log.Printf("OMNICLOUD Go: discovery listen failed: %v", err)
		return
	}
	u.lconn = conn
	u.listenRunning = true
	u.mu.Unlock()

	go func() {
		defer conn.Close()
		buf := make([]byte, 1024)
		for u.IsListening() {
			n, remoteAddr, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			log.Printf("OMNICLOUD Go: Discovered remote peer at %s -> %s", remoteAddr, string(buf[:n]))
		}
	}()
}

// Stop halts announce and discover and releases both sockets. Idempotent.
func (u *UDPPresence) Stop() {
	if u == nil {
		return
	}
	u.StopBroadcast()
	u.StopListen()
}

// StopBroadcast halts the announce loop and releases the broadcast socket.
// It does not touch the listener. Idempotent.
func (u *UDPPresence) StopBroadcast() {
	if u == nil {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.bcastRunning = false
	if u.bconn != nil {
		u.bconn.Close()
		u.bconn = nil
	}
}

// StopListen halts the reader and releases the listen socket. Idempotent.
func (u *UDPPresence) StopListen() {
	if u == nil {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.listenRunning = false
	if u.lconn != nil {
		u.lconn.Close()
		u.lconn = nil
	}
}

// IsRunning reports whether either announce or discover is active.
func (u *UDPPresence) IsRunning() bool {
	if u == nil {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.bcastRunning || u.listenRunning
}

// IsBroadcasting reports whether the announce loop is active.
func (u *UDPPresence) IsBroadcasting() bool {
	if u == nil {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.bcastRunning
}

// IsListening reports whether the discover reader is active.
func (u *UDPPresence) IsListening() bool {
	if u == nil {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.listenRunning
}
