# Failover Semantics

## Overview

This document describes exactly what happens when things go wrong in a Budgie cluster. Every behavior is specified, every limitation is stated, and every edge case is documented.

## Failure detection

### Heartbeat mechanism

Each node sends heartbeats to every other node in the cluster via the gossip protocol.

| Parameter | Default | Description |
|-----------|---------|-------------|
| `heartbeat.interval` | 5s | How often a node sends heartbeats |
| `heartbeat.timeout` | 15s | How long before a node is marked "suspect" |
| `heartbeat.dead_threshold` | 30s | How long before a node is marked "dead" |

### State transitions

```
healthy → suspect → dead → removed
  ↑                    │
  └────────────────────┘ (node rejoins)
```

- **healthy**: Node has sent heartbeats within the timeout window
- **suspect**: Node has missed heartbeats but hasn't reached the dead threshold. No action taken yet — this handles temporary network glitches.
- **dead**: Node has exceeded the dead threshold. Failover begins.
- **removed**: Node has been explicitly removed from the cluster by an administrator or hasn't rejoined within the removal grace period (default: 24 hours).

### Why two thresholds?

A single threshold would cause unnecessary failovers during brief network partitions. The suspect phase provides a buffer:
- If the node comes back during the suspect phase, nothing happens
- If the node stays suspect for the full dead threshold, failover begins
- This means there's always a 30-second minimum detection time before failover

## Failover process

### Step-by-step

1. **Detection**: Node B hasn't sent heartbeats for 30 seconds. Node A marks Node B as "dead" via gossip.

2. **Propagation**: The "dead" status propagates through the cluster via gossip. All nodes agree within 2 * gossip interval (10s).

3. **Identification**: The scheduler on each healthy node identifies workloads running on the dead node.

4. **Classification**: Each workload is classified:
   - **Stateless + ephemeral storage**: Safe to reschedule immediately
   - **Stateless + host_local storage**: Safe to reschedule, but data on dead node is orphaned
   - **Stateless + replicated storage**: Safe to reschedule, restore from latest snapshot
   - **Stateful**: Marked as "failed" — do NOT automatically reschedule

5. **Placement**: The scheduler evaluates placement for each reschedulable workload:
   - Filter nodes that have capacity and matching constraints
   - Score candidates
   - Select best node
   - For replicated storage: ensure the target node has the latest snapshot

6. **Execution**: The agent on the target node:
   - Pulls the container image (if not cached)
   - For replicated storage: restores the latest snapshot
   - Starts the container
   - Begins health checking

7. **Confirmation**: The new container reports healthy. The workload is marked as "running" on the new node.

8. **Event**: A failover event is logged with:
   - Timestamp
   - Source node (dead)
   - Target node (new)
   - Workload ID
   - Storage mode
   - Downtime duration
   - Data loss assessment (for replicated: time since last snapshot)

### Timeline example

```
T+0s:    Node B goes offline
T+15s:   Node B marked "suspect" by other nodes
T+30s:   Node B marked "dead"
T+40s:   Failover decisions propagated through cluster
T+45s:   Scheduler begins rescheduling workloads
T+46s:   Container images pulled on target nodes
T+50s:   New containers starting (ephemeral)
T+60s:   Health checks passing
T+60s:   Failover complete for ephemeral workloads

T+50s:   Snapshot restore begins (replicated)
T+120s:  Snapshot restore complete
T+125s:  Container starting
T+130s:  Health check passing
T+130s:  Failover complete for replicated workloads
```

## What does NOT trigger failover

| Scenario | Behavior |
|----------|----------|
| Container crash | Handled by restart policy, not failover |
| High CPU/memory | Alert generated, no failover |
| Disk pressure | Alert generated, no new workloads scheduled |
| Network latency spike | May cause suspect marking, but recovers if heartbeats resume |
| Single container in a multi-replica set failing | Remaining replicas continue, failed one restarts per policy |
| All replicas of a workload failing | Workload marked as "degraded", not failed over (same node issue) |

## Drain vs failover

**Failover** is reactive — it happens when a node becomes unavailable unexpectedly.

**Drain** is proactive — an administrator explicitly marks a node for maintenance:

```
budgie drain node-b
```

Drain behavior:
1. Node is marked "cordoned" (no new workloads scheduled)
2. Existing workloads are gracefully rescheduled one at a time
3. Each workload is stopped cleanly (SIGTERM → 30s grace → SIGKILL)
4. Workloads with host_local storage: data is NOT migrated
5. Workloads with replicated storage: latest snapshot is ensured before move
6. Node remains in cluster but shows "drained" status
7. `budgie uncordon node-b` makes it schedulable again

## Split-brain handling

If the cluster partitions into two groups that can't communicate:

1. Each partition continues operating independently
2. The minority partition (fewer than half the nodes) enters "standby mode":
   - No new workload placements
   - No failover actions
   - Existing workloads continue running
   - UI shows "partitioned" warning
3. The majority partition continues normal operation
4. When the partition heals:
   - Nodes compare state and merge
   - Conflicts resolved by: latest timestamp wins for desired state, majority decision for membership
   - Any workloads started during partition are reconciled
   - Duplicate workloads are stopped on the minority side

**Edge case: Equal partition (50/50):**
- Both sides enter standby mode
- No failover occurs
- Administrator must intervene to resolve
- This is documented as a known limitation for even-numbered clusters (recommend odd-numbered clusters)

## Node rejoin behavior

When a previously dead node comes back online:

1. Node contacts known peers via gossip
2. Peers verify the node's identity (certificate check)
3. Node receives current cluster state
4. Node compares its local state with cluster state:
   - Workloads that were moved during failover: NOT restarted on this node
   - Workloads that are still assigned to this node: restarted
   - Local data volumes: left intact (for host_local and replicated modes)
5. Node rejoins as a healthy member

## Limitations and caveats

1. **Minimum cluster size for failover**: 2 nodes. A single-node cluster has no one to fail over to.

2. **Failover is not instant**: There's always a detection delay (30s minimum) plus scheduling and container startup time.

3. **Stateful workloads are not auto-failovered**: Only stateless workloads with ephemeral storage are guaranteed to restart without data loss.

4. **Replicated failover has downtime**: Snapshot restore takes time proportional to data size.

5. **Port conflicts**: If the target node already has the required ports in use, the workload cannot be placed there.

6. **Image pull time**: If the target node doesn't have the container image cached, pull time adds to failover duration.

7. **Cascading failures**: If multiple nodes fail simultaneously, remaining nodes may not have enough capacity. Workloads are queued and scheduled as capacity becomes available.

8. **Network partitions**: As described above, minority partitions go to standby. Workloads on the minority side continue running but cannot fail over.

## Testing failover

All failover behaviors must be verified by:
- Unit tests for state machine transitions
- Integration tests for detection and propagation
- E2E tests for complete failover flows
- Chaos tests for network partitions and node failures
- Benchmark tests for failover timing

See [docs/testing-strategy.md](testing-strategy.md) for the full testing plan.
