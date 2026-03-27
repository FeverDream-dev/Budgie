# Architecture

## Overview

Budgie is a distributed system composed of identical peer nodes. There is no single leader or control plane. Each node runs the same binary with the same capabilities. Nodes discover each other on the LAN, form a trust cluster, and cooperatively schedule and monitor containerized workloads.

```
┌─────────────────────────────────────────────────────────┐
│                    Budgie Cluster                        │
│                                                         │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐              │
│  │ Node A   │  │ Node B   │  │ Node C   │              │
│  │          │  │          │  │          │              │
│  │ Agent    │  │ Agent    │  │ Agent    │              │
│  │ ├─API    │  │ ├─API    │  │ ├─API    │              │
│  │ ├─Disc.  │◄►│ ├─Disc.  │◄►│ ├─Disc.  │              │
│  │ ├─Sched. │  │ ├─Sched. │  │ ├─Sched. │              │
│  │ ├─Health │  │ ├─Health │  │ ├─Health │              │
│  │ ├─Store  │  │ ├─Store  │  │ ├─Store  │              │
│  │ └─Runtime│  │ └─Runtime│  │ └─Runtime│              │
│  │    │     │  │    │     │  │    │     │              │
│  │  Docker  │  │  Docker  │  │  Docker  │              │
│  │          │  │          │  │          │              │
│  │ UI:1234  │  │ UI:1234  │  │ UI:1234  │              │
│  └──────────┘  └──────────┘  └──────────┘              │
│       ▲             ▲             ▲                     │
│       └─────────────┴─────────────┘                     │
│              mTLS + gRPC / HTTP                         │
└─────────────────────────────────────────────────────────┘
```

## Component breakdown

### 1. Node Agent

The core process that runs on every machine. It manages the local Budgie daemon and coordinates with peers.

**Responsibilities:**
- Collect and report host inventory (CPU, memory, disk, OS, architecture, network interfaces)
- Manage the Docker runtime adapter
- Send heartbeats to peers
- Enforce local policy (resource sharing consent, workload constraints)
- Serve the local HTTP API and web UI
- Stream events to the cluster

**Implementation:**
- Single Go binary with embedded web assets
- Runs as a systemd service
- Configuration via `~/.config/budgie/config.yaml` with env var overrides
- PID file at `/run/budgie/budgie.pid`
- Unix socket for local CLI communication

### 2. Discovery + Trust

Handles how nodes find each other and establish secure communication.

**LAN Discovery:**
- UDP multicast on port 19520 for local subnet discovery
- Advertises: node ID, version, capabilities, IP addresses
- Configurable broadcast interval (default: 5s)
- Optional unicast discovery for cross-subnet scenarios

**Trust Bootstrap:**
- Each node generates an Ed25519 key pair on first run
- Node identity = public key fingerprint (SHA-256, base62)
- Join flow: new node requests join → existing nodes vote (default: any member can approve) → cluster issues a signed membership certificate
- mTLS for all inter-node communication using the cluster CA
- Join tokens for pre-authorized enrollment

**Certificate Strategy:**
- First node in a cluster becomes the bootstrap CA
- Joining nodes receive signed certificates from the CA
- Certificates are scoped to the cluster and expire after 365 days
- Certificate rotation is manual in v1, automatic in v2

### 3. Scheduler

Decides where workloads run. Every node runs the scheduler; placement decisions are conflict-free through optimistic locking.

**Placement Algorithm:**
1. Filter nodes that match workload constraints (labels, resource requirements, storage mode)
2. Score each candidate node based on:
   - Available CPU (weight: 0.3)
   - Available memory (weight: 0.4)
   - Available disk (weight: 0.1)
   - Current workload count (weight: 0.1)
   - Preferred placement hint (weight: 0.1)
3. Select the highest-scoring node
4. Attempt to claim the placement with a distributed lock
5. If lock fails, re-score excluding the claimed node

**Policy Model:**
- `share_compute: true/false` — node-level opt-in for hosting workloads
- `share_storage: true/false` — node-level opt-in for persistent volumes
- `max_workloads: N` — optional cap on concurrent workloads
- `labels: {key: value}` — node labels for placement targeting
- `taints: [{key, effect}]` — node taints to repel workloads (simplified k8s model)
- Workload `placement_preference` — soft hint for preferred node
- Workload `anti_affinity` — avoid co-locating replicas on same node

**Drain/Cordon:**
- `cordon` — mark node as unschedulable, existing workloads continue
- `drain` — cordon + gracefully reschedule existing workloads to other nodes

**Restart Semantics:**
- `never` — do not restart on failure
- `on_failure` — restart up to N times (default: 5)
- `always` — restart indefinitely

### 4. Cluster State

Each node maintains a local copy of cluster state, synchronized via gossip.

