# OmniMesh Roadmap

Long-horizon milestones. Immediate work lives in `TODO.md`.

## Tier 1 — Core (near-term)

- Stabilize the exported surface as a **v0.1 API freeze candidate**: every exported func documented, nil-safe, and covered by tests.
  - 2026-12-19: criteria met — documented + nil-safe (scan-verified) and covered, including a live WebSocket upgrade round-trip for the `CheckOrigin` gate. `NodeHealth.CPUUsage` stays reserved/0 pending Robert's dependency call (TODO).
- Security baseline: configurable WebSocket `CheckOrigin`, optional peer allowlist hook. (done 2026-12-19 — `CheckOrigin` same-hostname default + `AllowPeer` pre-upgrade gate, both proven by live upgrade round-trips)
- CI on every push (build, vet, test, `go mod tidy` check). (workflow landed 2026-12-19 — `.github/workflows/ci.yml` is in place, but **every run so far failed to start**: "account is locked due to a billing issue." Verified 2026-12-20 across all 8 pushed commits. CI is blocked on Robert's GitHub billing; local build/vet/test are the only live checks.)

## Tier 2 — Active supporting

- Consumer example: a tiny example binary or `_examples/` that starts a node, discovers a peer, streams one asset. Proves genericity from the outside. (done 2026-12-19 — `examples/basic/main.go`; placed at `examples/` not `_examples/` so `go build ./...` and CI actually compile it, since underscore dirs are ignored by the go tool)
- Telemetry completeness: `NodeHealth.CPUUsage` is never populated — either fill it or drop the field. (blocked on Robert: filling needs a sysinfo dependency, dropping is a JSON contract break)
- Docs: godoc-friendly comments on all exported symbols. (done 2026-12-19 — scan-verified zero missing)

## Tier 3 — Long-horizon (never starve)

- NAT-traversal spike (ICE/STUN notes, no production claim). (notes warm 2026-12-19 — `IDEAS.md` holds the STUN/TURN/ICE mapping and the measurement plan; the build itself stays parked behind the re-rank rule until a consumer needs cross-internet meshing)
- Alternative transport seam (in-memory / QUIC) behind the same mesh API — exploratory only. (spiked 2026-12-20 — `PeerLink` + `MemPipe` + `Attach` landed, hermetic tests green; QUIC implementation and link-establishment surface still open. Prerequisite for any NAT option that produces a real peer-to-peer path)
- Presence seam (pluggable discovery: UDP / mDNS / static list) — exploratory only. (spiked 2026-12-20 — `Presence` + `StaticPresence` + `DiscoveryBeacon.Presence` injection landed, hermetic tests green; mDNS implementation and a UDP `Presence` extracted from the beacon still open. Removes the `:9999` bind collision from tests/CI)
- Fuzz targets for the untrusted decoders. (done 2026-12-19 — `fuzz_test.go`, 721k-exec hunt clean)
- Multi-language bindings — only after the Go API is boring and stable.
- Package rename (`net` → `omnimesh`) at a declared breaking window. (needs Robert)

## Re-rank rule

Promote a Tier 3 item when a real consumer hits the wall it addresses. Demote a Tier 1 item when evidence shows the wall is imaginary.
