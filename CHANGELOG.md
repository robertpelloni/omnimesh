# Changelog

All notable changes to OmniMesh. Version source of truth: `VERSION.md`.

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
