# OmniMesh

## Status — Dec 29, 2026

**PAUSED — paused by declaration.** This project's fleet tab is one of the eight paused by declaration (Dec 2026). The extraction recorded below is complete and verified (Dec 16, 2026); the project is not under active development. Paused is a declared state, not abandonment.
Generic peer-to-peer mesh networking in Go: a WebSocket mesh node with
peer discovery, asset streaming, voice mesh, telemetry, and sync
primitives. Standalone and minimal-assumption — it is not shaped around
any single application.

## Origin

Split out of BQt (`robertpelloni/bqt`, `internal/net`) on 2026-12-16
under Robert's split-by-idea direction: the toolkit collections were
separated by idea into generic, reusable projects. The source code
remains in BQt as well; this repo is where the mesh idea lives and
develops from here. Source state at split: BQt main @ `5c6e0cca`
(v1.2.64+, post-revival).

Decision note: OmniMesh is deliberately a **standalone generic**
project. It was not merged into bobtorrent/bobble — merging would have
made it app-shaped, which is the opposite of the point.

## Genericity changes made at split

- `mesh_node.go` no longer calls into an application input manager
  (`kernel.GetInputManager().UpdateCursor(...)` in the BQt tree).
  Cursor messages from peers are now delivered through the exported
  `OnCursorUpdate` hook, which a consumer sets if it wants them.
  A generic mesh library must not know about any app's input system.
- Everything else is byte-identical to the BQt source at the split
  commit, including the test files.

## Contents

- `mesh_node.go` — the mesh node (idempotent start, private mux,
  panic-hardened peer message handling), `GetMeshNode()` singleton
- `discovery.go` — `DiscoveryBeacon` peer discovery
- `asset_stream.go`, `stream_kernel.go` — asset / mesh streaming
- `voice_mesh.go` — voice channel mesh
- `audio_sync.go`, `desktop_sync.go`, `teleport.go` — sync primitives
- `telemetry.go` — node telemetry

## Usage

```go
import net "github.com/robertpelloni/omnimesh"

node := net.GetMeshNode()
net.OnCursorUpdate = func(deviceID string, x, y float64) { /* ... */ }
node.StartNode("8081", nil, nil)
```
