# Deploy / Consume

OmniMesh is a **library**, not a service. There is no server to deploy.

## Consume from Go

```go
import net "github.com/robertpelloni/omnimesh"

node := net.GetMeshNode()
net.OnCursorUpdate = func(deviceID string, x, y float64) { /* consumer-owned */ }
node.StartNode("8081", nil, nil)
```

- Module: `github.com/robertpelloni/omnimesh`
- Package name is `net` — always import with an alias.
- Requires Go 1.26.1+ (see `go.mod`).

## Release checklist

1. `go build ./... && go vet ./... && go test ./...`
2. Bump `VERSION.md` (single source of truth — never hardcode versions in code)
3. Update `CHANGELOG.md`
4. Tag `v<VERSION.md>` and push (T1 — council gate per graduated autonomy)

## Runtime notes

- `StartNode` is idempotent; safe to call more than once.
- WebSocket upgrader currently accepts any origin. Do not expose to untrusted networks until `CheckOrigin` is configurable (TODO.md P1).
- `StartPulse` runs a forever goroutine; consumers should treat it as opt-in.
