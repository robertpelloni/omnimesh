# OmniMesh Memory

Durable in-repo project knowledge. Fleet-level memory lives in `bobbi-system/fleet/omnimesh/report.md` and mimocode project memory.

## What this is

Standalone-generic Go mesh networking library, split 2026-12-16 from BQt `internal/net` @ `5c6e0cca`. Package `net`, module `github.com/robertpelloni/omnimesh`. Deliberately not merged into bobtorrent/bobble.

## Rules

- Graduated autonomy (Dec 12, 2026): T0 local edits/tests/docs/reports free; T1 push/deploy needs council gate + check `bobbi-system/fleet/PAUSED-T1`; T2 external sends same gate; T3 never automatic (billing, credentials, destructive) — escalate to Robert.
- Sync merge (Dec 18, 2026): commit and push what is ready, pull and merge what is waiting; strand nothing, overwrite nothing uncommitted; conflicts stop and get recorded in fleet `report.md` — never force-resolve.
- Builder prompt is `prompts.txt` in-repo / `prompt-cycle.txt` in the fleet lane (same SHA-256). Keep them in lockstep if either is edited.

## Architecture decisions

- Genericity over convenience: cursor (and similar) app concerns are consumer-injected hooks, never direct app calls.
- Idempotent lifecycle: `StartNode`, discovery start/stop must be safe to call twice.

## Discovered

- Canonical builder prompt v3 (Dec 18 2026 22:41, One UI by Default): SHA-256 `33c2adec2c05d3bdb87b05061deee4af519aa06ceed6b3f7d92422ca3f9f2340`. In-repo `prompts.txt` and fleet `prompt-cycle.txt` both at these bytes as of 2026-12-19 (lockstep restored).
- Build/test verified 2026-12-18 on Go 1.27.5 (`go build`, `go vet`, `go test ./...` all pass); re-verified green 2026-12-19.
- `CheckOrigin` currently trusts all origins — known alpha gap (TODO P1).
- Absolute PowerShell paths under `C:\Users\harshit\` are flaky from this harness; use relative paths from the repo.
