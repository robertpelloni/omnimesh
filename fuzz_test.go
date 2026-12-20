package net

import (
	"bytes"
	"encoding/gob"
	"testing"
)

// Fuzz targets for the decoders that take untrusted peer bytes. These run
// the seed corpus under plain `go test`; a full hunt is `go test -fuzz`.
// The invariant is the same one the failure tests assert: never panic on
// arbitrary input, only return an error.

func FuzzHandleRemoteTeleport(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte("not gob"))
	f.Add([]byte{0x00, 0x01, 0xff, 0xfe})

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(sampleTeleportPayload{Key: "seed", Value: 1}); err != nil {
		f.Fatalf("seed encode: %v", err)
	}
	f.Add(buf.Bytes())

	f.Fuzz(func(t *testing.T, data []byte) {
		var s sampleTeleportPayload
		_ = HandleRemoteTeleport(data, &s) // must not panic

		// Widen the decode surface: interface-bearing target, which is
		// where gob gets interesting with unregistered concrete types.
		var m map[string]interface{}
		_ = HandleRemoteTeleport(data, &m)
	})
}

func FuzzHandleRemoteAsset(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	f.Add([]byte("not-a-png"))
	f.Fuzz(func(t *testing.T, data []byte) {
		HandleRemoteAsset("peer", "fuzz.png", data)
	})
}

func FuzzHandleRemoteStream(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte("jpeg_bytes"))
	f.Add([]byte{0xff, 0xd8, 0xff, 0xe0})
	f.Fuzz(func(t *testing.T, data []byte) {
		HandleRemoteStream("peer", data)
	})
}
