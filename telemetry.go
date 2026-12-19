package net

import (
	"log"
	"runtime"
	"sync"
	"time"
)

// NodeHealth is the runtime health snapshot carried in "node_health" payloads.
// CPUUsage is reserved and currently always 0 (filling it needs a sysinfo
// source the module does not take on yet).
type NodeHealth struct {
	CPUUsage    float64 `json:"cpu"`
	MemoryUsage uint64  `json:"ram"`
	Goroutines  int     `json:"goroutines"`
}

// collectNodeHealth samples the current runtime health. Split out from
// StartPulse so the numbers are testable without running the pulse loop.
func collectNodeHealth() NodeHealth {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return NodeHealth{
		MemoryUsage: m.Alloc / 1024 / 1024, // MB
		Goroutines:  runtime.NumGoroutine(),
	}
}

// StartPulse broadcasts a NodeHealth snapshot to the mesh every 10 seconds.
// The returned stop func halts the pulse and is safe to call more than once.
// Callers that ignore the return get a pulse that runs until process exit.
func StartPulse() (stop func()) {
	done := make(chan struct{})
	var once sync.Once
	go func() {
		for {
			payload := map[string]interface{}{
				"type":    "node_health",
				"content": collectNodeHealth(),
			}
			GetMeshNode().Broadcast(payload)
			log.Printf("OMNIPULSE Go: Biological stats broadcasted to Mesh.")
			select {
			case <-time.After(10 * time.Second):
			case <-done:
				return
			}
		}
	}()
	return func() { once.Do(func() { close(done) }) }
}
