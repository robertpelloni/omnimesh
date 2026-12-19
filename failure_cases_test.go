package net

import (
	"bytes"
	"encoding/gob"
	"image"
	"image/color"
	"testing"
)

// Failure and edge-case coverage for the sync/stream primitives.
// Happy paths live in asset_stream_test.go and mesh_streaming_test.go.

func TestStreamAssetToMesh_EdgeInputs(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.Black)
	StreamAssetToMesh("", img)

	// Nil image must not panic: this is a public API boundary.
	StreamAssetToMesh("nil.png", nil)

	// Non-RGBA image types take the same PNG path.
	StreamAssetToMesh("gray.png", image.NewGray(image.Rect(0, 0, 2, 2)))
}

func TestHandleRemoteAsset_BadInputs(t *testing.T) {
	HandleRemoteAsset("", "", nil)
	HandleRemoteAsset("peer", "a.png", []byte{})
	HandleRemoteAsset("peer", "a.png", []byte("not-a-png"))
	HandleRemoteAsset("peer", "a.png", []byte{0x89, 'P', 'N', 'G'})
}

func TestTeleportState_EncodeFailures(t *testing.T) {
	if err := TeleportState(nil); err == nil {
		t.Fatal("expected error encoding nil")
	}
	if err := TeleportState(make(chan int)); err == nil {
		t.Fatal("expected error encoding a channel")
	}
	if err := TeleportState(func() {}); err == nil {
		t.Fatal("expected error encoding a func")
	}
}

func TestHandleRemoteTeleport_DecodeFailures(t *testing.T) {
	var target sampleTeleportPayload

	if err := HandleRemoteTeleport(nil, &target); err == nil {
		t.Fatal("expected error decoding empty payload")
	}
	if err := HandleRemoteTeleport([]byte("not gob"), &target); err == nil {
		t.Fatal("expected error decoding garbage payload")
	}

	// Encode an int, decode into a struct: type mismatch.
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(42); err != nil {
		t.Fatalf("setup encode: %v", err)
	}
	if err := HandleRemoteTeleport(buf.Bytes(), &target); err == nil {
		t.Fatal("expected type-mismatch decode error")
	}

	// Valid payload, invalid targets.
	buf.Reset()
	orig := sampleTeleportPayload{Key: "k", Value: 1}
	if err := gob.NewEncoder(&buf).Encode(orig); err != nil {
		t.Fatalf("setup encode: %v", err)
	}
	if err := HandleRemoteTeleport(buf.Bytes(), orig); err == nil {
		t.Fatal("expected error decoding into a non-pointer")
	}
	if err := HandleRemoteTeleport(buf.Bytes(), nil); err == nil {
		t.Fatal("expected error decoding into a nil target")
	}

	// Round-trip still works after the failure cases (decoder is per-call).
	var ok sampleTeleportPayload
	if err := HandleRemoteTeleport(buf.Bytes(), &ok); err != nil {
		t.Fatalf("expected round-trip to succeed after failures, got %v", err)
	}
	if ok.Key != orig.Key || ok.Value != orig.Value {
		t.Errorf("expected %+v to match %+v", ok, orig)
	}
}

func TestBroadcastAudioShards_EdgeInputs(t *testing.T) {
	BroadcastAudioShards(nil)
	BroadcastAudioShards([]float32{})
	BroadcastAudioShards([]float32{0})
}

func TestHandleRemoteAudio_EdgeInputs(t *testing.T) {
	HandleRemoteAudio("", nil)
	HandleRemoteAudio("peer", nil)
	HandleRemoteAudio("peer", []interface{}{})
	HandleRemoteAudio("peer", []interface{}{"not-a-float", nil, 3.14})
}

func TestBroadcastDesktopFrame_EdgeInputs(t *testing.T) {
	BroadcastDesktopFrame("", nil)
	BroadcastDesktopFrame("win", nil)
	BroadcastDesktopFrame("win", []byte{})
	BroadcastDesktopFrame("", []byte{1, 2, 3})
}

func TestHandleRemoteDesktop_EdgeInputs(t *testing.T) {
	HandleRemoteDesktop("", "", nil)
	HandleRemoteDesktop("peer", "win", nil)
	HandleRemoteDesktop("peer", "win", []byte{})
}

func TestBroadcastFrame_NilImage(t *testing.T) {
	BroadcastFrame("src", nil)
}

// Nil receivers must be no-ops: the package convention is nil-safe exported
// methods (IsRunning/PeerCount/IsBroadcasting already guard), and a v0.1 API
// freeze requires that of every exported symbol.
func TestNilReceiverGuards(t *testing.T) {
	var mn *MeshNode
	mn.StartNode("0", nil, nil)
	mn.Broadcast(map[string]any{"type": "ping"})

	var db *DiscoveryBeacon
	db.StartBroadcasting(0)
	db.StopBroadcasting()
	db.ListenForPeers()
	if db.IsBroadcasting() {
		t.Fatal("nil beacon must not report broadcasting")
	}

	var vm *VoiceMesh
	vm.BroadcastVoice([]byte{1})
	vm.HandleRemoteVoice("peer", []byte{1})
}
