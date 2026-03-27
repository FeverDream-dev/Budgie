# ADR-0008: Node Identity and Trust Model

## Status

Accepted

## Context

Budgie nodes must identify themselves and establish trust before communicating. We need a model that is secure, simple, and doesn't require external infrastructure.

## Decision

Each node generates an Ed25519 key pair on first run. Node identity is the SHA-256 hash of the public key, encoded in base62. Trust is established through an explicit join approval flow. Inter-node communication uses mTLS with certificates signed by a cluster CA.

## Key generation

```go
// On first run
publicKey, privateKey, _ := ed25519.GenerateKey(rand.Reader)
nodeID := base62.Encode(sha256.Sum256(publicKey))
```

## Trust bootstrap

### Single-node cluster (first node)

1. Node generates key pair
2. Node self-signs a CA certificate using its key
3. Node creates a self-signed node certificate signed by its CA
4. Node starts as a single-node cluster

### Joining a cluster

1. New node generates key pair
2. New node sends join request (signed with its private key) to a cluster member
3. Cluster member validates the request signature
4. Cluster member presents join request to administrator (UI/CLI)
5. Administrator approves or rejects
6. On approval: cluster CA signs a certificate for the new node
7. New node receives its certificate and joins the cluster

### Join tokens (pre-authorized)

1. Administrator generates a join token: `budgie token create`
2. Token contains: cluster CA public key, token ID, expiry, signature
3. New node presents token to any cluster member
4. Cluster member validates token (not expired, not already used, signature valid)
5. Cluster member issues certificate to new node
6. Token is marked as used

## Certificate structure

```
Node Certificate:
  - Subject: CN=<nodeID>
  - Issuer: CN=budgie-cluster-ca
  - Validity: 365 days
  - Extensions:
    - nodeID: <nodeID>
    - capabilities: [compute, storage]
    - clusterID: <cluster-fingerprint>
```

## mTLS communication

All inter-node gRPC connections use mTLS:
- Client presents its node certificate
- Server presents its node certificate
- Both validate the other's certificate against the cluster CA
- Certificate includes node ID and capabilities for authorization

## Key storage

- Private key: `/var/lib/budgie/keys/node.key` (permissions: 0600)
- Public key: `/var/lib/budgie/keys/node.pub` (permissions: 0644)
- Node certificate: `/var/lib/budgie/keys/node.crt` (permissions: 0644)
- CA certificate: `/var/lib/budgie/keys/ca.crt` (permissions: 0644)

## Consequences

### Positive
- No external PKI infrastructure needed
- Self-contained trust bootstrap
- Join tokens enable pre-authorized enrollment
- mTLS provides strong authentication and encryption

### Negative
- CA private key must be protected (on the bootstrap node)
- Certificate rotation is manual in v1
- Lost CA key = cannot add new nodes without cluster reinitialization
- Node compromise requires certificate revocation (manual in v1)

### Alternatives considered
- **SPIFFE/SPIRE**: Powerful but complex, overkill for v1
- **WireGuard keys**: Good for networking but not for application-level identity
- **Pre-shared keys**: Simpler but doesn't scale (O(N²) key distribution)
- **External CA (cfssl, step-ca)**: Adds infrastructure dependency

## Future work

- Automatic certificate rotation
- Certificate revocation list
- Multi-CA support for cluster federation
- Hardware security module (HSM) integration
