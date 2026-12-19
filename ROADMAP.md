# OmniMesh Roadmap

Long-horizon milestones. Immediate work lives in `TODO.md`.

## Tier 1 — Core (near-term)

- Stabilize the exported surface as a **v0.1 API freeze candidate**: every exported func documented, nil-safe, and covered by tests.
  - 2026-12-19: criteria met — documented + nil-safe (scan-verified) and covered, including a live WebSocket upgrade round-trip for the `CheckOrigin` gate. `NodeHealth.CPUUsage` stays reserved/0 pending Robert's dependency call (TODO).
- Security baseline: configurable WebSocket `CheckOrigin`, optional peer allowlist hook.
  - 2026-12-19: `CheckOrigin` hook is in (same-hostname default). Peer allowlist hook still open.
- CI on every push (build, vet, test, `go mod tidy` check). (done 2026-12-19 — `.github/workflows/ci.yml`)

## Tier 2 — Active supporting

- Consumer example: a tiny example binary or `_examples/` that starts a node, discovers a peer, streams one asset. Proves genericity from the outside.
- Telemetry completeness: `NodeHealth.CPUUsage` is never populated — either fill it or drop the field.
- Docs: godoc-friendly comments on all exported symbols.

## Tier 3 — Long-horizon (never starve)

- NAT-traversal spike (ICE/STUN notes, no production claim).
- Alternative transport seam (in-memory / QUIC) behind the same mesh API — exploratory only.
- Multi-language bindings — only after the Go API is boring and stable.
- Package rename (`net` → `omnimesh`) at a declared breaking window.

## Re-rank rule

Promote a Tier 3 item when a real consumer hits the wall it addresses. Demote a Tier 1 item when evidence shows the wall is imaginary.