**State Model:**
- **Membership**: set of trusted node IDs, their certificates, and capabilities
- **Desired State**: the set of workloads that should be running, their placement, and configuration
- **Actual State**: observed state of each workload (running, stopped, failed, unknown)
- **Event Log**: append-only log of all cluster events (join, leave, deploy, failover, etc.)
- **Leases**: short-lived locks for scheduler placement and leader election

**Synchronization:**
- Gossip protocol using [Hashicorp Memberlist](https://github.com/hashicorp/memberlist) for membership and state propagation
- State convergence within 2 * gossip interval (default: 10s)
- Conflict resolution: last-writer-wins for desired state, quorum for membership changes

**Persistence:**
- Embedded [bbolt](https://github.com/etcd-io/bbolt) database for local state
- State directory: `/var/lib/budgie/`
- Snapshots for backup and restore

### 5. Storage Modes

Budgie supports three storage modes with explicit semantics:

| Mode | Persistence | Failover | Recovery |
|------|------------|----------|----------|
| `ephemeral` | Container lifetime | None | None — data is lost on container removal |
| `host_local` | Host lifetime | None | Manual — data exists on the host but Budgie does not move it |
| `replicated` | Cluster lifetime | Backup/restore with downtime | Automatic snapshots + manual or scripted restore |

See [docs/storage-modes.md](storage-modes.md) for detailed semantics.

### 6. Web UI

Single-page application served on port 1234 by the Budgie agent.

**Pages:**
- **Dashboard**: cluster overview, node health, workload summary, recent events
- **Nodes**: list of cluster members, their status, resources, and policies
- **Node Detail**: CPU/memory/disk history, running workloads, event timeline
- **Workloads**: list of all deployed applications with health indicators
- **Workload Detail**: containers, placement history, logs, events
- **Deploy**: form-based and YAML editor for deploying new workloads
- **Events**: filterable event log with timestamps and severity
- **Settings**: node consent, resource sharing, network configuration
- **Onboarding**: first-run setup flow for new installations

**Tech Stack:**
- TypeScript + React 18 + Vite
- TailwindCSS for styling
- No heavy state management library (React context + hooks)
- API communication via REST with SSE for real-time events

### 7. CLI

Command-line interface for scripting and headless operation.

**Commands:**
```
budgie daemon          Start the Budgie agent
budgie status          Show cluster and node status
budgie nodes           List cluster members
budgie deploy <file>   Deploy a budgie.yaml workload
budgie undeploy <app>  Remove a deployed workload
budgie logs <app>      Stream logs from a workload
budgie drain <node>    Drain a node (reschedule workloads)
budgie uncordon <node> Make a node schedulable again
budgie join <token>    Join a cluster
budgie leave           Leave the cluster
budgie backup          Create a cluster state backup
budgie restore <file>  Restore from a backup
budgie version         Show version information
```

### 8. Observability

**Structured Logging:**
- JSON-formatted logs to stdout
- Log levels: debug, info, warn, error
- Configurable via environment variable `BUDGIE_LOG_LEVEL`
- Log file rotation at `/var/log/budgie/`

**Metrics:**
- Prometheus-compatible `/metrics` endpoint on the API
- Metrics include: node resource utilization, workload counts, heartbeat latency, scheduler decisions, event throughput

**Audit Log:**
- All administrative actions (join, leave, deploy, undeploy, drain, policy change) logged to the event store
- Queryable via the API and UI

**Tracing:**
- Deferred to post-v1. OpenTelemetry instrumentation points will be added but not activated in v1.

## Data flow

```
User deploys app (CLI or UI)
  → API receives budgie.yaml
  → Scheduler evaluates placement
  → Desired state updated
  → Gossip propagates desired state
  → Agent on target node starts container via Docker API
  → Health checker monitors container
  → Events emitted to cluster
  → UI receives events via SSE

Node failure detected
  → Heartbeat timeout (30s default)
  → Gossip marks node as suspected
  → Suspected → confirmed dead (60s default)
  → Scheduler reschedules affected workloads
  → New containers started on healthy nodes
  → Events emitted to cluster
  → UI updates
```

## Failure domains and assumptions

| Failure | Detection | Response |
|---------|-----------|----------|
| Container crash | Docker event stream | Restart per policy |
| Node network partition | Heartbeat timeout | Mark suspected, reschedule if confirmed dead |
| Node hardware failure | Heartbeat timeout | Mark dead, reschedule stateless workloads |
| Split brain | Quorum check | Minority partition goes to standby mode |
| Disk full | Health check | Alert, do not schedule new workloads |
| Config corruption | Validation on startup | Refuse to start, suggest restore |

See [docs/failover-semantics.md](failover-semantics.md) for the complete failure handling specification.
