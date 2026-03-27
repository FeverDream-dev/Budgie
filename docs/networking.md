# Networking

## Overview

Budgie networking has two layers: node-to-node communication (cluster internals) and workload networking (application access). This document describes both.

## Node-to-node communication

### Ports

| Port | Protocol | Purpose |
|------|----------|---------|
| 1234 | HTTP | Local API and web UI |
| 7946 | TCP+UDP | Gossip protocol (memberlist) |
| 7947 | TCP | gRPC inter-node API |
| 19520 | UDP | LAN discovery multicast |

### Local API (:1234)

- Binds to `127.0.0.1` by default
- Configurable bind address via `api.bind_address`
- Optional authentication token for remote access
- Serves web UI static assets
- REST API + SSE for events

### Gossip (:7946)

- Uses Hashicorp Memberlist for cluster membership
- TCP for state transfer, UDP for gossip messages
- mTLS encryption (certificates issued by cluster CA)
- Configurable bind address and port

### Inter-node gRPC (:7947)

- Used for: workload deployment commands, state queries, health probes, snapshot transfer
- mTLS encryption
- Streaming support for log tailing and event subscription
- Configurable bind address and port

### LAN Discovery (:19520)

- UDP multicast on `239.192.0.1:19520`
- Broadcasts node ID, version, and capabilities every 5 seconds
- Listens for broadcasts from other nodes
- Does NOT transmit sensitive data
- Can be disabled via `discovery.lan.enabled: false`

## Discovery architecture

### LAN discovery (v1)

```
Node A                    Node B                    Node C
  │                         │                         │
  │── multicast hello ─────►│                         │
  │                         │── multicast hello ─────►│
  │◄── multicast hello ─────│                         │
  │                         │                         │
  │── TCP handshake (mTLS) ►│                         │
  │◄── membership response ─│                         │
  │                         │── TCP handshake (mTLS) ►│
  │                         │◄── membership response ─│
```

**Discovery message format:**
```json
{
  "node_id": "abc123",
  "version": "0.1.0",
  "capabilities": ["compute", "storage"],
  "addresses": ["192.168.1.10:7946"],
  "timestamp": 1700000000
}
```

**Limitations:**
- Only works within the same L2 broadcast domain
- Does not cross routers or VLANs without configuration
- Multicast may be blocked by some network equipment

### Cross-subnet discovery (v1, manual)

For nodes on different subnets:
1. Configure `discovery.lan.enabled: false`
2. Configure `discovery.peers` with explicit peer addresses
3. Use join tokens for initial trust establishment

### Pluggable networking layer (v2+)

The discovery layer is designed as an interface to allow future implementations:
- WireGuard-based overlay network
- Tailscale integration
- Custom SDN plugins
- Cloud VPC peering

```go
type DiscoveryProvider interface {
    Discover(ctx context.Context) ([]PeerInfo, error)
    Advertise(ctx context.Context, info PeerInfo) error
}
```

## Workload networking

### Port mapping

Budgie uses Docker's port mapping for workload network access:

```yaml
ports:
  - 8080:80      # Map host port 8080 to container port 80
  - 8443:443     # Map host port 8443 to container port 443
```

**Behavior:**
- Ports bind to `0.0.0.0` by default (all interfaces)
- Configurable bind address per port: `127.0.0.1:8080:80`
- Port conflicts are detected during scheduling — workload will not be placed on a node where the port is already in use
- When a workload fails over, the new node must have the required ports available

### Service discovery

Budgie does not implement a DNS-based service discovery in v1. Workloads access each other by:
1. Known IP addresses (configured in environment variables)
2. External service discovery (Consul, etcd, etc.)
3. Docker embedded DNS (for containers on the same node)

**v2 plan:** Simple DNS service: `<app>.budgie.local` resolves to the IP of any node running the app.

### Network policies

Budgie does not enforce network policies between workloads in v1. All workloads on the same node can communicate with each other unless restricted by Docker network configuration.

**v2 plan:** Simple allow/deny rules per workload.

## Firewall considerations

Budgie requires the following firewall rules:

```bash
# For LAN discovery (optional, can be disabled)
sudo ufw allow 19520/udp

# For cluster communication
sudo ufw allow 7946/tcp
sudo ufw allow 7946/udp
sudo ufw allow 7947/tcp

# For local API and UI (localhost only by default)
# No firewall rule needed for 127.0.0.1:1234
# For remote access:
# sudo ufw allow 1234/tcp
```

## Security considerations

- All node-to-node communication is encrypted with mTLS
- Discovery messages contain only non-sensitive metadata
- The local API is localhost-only by default
- Remote API access requires explicit configuration and authentication
- Budgie does not open inbound ports for workload traffic — that's handled by Docker port mapping
- No NAT traversal or hole punching — Budgie assumes L2/L3 connectivity between nodes

## Testing networking

See [docs/testing-strategy.md](testing-strategy.md) for network partition and latency testing approaches.
