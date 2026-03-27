# Roadmap

## Overview

Budgie is developed in phases. Each phase produces a runnable, tested system. No phase depends on a future phase being complete.

## Phase 0: Discovery and Specification

**Status:** In progress

**Goal:** Produce all design documents, risk assessments, and architectural decisions before writing significant code.

**Deliverables:**
- [x] Project brief and vision
- [x] Risk register
- [x] Architecture document
- [x] ADRs (language, structure, runtime, discovery, state, networking)
- [x] Product boundaries document
- [x] Testing strategy
- [x] Governance model
- [x] Roadmap
- [x] Initial repo tree
- [x] budgie.yaml specification

**Exit criteria:** All documents reviewed and committed. Repo is a clean starting point.

---

## Phase 1: Repo Bootstrap

**Status:** Pending

**Goal:** Set up the monorepo with tooling, CI, and a clean developer experience.

**Deliverables:**
- Go module with package structure
- Web UI scaffold (React + Vite + TailwindCSS)
- Makefile with `dev`, `test`, `lint`, `build`, `e2e`, `bench`, `demo` targets
- golangci-lint configuration
- ESLint + Prettier for web UI
- GitHub Actions: CI (lint, test, build), release
- Issue templates (bug, feature, RFC)
- PR template
- .gitignore
- Editor configuration (VS Code, Go, TypeScript)
- Minimal smoke test that proves the toolchain works

**Exit criteria:** `make test` passes. `make lint` passes. CI is green on a PR.

---

## Phase 2: Local Single-Node Budgie

**Status:** Pending

**Goal:** A Budgie agent that runs on one machine, shows local status in the UI, and can deploy/stop workloads.

**Deliverables:**
- Budgie daemon (`budgie daemon`)
- Host inventory collection (CPU, memory, disk, OS, arch, network)
- Docker runtime adapter (list containers, start, stop, logs, inspect)
- Local HTTP API on port 1234
- budgie.yaml parser and validator
- Local deploy/stop/status/logs commands
- Web UI scaffold with dashboard showing:
  - Local node info
  - Docker containers
  - Budgie-managed workloads
- Health checking for Budgie-managed containers
- Structured logging
- Embedded bbolt database for local state

**Exit criteria:** User can run `budgie daemon`, open `http://localhost:1234`, see local machine info and Docker containers, deploy a workload with `budgie.yaml`, and see it running.

---

## Phase 3: Peer Discovery and Trust

**Status:** Pending

**Goal:** Multiple Budgie nodes discover each other, establish trust, and form a cluster.

**Deliverables:**
- LAN discovery (UDP multicast)
- Node identity (Ed25519 key pair, certificate generation)
- Join request/approve/reject flow
- mTLS for all inter-node communication
- Cluster membership management
- Gossip protocol integration (Hashicorp Memberlist)
- UI: cluster view, join requests, node list
- CLI: `join`, `leave`, `nodes`, `approve`, `reject`
- Join tokens for pre-authorized enrollment

**Exit criteria:** User can install Budgie on 3 machines, see join requests in the UI, approve them, and see all nodes in the cluster view.

---

## Phase 4: Stateless Scheduling and Failover

**Status:** Pending

**Goal:** Workloads are scheduled across nodes based on resources, and stateless workloads automatically fail over when a node dies.

**Deliverables:**
- Resource-aware scheduler (CPU, memory, disk, workload count)
- Placement constraints (labels, taints, anti-affinity)
- Scheduler scoring algorithm
- Distributed lock for placement claims
- Heartbeat-based failure detection
- Automatic rescheduling on node failure
- Drain/cordon mode
- UI: workload placement, failover events, drain controls
- CLI: `drain`, `uncordon`
- Restart semantics (never, on_failure, always)
- Failover event logging

**Exit criteria:** User can deploy a workload with 2 replicas, see them placed on different nodes, kill one node, and see the workload rescheduled to a remaining node.

---

## Phase 5: Cluster Coordination and Event Model

**Status:** Pending

**Goal:** Durable cluster state, reconciliation loop, and comprehensive event logging.

**Deliverables:**
- Durable cluster state (membership, desired state, actual state)
- Reconciliation loop (actual state → desired state)
- Append-only event log
- State snapshots for fast recovery
- Event streaming via SSE
- Split-brain detection and handling
- UI: event log, audit trail, cluster history
- Audit logging for administrative actions

**Exit criteria:** Cluster state survives agent restarts. Events are queryable. Reconciliation keeps actual state converging toward desired state.

---

## Phase 6: Storage and Recovery Alpha

**Status:** Pending

**Goal:** Explicit storage modes with honest semantics and backup/restore workflows.

**Deliverables:**
- Ephemeral storage mode (container filesystem)
- Host-local storage mode (bind mount, no failover)
- Replicated storage mode (snapshot + replication)
- Snapshot creation and management
- Snapshot restore on failover
- Backup command (cluster state + snapshots)
- Restore command
- Storage mode documentation and warnings in UI
- CLI: `backup`, `restore`
- Volume path validation and security

**Exit criteria:** User can deploy a workload with replicated storage, fail over, and see data restored from snapshot. Documentation clearly states RPO and RTO.

---

## Phase 7: Hardening

**Status:** Pending

**Goal:** Security review, edge case handling, and performance optimization.

**Deliverables:**
- Security audit (external review if possible)
- Network partition handling improvements
- Split-brain analysis and testing
- Timeout and backoff tuning
- Upgrade/rollback behavior
- Version skew policy enforcement
- Performance benchmarks and optimization
- Load testing (10 nodes, 100 workloads)
- Fuzz testing for config parsing and scheduling
- Documentation review and update

**Exit criteria:** All chaos tests pass. Benchmarks documented. No known critical or high-severity issues.

---

## Phase 8: Packaging and Adoption

**Status:** Pending

**Goal:** Easy installation, good documentation, and a welcoming onboarding experience.

**Deliverables:**
- One-command installer script
- Systemd service unit file
- Release artifacts (Linux amd64/arm64)
- Docker image
- Onboarding guide
- Home lab guide
- Production caveats document
- Demo examples (web app, database, monitoring stack)
- Architecture diagrams
- Screenshots and screen recordings
- Contributing guide
- Changelog automation

**Exit criteria:** A new user can install Budgie with one command, deploy a demo app, and see it running across multiple nodes within 15 minutes.

---

## Post-1.0

- Windows/macOS support
- Containerd/Podman runtime adapters
- Custom discovery plugins
- DNS-based service discovery
- Network policies between workloads
- RBAC for multi-user clusters
- GPU scheduling
- Multi-cluster federation
- Tailscale/WireGuard integration
- Package registry / marketplace
- OpenTelemetry tracing
- Auto certificate rotation
- External secret providers (Vault, AWS Secrets Manager)
- Custom scheduler plugins

## Risk register

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| Distributed consensus bugs | High | High | Use proven library (Memberlist), extensive testing |
| Docker API compatibility breaks | Medium | Medium | Pin API version, test against multiple Docker versions |
| Network partition edge cases | Medium | High | Chaos testing, clear documentation |
| Storage data loss during failover | Medium | High | Explicit storage modes, no false promises |
| Performance at scale | Medium | Medium | Benchmarks early, optimize bottlenecks |
| Security vulnerabilities | Medium | High | Threat model, security audit, responsible disclosure |
| Scope creep | High | Medium | Strict phase boundaries, ADR process |
| Contributor burnout | Medium | Medium | Clear roadmap, good first issues, responsive reviews |
