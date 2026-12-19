package net

import (
	"log"
	"runtime"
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

// StartPulse broadcasts a NodeHealth snapshot to the mesh every 10 seconds.
// It runs until the process exits; there is no stop handle yet.
func StartPulse() {
	go func() {
		for {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			
			health := NodeHealth{
				MemoryUsage: m.Alloc / 1024 / 1024, // MB
				Goroutines:  runtime.NumGoroutine(),
			}

			payload := map[string]interface{}{
				"type":    "node_health",
				"content": health,
			}
			GetMeshNode().Broadcast(payload)
			
			log.Printf("OMNIPULSE Go: Biological stats broadcasted to Mesh.")
			time.Sleep(10 * time.Second)
		}
	}()
}
