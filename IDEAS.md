# Ideas

Creative / aggressive architectural pivots and expansions. Parking lot — nothing here is committed direction until it survives a builder-loop cycle (and, if high-impact, multi-model consensus).

## Transport seam

Abstract the WebSocket peer link behind a small `PeerLink` interface so an in-memory or QUIC transport can drop in for tests and future NAT work. Cheap to spike; would make mesh_streaming tests hermetic.

## Presence layer

DiscoveryBeacon today is UDP broadcast only. A pluggable `Presence` interface (broadcast / mDNS / static list) would help laptop-LAN and CI cases without baking in a discovery strategy.

## Optional fuzz targets

`HandleRemoteTeleport`, `HandleRemoteAsset`, `HandleRemoteStream` all decode untrusted bytes. Go fuzz targets would harden them without heavy test scaffolding.

## Package rename window

When we are ready to break: `package net` → `package omnimesh`, drop the import alias requirement, cut `v0.2.0`. Keep as a single coordinated break with CHANGELOG + migration note.

## What we deliberately rejected

- **Merge into bobtorrent/bobble** — would make the mesh app-shaped. Opposite of the point.
- **Hosted mesh service** — out of scope; this repo is the library.
