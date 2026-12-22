# Ideas

Creative / aggressive architectural pivots and expansions. Parking lot — nothing here is committed direction until it survives a builder-loop cycle (and, if high-impact, multi-model consensus).

## Transport seam

**Spiked 2026-12-20** — `PeerLink` interface (`ReadJSON`/`WriteJSON`/`Close`) plus `MemPipe()`, an in-memory pair, landed in `peerlink.go`. `*websocket.Conn` satisfies the interface unchanged, and `(*MeshNode).Attach` runs the message loop on any `PeerLink`, so the WebSocket handler and an in-memory test peer share one code path. Hermetic proof: `peerlink_test.go` + `TestAttachBroadcastDelivery` / `TestAttachCursorDispatch` / `TestAttachLedgerSync` in `mesh_node_test.go` — broadcast delivery and both dispatch hooks verified with no sockets.

The QUIC half is still a sketch: a QUIC `PeerLink` implementation and whatever dialing/accept surface the mesh needs to *establish* links without HTTP are not built. That is the prerequisite for option (2) in the NAT notes below — without it, a second transport cannot be tried without rewriting `MeshNode`. The message-loop seam is now real; the transport-establishment seam is not.

## NAT traversal spike (2026-12-19 notes — no production claim)

Vision lists full NAT traversal / production TURN as a **non-goal**. These notes exist to keep the option warm, not to schedule it.

What exists today: WebSocket over TCP between peers, plus LAN-only UDP discovery (`255.255.255.255:9999`). Nothing crosses the public internet, and nothing traverses a NAT. That is the wall.

The three pieces the industry uses, and how they map here:

- **STUN** (RFC 5389) — ask a public server what your reflexive `ip:port` looks like. Gives a candidate, nothing more. Fails against symmetric NAT (each destination sees a different mapping).
- **TURN** (RFC 5766) — relay through a public server when direct paths fail. Costs bandwidth on the operator; this is exactly the "production TURN" the vision excludes. A spike may use a free/public TURN to measure, never ship one.
- **ICE** (RFC 8445) — gather candidates (host / server-reflexive / relay), pair them, connectivity-check, nominate the best path. What WebRTC runs. It assumes a UDP data path, which the current WebSocket transport is not.

Honest options, in increasing cost:

1. **Rendezvous + outbound-only.** Peers dial out to a known hub; the hub relays or brokers. Skips hole-punching entirely. Simplest, but re-centralizes (tension with the point of a mesh).
2. **QUIC transport + ICE.** Make the transport seam real, add a QUIC `PeerLink`, run ICE over it. Real meshing across NATs. This is the only option that actually produces a peer-to-peer path, and it needs the seam first.
3. **UDP hole-punching spike.** Measure what the LAN beacon's `:9999` UDP socket can do across one NAT — no ICE, just raw coordination. Cheap measurement, no production claim.

A spike worth running is (3) first, then (2) only if (3) shows the deployment NATs are punchable. (1) is the fallback if they are not. Measure: success rate per NAT type, time-to-path, and whether the existing discovery beacon can carry the coordination messages. Until a real consumer needs cross-internet meshing, none of this gets built (see the re-rank rule).

## Presence layer

**Spiked 2026-12-20** — `Presence` interface (`Start`/`Stop`/`IsRunning`) plus `StaticPresence`, a socket-free list-based implementation, landed in `presence.go`. `DiscoveryBeacon` gains a `Presence` field: set it and `StartBroadcasting`/`StopBroadcasting`/`IsBroadcasting` delegate to it instead of binding UDP `:9999`. Nil keeps the existing LAN UDP beacon unchanged. Hermetic proof: `presence_test.go` — lifecycle, nil-safety, and a beacon driven by `StaticPresence` with no socket.

**Extracted 2026-12-20** — the UDP path now lives in `UDPPresence` (`udp_presence.go`), pulled out of `DiscoveryBeacon`'s inline code; the beacon's default nil-`Presence` path delegates to it, so the behavior is unchanged and the seam has a real socket-backed implementation alongside `StaticPresence`. Hermetic proof: `udp_presence_test.go` (nil-safety, lifecycle, interface satisfaction, beacon delegation) with no `:9999` bind.

Still open: a real `mDNS` presence. The hook is real; one strategy remains in the zoo.

## Optional fuzz targets

`HandleRemoteTeleport`, `HandleRemoteAsset`, `HandleRemoteStream` all decode untrusted bytes. Go fuzz targets would harden them without heavy test scaffolding.

## Package rename window

When we are ready to break: `package net` → `package omnimesh`, drop the import alias requirement, cut `v0.2.0`. Keep as a single coordinated break with CHANGELOG + migration note.

## What we deliberately rejected

- **Merge into bobtorrent/bobble** — would make the mesh app-shaped. Opposite of the point.
- **Hosted mesh service** — out of scope; this repo is the library.
