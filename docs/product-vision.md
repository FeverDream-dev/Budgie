# Product Vision

## Problem

Running containerized applications with high availability across multiple machines is unnecessarily complex. Kubernetes provides enormous power but requires significant operational expertise. Existing simpler tools either lack multi-node coordination, require cloud services, or don't handle failure recovery.

People running home labs, small businesses, and edge deployments need:

- "Always-on" applications across several machines
- Automatic recovery when a machine fails
- A simple mental model — no CRDs, no operators, no control planes to debug
- Clear guarantees about what happens to their data

## Solution

Budgie is a distributed container runtime that provides:

1. **Simple install**: One binary, one daemon per machine
2. **Automatic discovery**: LAN peers find each other without configuration
3. **Explicit trust**: Machines must consent before joining a cluster
4. **Resource-aware scheduling**: Workloads placed based on available capacity
5. **Stateless failover**: If a node dies, its stateless workloads restart elsewhere
6. **Honest storage semantics**: Budgie clearly labels what can and cannot be recovered
7. **Local web UI**: See everything on port 1234 without learning CLI commands

## Target users

| User | Need |
|------|------|
| Home lab enthusiast | Run services across 3-5 machines with automatic failover |
| Small business sysadmin | Keep internal tools available without hiring a k8s operator |
| Edge/IoT operator | Deploy and manage containers across distributed hardware |
| Developer | Test multi-node behavior locally without minikube/kind overhead |

## Design principles

### Simplicity over feature completeness

If a feature adds complexity without clear user value, it doesn't ship in v1. Every configuration option must have a sensible default. Every failure mode must produce a human-readable explanation.

### Consent over convenience

No machine joins a cluster or shares resources without explicit opt-in. No data leaves the LAN unless configured. No workload runs on a node without the owner's permission.

### Honesty over marketing

Budgie documents exactly what it guarantees and what it doesn't. If stateful failover requires downtime for backup/restore, that's stated clearly. If a storage mode has known limitations, they're documented up front.

### Security as a default

All inter-node communication is encrypted. The UI is local-only by default. No telemetry is sent without opt-in. Secrets are never logged.

## Success criteria for MVP

A user can:

1. Install Budgie on 3 Linux machines with a single command each
2. Open the web UI on any machine and see all three nodes
3. Apprope/reject join requests from new nodes
4. Deploy a web application with a `budgie.yaml` file
5. Observe the application running and healthy in the UI
6. Power off one machine and see the application rescheduled to the remaining nodes
7. Power the machine back on and see it rejoin the cluster
8. Understand from the UI and docs exactly what happened and why

## Out of scope for v1

- Windows/macOS support
- Cloud provider integration
- Seamless stateful migration
- Custom resource definitions
- Service mesh
- GPU scheduling
- Multi-cluster federation
- Package registry / marketplace
- SLA guarantees
