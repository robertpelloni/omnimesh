# OmniMesh TODO

Immediate tasks and bug fixes. Long-horizon items live in `ROADMAP.md`.

## Open

- [ ] **GitHub Actions billing lock (P0, Robert-only)** — every CI run on `main` fails to start: "The job was not started because your account is locked due to a billing issue." Verified 2026-12-20 across all 8 pushed commits (`gh run list` + run annotations). The workflow file is fine; the account is blocked. Nothing runs until billing is resolved. T3 — never automatic.
- [ ] **Package name friction** — `package net` collides with stdlib. Alias is documented; consider `omnimesh` package rename at the first breaking window. (P3, needs Robert ruling)
- [ ] **`NodeHealth.CPUUsage`** — documented reserved/always 0. Fill it (needs a sysinfo source/dependency) or drop it (JSON contract break). Dependency call is Robert's. (P2)

## Done

- [x] Split-by-idea import from BQt `internal/net` @ `5c6e0cca` (2026-12-16)
- [x] Genericity: `OnCursorUpdate` hook replaces app input-manager call
- [x] Idempotent `StartNode` (private mux; no duplicate-pattern panic)
- [x] Discovery beacon singleton with coherent `IsBroadcasting` / `StopBroadcasting`
- [x] Standalone `go.mod` / `go.sum`, verified build+vet+test
- [x] Canonical builder prompt added (`prompts.txt`, matches fleet `prompt-cycle.txt`)
- [x] **CheckOrigin lockdown** — same-hostname origin check by default (empty Origin allowed for non-browser peers), exported `CheckOrigin` hook for stricter deployments (2026-12-18)
- [x] Builder-prompt transition recorded in fleet `report.md` (2026-12-18)
- [x] **CI** — GitHub Actions workflow `.github/workflows/ci.yml`: build + vet + test + `go mod tidy` drift check on push/PR to `main` (2026-12-19)
- [x] Builder prompt v3 (One UI by Default) adopted; `prompts.txt` locked to fleet `prompt-cycle.txt` SHA-256 `33c2adec…` (2026-12-19)
- [x] **Test depth** — `failure_cases_test.go`: nil/empty/garbage inputs and gob encode/decode failures for `asset_stream.go`, `teleport.go`, `audio_sync.go`, `desktop_sync.go` (2026-12-19)
- [x] **go.mod `go` directive** — bumped `1.26.1` → `1.27.5` to match the verified toolchain; build/vet/test re-green (2026-12-19)
- [x] **API freeze hardening** — nil-image guard on `BroadcastFrame`; nil-receiver guards on `StartNode`/`Broadcast`/`StartBroadcasting`/`StopBroadcasting`/`ListenForPeers`/`BroadcastVoice`/`HandleRemoteVoice`; doc comment on every exported symbol (scan-verified) (2026-12-19)
- [x] **Test coverage tail** — `api_coverage_test.go`: `collectNodeHealth`, `StartPulse` stop handle, `ListenForPeers` port-busy path, `defaultCheckOrigin` table, live WebSocket upgrade round-trip for the `CheckOrigin` hook (2026-12-19)
- [x] **Peer allowlist hook** — exported `AllowPeer func(*http.Request) bool`, gate in front of the upgrade (403 on refusal); handler extracted to `(*MeshNode).handler` so the gate is testable on an ephemeral server (2026-12-19)
- [x] **Consumer example** — `examples/basic/main.go`: outside-the-package import (with the `net` alias friction shown honestly), starts a node, announces, streams one asset, loopback allowlist, stoppable pulse (2026-12-19)
- [x] **Fuzz targets for untrusted decoders** — `fuzz_test.go`: `FuzzHandleRemoteTeleport` (gob, incl. interface-bearing target), `FuzzHandleRemoteAsset`, `FuzzHandleRemoteStream`. Seed corpus runs under plain `go test`; 20s hunt on the real decoder: 721k execs, 0 panics (2026-12-19)
- [x] **NAT-traversal spike notes** — `IDEAS.md` (2026-12-19): STUN/TURN/ICE mapped onto the current WebSocket+LAN-beacon shape, three cost-ordered options, and the measurement plan. No production claim; build stays parked behind the re-rank rule
- [x] **Transport seam spike** — `PeerLink` interface + `MemPipe()` in-memory pair + `(*MeshNode).Attach`; `*websocket.Conn` satisfies the interface unchanged so WebSocket and in-memory peers share the message loop. Hermetic delivery/dispatch tests, no sockets (2026-12-20)
- [x] **`AllowPeer` godoc ordering fix** — comment claimed the hook runs after the Origin check; it actually runs before `upgrader.Upgrade` (where `CheckOrigin` lives). Comment-only (2026-12-20)
- [x] **Hermetic `TestMeshStreaming_NodeHealth`** — was a tautology (local struct unchanged after a zero-peer Broadcast); now proves the `node_health` payload crosses a `MemPipe` link. JSON tags are `cpu`/`ram`/`goroutines` (2026-12-20)
- [x] **Presence seam spike** — `Presence` interface + `StaticPresence` (socket-free) + `DiscoveryBeacon.Presence` injection; hermetic tests, no `:9999` bind (2026-12-20)
- [x] **UDP `Presence` extraction** — `UDPPresence` in `udp_presence.go`, pulled out of `DiscoveryBeacon`'s inline path; beacon's nil-`Presence` default delegates to it. Hermetic tests, no `:9999` bind (2026-12-20)
