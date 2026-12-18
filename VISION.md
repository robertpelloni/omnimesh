# OmniMesh Vision

A **standalone-generic** peer-to-peer mesh networking library in Go.

## Core idea

One reusable mesh layer — discovery, streaming, voice, telemetry, sync primitives — that any application can embed without inheriting another app's shape. OmniMesh is deliberately not a product; it is the networking idea itself.

## Boundaries

- **Generic over consumers.** No application input managers, UI kits, or game loops. Hooks (`OnCursorUpdate`, callbacks) are injected by the consumer.
- **Not app-shaped.** Not merged into bobtorrent/bobble. That would make it app-shaped, which is the opposite of the point.
- **Standalone module.** `github.com/robertpelloni/omnimesh`, importable with an alias (`import net "github.com/robertpelloni/omnimesh"`).

## Success looks like

1. A consumer can start a mesh node, discover peers, stream assets/voice/frames, and sync state with no unused app baggage.
2. The API stays small enough to read in one sitting.
3. Tests cover the primitives that claim to be safe (idempotent start, broadcast with no peers, singleton accessors).

## Non-goals

- Full NAT traversal / production TURN
- Multi-language bindings (until the Go API is stable)
- A hosted mesh service
