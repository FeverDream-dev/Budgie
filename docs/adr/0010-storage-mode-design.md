# ADR-0010: Storage Mode Design

## Status

Accepted

## Context

Budgie needs to support different storage semantics for workloads. Some workloads are stateless, some need local persistence, and some need durability across node failures.

## Decision

Implement three storage modes: `ephemeral`, `host_local`, and `replicated`. Each mode has explicit, documented semantics. Budgie does not claim capabilities it cannot provide.

## Design principles

1. **Explicit over implicit**: The storage mode is a required field in budgie.yaml (with a default of `ephemeral`)
2. **Honest documentation**: Each mode clearly states what it can and cannot do
3. **No false promises**: Budgie never claims seamless stateful migration
4. **Opt-in complexity**: Simple mode (ephemeral) is the default; more complex modes require explicit configuration

## Mode definitions

### Ephemeral
- No persistent volumes
- Container filesystem only
- Data lost on container removal
- Instant failover (no data to move)

### Host-local
- Bind mount to host filesystem
- Data survives container restart on same node
- Data NOT moved during failover
- Failover creates new container with empty volume
- Original data intact on failed node for manual recovery

### Replicated
- Bind mount to host filesystem
- Periodic snapshots (configurable interval)
- Snapshots replicated to other nodes
- On failover: restore latest snapshot to new node
- RPO = snapshot interval, RTO = restore time
- Downtime during snapshot restore

## Why not NFS/Ceph/shared storage?

1. **Complexity**: Requires external infrastructure setup
2. **Failure modes**: NFS/Ceph add their own failure modes
3. **Scope**: External shared storage is a separate concern from Budgie's orchestration
4. **v1 goal**: Keep it simple; users who need shared storage can configure it themselves

## Why not live migration?

1. **Block-level replication**: Requires Ceph, DRBD, or similar — too complex for v1
2. **Consistency**: Application-level consistency during migration is hard to guarantee
3. **Downtime**: Even live migration has brief pauses; Budgie is honest about downtime

## Consequences

### Positive
- Clear user expectations
- No overpromising
- Each mode is independently testable
- Simple to explain and document

### Negative
- Replicated mode has RPO > 0 (not zero data loss)
- No live migration for stateful workloads
- Users with shared storage must configure it outside Budgie

### Alternatives considered
- **Single storage mode with options**: Harder to reason about, less clear semantics
- **Kubernetes PVC model**: Too complex for Budgie's target audience
- **Docker volume driver abstraction**: Good idea but premature for v1

## Future work

- NFS/Ceph integration as a storage backend
- Application-aware snapshot quiescing (pre-stop hooks)
- Incremental snapshot replication
- Compression and deduplication for snapshots
