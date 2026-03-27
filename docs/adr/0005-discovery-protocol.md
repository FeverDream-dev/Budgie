# ADR-0005: Discovery Protocol Choice

## Status

Accepted

## Context

Budgie nodes need to discover each other on a LAN. Multiple approaches exist: multicast DNS, custom UDP, UDP broadcast, or relying on an external service.

## Decision

Use UDP multicast on a dedicated port (19520) for LAN discovery. Use Hashicorp Memberlist for cluster membership and gossip. Design a pluggable `DiscoveryProvider` interface for future extensions.

## Rationale

1. **UDP multicast**: Zero-configuration, works on standard LANs, no external dependency
2. **Dedicated port**: Avoids conflicts with mDNS (5353) and other services
3. **Memberlist**: Proven library for gossip-based membership, used in production by Consul, Nomad
4. **Pluggable interface**: Future discovery methods (Tailscale, WireGuard, static config) can be added

## Discovery protocol

1. Each node broadcasts a UDP multicast message every 5 seconds
2. Message contains: node ID (public key fingerprint), version, capabilities, listener addresses
3. Receiving nodes attempt TCP connection for membership handshake
4. Memberlist handles the rest: gossip, failure detection, state propagation

## Memberlist configuration

```go
config := memberlist.DefaultLANConfig()
config.Name = nodeID
config.BindAddr = "0.0.0.0"
config.BindPort = 7946
config.AdvertiseAddr = nodeIP
config.AdvertisePort = 7946
config.GossipInterval = 1 * time.Second
config.PushPullInterval = 30 * time.Second
config.ProbeInterval = 1 * time.Second
config.ProbeTimeout = 500 * time.Millisecond
config.SuspicionMult = 4
config.RetransmitMult = 4
```

## Pluggable interface

```go
type DiscoveryProvider interface {
    Discover(ctx context.Context) ([]PeerInfo, error)
    Advertise(ctx context.Context, info PeerInfo) error
    Close() error
}

type LANDiscovery struct { /* multicast implementation */ }
type StaticDiscovery struct { /* configured peer list */ }
// Future: TailscaleDiscovery, WireGuardDiscovery
```

## Consequences

### Positive
- Zero-config LAN discovery
- Proven gossip library
- Extensible for future discovery methods

### Negative
- Multicast doesn't cross routers (requires manual configuration for cross-subnet)
- UDP multicast may be blocked on some networks
- Memberlist adds a dependency (but it's a well-maintained Hashicorp library)

### Alternatives considered
- **mDNS (Avahi/Bonjour)**: Complex API, platform-dependent, conflicts possible
- **UDP broadcast**: Doesn't work across subnets at all, noisier
- **Central registry**: Requires a bootstrap service, not zero-config
- **Custom protocol**: Reinventing the wheel, high risk of bugs

## Future work

- Tailscale discovery adapter
- WireGuard discovery adapter
- DNS-SD discovery adapter
- Cross-subnet relay nodes
