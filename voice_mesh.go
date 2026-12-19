package net

import (
	"log"
	"sync"
)

// VoiceMesh buffers per-peer PCM voice shards for local playback.
type VoiceMesh struct {
	mu           sync.RWMutex
	localBuffer  []byte
	peerBuffers  map[string][]byte // PeerID -> AudioBuffer
}

var (
	voiceInstance *VoiceMesh
	voiceOnce     sync.Once
)

// GetVoiceMesh returns the shared voice mesh.
func GetVoiceMesh() *VoiceMesh {
	voiceOnce.Do(func() {
		voiceInstance = &VoiceMesh{
			peerBuffers: make(map[string][]byte),
		}
	})
	return voiceInstance
}

// BroadcastVoice sends local PCM data through the MeshNode.
func (vm *VoiceMesh) BroadcastVoice(data []byte) {
	if vm == nil {
		return
	}
	mesh := GetMeshNode()
	payload := map[string]interface{}{
		"type": "voice_stream",
		"data": data,
	}
	mesh.Broadcast(payload)
}

// HandleRemoteVoice reassembles incoming shards for local playback.
func (vm *VoiceMesh) HandleRemoteVoice(peerID string, data []byte) {
	if vm == nil {
		return
	}
	vm.mu.Lock()
	defer vm.mu.Unlock()
	
	log.Printf("OmniMesh Go: Received %d bytes of voice from %s", len(data), peerID)
	vm.peerBuffers[peerID] = data
	// Hook to Go-native audio device output here
}
