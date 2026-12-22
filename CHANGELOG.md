# Changelog

All notable changes to OmniMesh. Version source of truth: `VERSION.md`.

## 0.1.0-alpha — 2026-12-20

### Added
- `peerlink.go` — `PeerLink` interface (`ReadJSON`/`WriteJSON`/`Close`) and `MemPipe()`, a connected in-memory pair. `*websocket.Conn` satisfies the interface unchanged, so the WebSocket transport and an in-memory test peer share one message loop. `(*MeshNode).Attach` is the seam: it runs the loop on any `PeerLink`.
- `peerlink_test.go` + hermetic cases in `mesh_node_test.go` — MemPipe round-trip, close-unblocks-peer, close-after-write drain semantics, and full Attach paths: broadcast delivery, `OnCursorUpdate` dispatch, ledger sync. All socket-free.
- `presence.go` — `Presence` interface (`Start`/`Stop`/`IsRunning`) and `StaticPresence`, a socket-free list-based discovery strategy. `DiscoveryBeacon.Presence` injects it; nil keeps the LAN UDP beacon. `presence_test.go` covers the lifecycle and a beacon driven without binding `:9999`.
- `udp_presence.go` — `UDPPresence`, the UDP `Presence` implementation extracted from `DiscoveryBeacon`'s inline path. Owns the broadcast/listen sockets and the peer-announce loop; `Start`/`Stop`/`IsRunning` match the seam. `udp_presence_test.go` proves nil-safety, lifecycle, interface satisfaction, and beacon delegation — all hermetic (no `:9999` bind).

### Changed
- `AllowPeer` godoc corrected: the hook runs **before** the Origin check and the WebSocket upgrade, not after. Comment-only; behavior in `becdb81` was already correct.
- `MeshNode.peers` is now `map[PeerLink]bool` (was `map[*websocket.Conn]bool`).
- `DiscoveryBeacon`'s default (nil-`Presence`) UDP path now delegates to `UDPPresence` instead of running inline. Behavior unchanged; the code moved so the seam has a real socket-backed implementation.

### Verified
- `go build ./...`, `go vet ./...`, `go test ./... -count=1` all pass (0.313s) on Go 1.27.5, including the hermetic seam tests (`PeerLink`/`MemPipe`, `Presence`/`StaticPresence`, and `UDPPresence`).

## 0.1.0-alpha — 2026-12-19

### Added
- `.github/workflows/ci.yml` — CI on push/PR to `main`: `go build`, `go vet`, `go test`, and a `go mod tidy` drift check
- `failure_cases_test.go` — failure/edge coverage for the sync/stream primitives: nil/empty/garbage inputs and gob encode/decode errors across `asset_stream.go`, `teleport.go`, `audio_sync.go`, `desktop_sync.go`
- `api_coverage_test.go` — the coverage tail: `collectNodeHealth`, `StartPulse` stop handle, `ListenForPeers` port-busy path, `defaultCheckOrigin` table, and a live WebSocket upgrade round-trip proving the `CheckOrigin` gate is wired end to end
- `examples/basic/main.go` — smallest outside-the-package consumer: node + beacon + one streamed asset + loopback `AllowPeer` + stoppable `StartPulse`. Compiles under `go build ./...`, so CI keeps the exported surface honest. Uses an import alias because the package name collides with stdlib `net`.
- `AllowPeer func(*http.Request) bool` — optional peer allowlist hook, gate in front of the WebSocket upgrade (403 on refusal, no upgrade). Default nil admits every peer that passes `CheckOrigin`. Completes the Tier 1 security baseline.
- `fuzz_test.go` — Go fuzz targets for the decoders that take untrusted peer bytes (`HandleRemoteTeleport` gob, `HandleRemoteAsset`, `HandleRemoteStream`). Invariant: never panic on arbitrary input. Seed corpus runs in CI via plain `go test`.
- `IDEAS.md` NAT-traversal spike notes (2026-12-19): STUN/TURN/ICE mapped onto the current WebSocket + LAN-beacon shape, three cost-ordered options, measurement plan. No production claim — the build stays parked behind the roadmap's re-rank rule.

### Changed
- `prompts.txt` updated to canonical builder prompt v3 (One UI by Default, Robert's Dec 18 2026 22:41 ruling); SHA-256 `33c2adec…` in lockstep with fleet `prompt-cycle.txt`
- `StreamAssetToMesh` skips a nil image instead of panicking; `HandleRemoteTeleport` rejects a nil target instead of silently discarding the payload
- `go.mod` `go` directive bumped `1.26.1` → `1.27.5` (matches the verified toolchain; CI's `go-version-file` follows automatically)
- `BroadcastFrame` skips a nil image instead of panicking (parity with `StreamAssetToMesh`)
- Nil-receiver guards on `StartNode`, `Broadcast`, `StartBroadcasting`, `StopBroadcasting`, `ListenForPeers`, `BroadcastVoice`, `HandleRemoteVoice` — matching the existing `IsRunning`/`PeerCount`/`IsBroadcasting` convention
- Godoc comments on every exported symbol (types `MeshNode`, `DiscoveryBeacon`, `FrameShard`, `VideoFrame`, `NodeHealth`, `MemoryShard`, `VoiceMesh`, plus `GetMeshNode`/`GetVoiceMesh`/`Broadcast`); `NodeHealth.CPUUsage` documented reserved/always 0
- `StartPulse` returns a stop func (idempotent; source-compatible for callers who ignore the return) and health sampling is extracted to `collectNodeHealth`

### Verified
- `go build ./...`, `go vet ./...`, `go test ./... -count=1` all pass (0.130s) on Go 1.27.5; `go mod tidy` produces no content drift; case-sensitive scan shows no exported symbol without a doc comment. Fuzz: 721,519 executions of `FuzzHandleRemoteTeleport` in 20s, 0 panics, no crash corpus written.

## 0.1.0-alpha — 2026-12-18

### Added
- `prompts.txt` — canonical builder prompt (SHA-256 matches fleet `prompt-cycle.txt`)
- Core docs: `VISION.md`, `TODO.md`, `ROADMAP.md`, `CHANGELOG.md`, `HANDOFF.md`, `DEPLOY.md`, `IDEAS.md`, `MEMORY.md`, `VERSION.md`

### Verified
- `go build ./...`, `go vet ./...`, `go test ./...` all pass on Go 1.27.5 (2026-12-18)

## 0.1.0-alpha — 2026-12-16 (split)

### Added
- Initial split from BQt `internal/net` @ `5c6e0cca`: `mesh_node.go`, `discovery.go`, `asset_stream.go`, `stream_kernel.go`, `voice_mesh.go`, `audio_sync.go`, `desktop_sync.go`, `teleport.go`, `telemetry.go` + tests
- `go.mod` / `go.sum` for standalone module `github.com/robertpelloni/omnimesh`

### Changed
- `mesh_node.go` delivers cursor messages through exported `OnCursorUpdate` hook instead of calling an application input manager (genericity requirement)
- `StartNode` is idempotent (private mux; no duplicate-pattern panic on second call)
- `GetDiscoveryBeacon` is a real singleton with coherent broadcast state

### Verified
- `go build` / `go vet` / `go test` pass locally at split (Go 1.26.1)
