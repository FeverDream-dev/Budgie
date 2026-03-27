# Storage Modes

## Philosophy

Budgie does not pretend that all storage can be safely migrated between nodes. Each storage mode has explicit semantics, documented limitations, and clear recovery procedures. Users choose the mode that matches their data durability requirements.

## Storage modes

### 1. Ephemeral

**Description:** Container filesystem only. Data exists only while the container is running.

**Behavior:**
- No volumes are mounted
- Container gets a fresh filesystem on every start
- Data is lost on container stop, restart, or removal
- Failover creates a new container with a clean filesystem

**Use cases:**
- Stateless web servers
- API gateways
- Task runners
- Any workload that doesn't need persistent data

**Configuration:**
```yaml
app: my-app
storage_mode: ephemeral
```

**Failover behavior:** Instant. New container starts with clean state. No data loss because no data was persisted.

### 2. Host-local

**Description:** Data stored on the host's filesystem. Persists across container restarts on the same node, but does NOT move with failover.

**Behavior:**
- A bind mount or named volume is created on the host
- Data survives container restarts on the same node
- If the node goes down, the data remains on that node's disk
- Budgie does NOT copy or replicate the data during failover
- When the workload is rescheduled, it starts with a new empty volume on the new node
- The original data on the failed node is NOT automatically recovered

**Use cases:**
- Local caches that can be rebuilt
- Logs that are shipped to an external system
- Data that can be regenerated
- When the user accepts that data is node-local

**Configuration:**
```yaml
app: my-app
storage_mode: host_local
volumes:
  - /var/data/my-app:/data
```

**Failover behavior:** Workload restarts on a new node with an empty volume. Data on the original node is intact but not automatically recovered. Manual recovery required.

**Recovery procedure:**
1. Fix or replace the failed node
2. Budgie marks the old node as rejoinable
3. Workload is NOT automatically moved back — user must manually decide
4. User can copy data from old node's volume to new node's volume

### 3. Replicated

**Description:** Data is periodically snapshotted and replicated across nodes. Failover requires backup/restore with downtime.

**Behavior:**
- A volume is created on the host
- Budgie takes periodic snapshots (configurable interval, default: 5 minutes)
- Snapshots are replicated to one or more other nodes (configurable replication factor, default: 2)
- On failover, Budgie restores the latest available snapshot to the new node
- There is a recovery window between the last snapshot and the failure
- Data written after the last snapshot is lost

**Use cases:**
- Databases where some data loss is acceptable
- Configuration stores
- File repositories
- When the user needs durability but can tolerate RPO > 0

**Configuration:**
```yaml
app: my-app
storage_mode: replicated
volumes:
  - /var/data/my-app:/data
replication:
  factor: 2
  snapshot_interval: 5m
  retention: 24h
```

**Failover behavior:**
1. Node fails
2. Budgie identifies the latest snapshot for the workload
3. Budgie selects a target node with available capacity
4. Budgie restores the snapshot to the target node (takes time proportional to data size)
5. Budgie starts the container on the target node
6. Downtime = snapshot restore time + container start time

**Recovery Point Objective (RPO):** Up to `snapshot_interval` of data loss.
**Recovery Time Objective (RTO):** Snapshot restore time + container start time.

**Limitations:**
- Not suitable for workloads with zero RPO requirements
- Snapshot restore causes downtime
- Large volumes increase restore time
- Replication consumes network and disk bandwidth
- Concurrent writes during snapshot are not guaranteed consistent (application-level consistency required)

## What Budgie will NOT support in v1

| Feature | Reason |
|---------|--------|
| Live migration | Requires block-level replication, complex consistency guarantees |
| Seamless stateful failover | Would require shared storage (NFS, Ceph) or distributed filesystem |
| Cross-node volume mounting | Would require network filesystem integration |
| Snapshot consistency for running databases | Requires application-aware quiescing |
| Encryption at rest | Deferred to v1.1 |

## Storage mode comparison

| Property | Ephemeral | Host-local | Replicated |
|----------|-----------|------------|------------|
| Data survives restart | No | Yes (same node) | Yes (same node) |
| Data survives node failure | N/A | No | Partial (up to last snapshot) |
| Automatic failover | Yes (clean) | Yes (data lost) | Yes (data restored from snapshot) |
| RPO | N/A | ∞ | snapshot_interval |
| RTO | ~seconds | ~seconds | minutes (depends on data size) |
| Network overhead | None | None | Snapshot replication |
| Disk overhead | None | 1x | 1x + replication factor |
| Complexity | None | None | Medium |

## Decision guide

```
Does your workload need persistent data?
├── No → ephemeral
└── Yes
    ├── Can you tolerate data loss on node failure?
    │   ├── Yes → host_local
    │   └── No → replicated
    │       ├── Can you tolerate some data loss (up to 5 min)?
    │       │   ├── Yes → replicated (default)
    │       │   └── No → use external storage (NFS, database with replication)
    │       └── Can you tolerate downtime for restore?
    │           ├── Yes → replicated
    │           └── No → use external storage with HA
```

## Implementation notes

- Storage mode is per-workload, not per-node
- A node can host workloads with different storage modes simultaneously
- Volume paths are validated to prevent host root escapes
- Replicated snapshots use content-addressable storage to deduplicate data
- Snapshot metadata includes: timestamp, workload ID, node ID, size, checksum
