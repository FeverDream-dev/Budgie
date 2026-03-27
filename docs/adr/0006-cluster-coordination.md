# ADR-0006: Cluster Coordination with Memberlist

## Status

Accepted

## Context

Budgie needs cluster membership management, state propagation, and failure detection. Options include: Raft consensus, CRDTs, gossip-only, or a centralized store.

## Decision

Use Hashicorp Memberlist for membership and gossip. Use memberlist's built-in state propagation for lightweight state sharing. Use optimistic locking with bbolt for local state mutations.

## Rationale

1. **No single leader**: Budgie's design is peer-to-peer; Raft would add unnecessary complexity
2. **Memberlist is proven**: Used in Consul, Nomad, and other production systems
3. **Eventual consistency is acceptable**: Budgie can tolerate brief inconsistencies in cluster state
4. **Simpler than Raft**: No leader election, no log replication, no commit latency
5. **Optimistic locking**: For operations that need consistency (scheduling, membership changes), use compare-and-swap on local state

## What Memberlist provides

- **Membership**: Node join, leave, failure detection
- **Gossip**: Efficient state propagation O(log N) messages
- **Failure detection**: SWIM protocol with suspicion mechanism
- **State transfer**: Full state sync for new or rejoining nodes

## What Memberlist does NOT provide

- **Strong consistency**: State changes may not be immediately visible to all nodes
- **Linearizable operations**: No total ordering of events
- **Distributed locks**: Must be implemented separately

## Consistency model

Budgie uses a "consistent enough" model:

1. **Desired state**: Eventually consistent via gossip. Multiple nodes can propose changes; last-writer-wins based on timestamp.
2. **Membership**: Memberlist provides strong eventual consistency. Suspicion mechanism prevents flapping.
3. **Scheduler placement**: Optimistic locking. Node claims a placement; if another node claimed it first, retry.
4. **Audit log**: Append-only, locally durable, propagated via gossip. Ordering is best-effort.

## Distributed locking

For scheduler placement decisions:

```go
type PlacementLock struct {
    WorkloadID string
    NodeID     string
    Timestamp  time.Time
    Version    int
}
```

1. Node reads current placement from local state
2. Node proposes new placement with incremented version
3. Node writes to local state with CAS (compare-and-swap)
4. Node gossips the new placement
5. If CAS fails (version mismatch), node re-reads and retries

## Consequences

### Positive
- No single point of failure
- Simpler than Raft
- Well-tested library
- Good performance for cluster sizes up to ~100 nodes

### Negative
- No strong consistency guarantees
- Split-brain possible (mitigated by suspicion mechanism)
- Not suitable for scenarios requiring linearizable operations

### Alternatives considered
- **Raft (etcd)**: Strong consistency but adds operational complexity, leader election, and a dependency on etcd
- **CRDTs**: Good for concurrent writes but complex to implement correctly
- **Custom gossip**: High risk of bugs, Memberlist is battle-tested
- **Centralized (Redis, PostgreSQL)**: Single point of failure, doesn't fit LAN-first design

## Future work

- Evaluate Raft for stateful workloads where strong consistency is needed
- Add quorum-based decisions for critical operations
- Implement proper distributed locking with TTL
