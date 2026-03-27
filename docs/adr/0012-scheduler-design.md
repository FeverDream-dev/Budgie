# ADR-0012: Scheduler Design

## Status

Accepted

## Context

Budgie needs to decide where to place workloads across cluster nodes. The scheduler must be resource-aware, policy-driven, and handle conflicts in a distributed environment.

## Decision

Every node runs a scheduler instance. Placement uses a filter-then-score algorithm with optimistic locking for conflict resolution. No single leader scheduler.

## Algorithm

### Step 1: Filter

Remove nodes that cannot host the workload:
- Node is healthy and schedulable (not cordoned/drained)
- Node has opted in to resource sharing (`share_compute: true`)
- Node has sufficient CPU, memory, and disk
- Node matches workload labels/taints constraints
- Node has the required ports available
- For replicated storage: node has the latest snapshot
- Anti-affinity: skip nodes already hosting a replica (if anti_affinity is true)

### Step 2: Score

Score each remaining node:

```
score = (cpu_score * 0.3) + (memory_score * 0.4) + (disk_score * 0.1) + (workload_count_score * 0.1) + (preference_score * 0.1)
```

- `cpu_score`: fraction of available CPU (available / total)
- `memory_score`: fraction of available memory (available / total)
- `disk_score`: fraction of available disk (available / total)
- `workload_count_score`: inverse of current workload count (fewer = better)
- `preference_score`: 1.0 if node matches placement preference, 0.0 otherwise

### Step 3: Select

Pick the highest-scoring node.

### Step 4: Claim

Attempt to write the placement to the cluster state with optimistic locking:
1. Read current placement version
2. Write new placement with version + 1
3. If write fails (version mismatch), re-read and retry from step 1

### Step 5: Execute

The agent on the selected node starts the container.

## Failover scheduling

When a node is marked dead:
1. Identify all workloads on the dead node
2. For each workload, classify by storage mode:
   - Ephemeral: reschedule immediately
   - Host-local: reschedule immediately (data orphaned)
   - Replicated: reschedule after snapshot restore
3. Use the same filter-score-select-claim algorithm
4. Higher failover_priority workloads are scheduled first

## Drain scheduling

When a node is drained:
1. Mark node as cordoned
2. For each workload on the node (one at a time):
   a. Find new placement using filter-score-select-claim
   b. Stop workload gracefully (SIGTERM → 30s → SIGKILL)
   c. For replicated storage: ensure latest snapshot before stop
   d. Start workload on new node
3. Mark node as drained

## Distributed conflict resolution

Since every node runs a scheduler, two nodes may try to place the same workload simultaneously. Optimistic locking ensures only one succeeds:
- First writer wins (lowest version number)
- Second writer detects version mismatch and retries
- Retries are fast (re-read + re-score + re-claim)

## Consequences

### Positive
- No single point of failure (every node can schedule)
- Simple algorithm, easy to understand and debug
- Resource-aware placement
- Policy-driven constraints

### Negative
- Potential for scheduling thrashing under high contention (mitigated by retry with backoff)
- No global optimization (each scheduler optimizes locally)
- Score weights are static (cannot be tuned per-workload in v1)

### Alternatives considered
- **Leader-based scheduler**: Simpler conflict resolution but single point of failure
- **Random placement**: Simplest but wastes resources and ignores constraints
- **Bin packing**: Better resource utilization but more complex, may cause hotspotting
- **Kubernetes scheduler**: Well-proven but too complex for Budgie's needs

## Future work

- Configurable score weights per-workload or per-cluster
- Spread vs bin-packing strategy selection
- Preemption (evict low-priority workloads for high-priority ones)
- Pod topology spread (rack/zone awareness)
- Scheduler plugins for custom scoring
