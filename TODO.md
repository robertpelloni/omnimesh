# OmniMesh TODO

Immediate tasks and bug fixes. Long-horizon items live in `ROADMAP.md`.

## Open

- [ ] **CheckOrigin lockdown** — `mesh_node.go` upgrader accepts any origin (`return true`). Fine for localhost alpha; must become configurable or same-origin before any networked consumer ships. (P1)
- [ ] **Test depth** — `asset_stream.go`, `teleport.go`, `audio_sync.go`, `desktop_sync.go` have only happy-path or shared-suite coverage. Add failure cases (nil image, empty buffer, decode error). (P2)
- [ ] **go.mod `go` directive** — still `1.26.1` from the split; local verify ran on 1.27.5. Bump deliberately and re-verify. (P2)
- [ ] **Package name friction** — `package net` collides with stdlib. Alias is documented; consider `omnimesh` package rename at the first breaking window. (P3, needs Robert ruling)
- [ ] **CI** — no GitHub Actions workflow. Add build+vet+test on push. (P2)

## Done

- [x] Split-by-idea import from BQt `internal/net` @ `5c6e0cca` (2026-12-16)
- [x] Genericity: `OnCursorUpdate` hook replaces app input-manager call
- [x] Idempotent `StartNode` (private mux; no duplicate-pattern panic)
- [x] Discovery beacon singleton with coherent `IsBroadcasting` / `StopBroadcasting`
- [x] Standalone `go.mod` / `go.sum`, verified build+vet+test
- [x] Canonical builder prompt added (`prompts.txt`, matches fleet `prompt-cycle.txt`)
- [x] Builder-prompt transition recorded in fleet `report.md` (2026-12-18)
