# ADR-0007: Embedded Persistence with bbolt

## Status

Accepted

## Context

Budgie needs local persistence for cluster state, desired state, event log, and configuration. Options include: embedded KV store, SQLite, flat files, or external database.

## Decision

Use bbolt (a fork of BoltDB) as the embedded key-value store for all local persistence.

## Rationale

1. **Embedded**: No external dependency, no separate process to manage
2. **Pure Go**: Single binary deployment, easy cross-compilation
3. **ACID transactions**: Safe for concurrent reads and writes
4. **Btree-based**: Good performance for both sequential and random access
5. **Proven**: Used by etcd (pre-Raft), InfluxDB, and other production systems
6. **Simple API**: Key-value with buckets, no schema to manage

## Data model

```
budgie.db
├── bucket: nodes
│   ├── node:<id> → Node protobuf/JSON
│   └── node:<id>:cert → certificate PEM
├── bucket: workloads
│   ├── workload:<app>:desired → WorkloadSpec
│   └── workload:<app>:actual:<node_id> → WorkloadStatus
├── bucket: placements
│   └── placement:<app>:<replica> → Placement (node_id, version)
├── bucket: events
│   └── event:<timestamp>:<id> → Event
├── bucket: config
│   └── node_config → NodeConfig JSON
└── bucket: snapshots
    └── snapshot:<app>:<timestamp> → Snapshot metadata
```

## Consequences

### Positive
- No external database dependency
- ACID guarantees
- Good read performance
- Simple backup (copy the database file)

### Negative
- No SQL queries (must scan buckets for complex queries)
- Single-writer (only one process can write at a time — acceptable for single-node agent)
- Database file grows indefinitely without compaction (must implement cleanup)
- Not suitable for multi-tenant workloads

### Alternatives considered
- **SQLite**: SQL is powerful but adds CGO dependency (or use modern pure-Go SQLite)
- **Badger (LSM tree)**: Better write performance but more complex, higher memory usage
- **Flat files (JSON/YAML)**: Simple but no ACID, no concurrent access
- **etcd**: External dependency, overkill for local state
- **Redis**: External dependency, not persistent by default

## Future work

- Evaluate modern pure-Go SQLite (modernc.org/sqlite) if SQL queries become necessary
- Implement database compaction
- Add WAL mode for better crash recovery
