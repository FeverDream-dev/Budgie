# Budgie

> A simple, consent-based distributed container runtime for LAN and edge environments.

[![Go Reference](https://pkg.go.dev/badge/github.com/FeverDream-dev/Budgie.svg)](https://pkg.go.dev/github.com/FeverDream-dev/Budgie)
[![CI](https://github.com/FeverDream-dev/Budgie/actions/workflows/ci.yml/badge.svg)](https://github.com/FeverDream-dev/Budgie/actions/workflows/ci.yml)
[![License: MPL-2.0](https://img.shields.io/badge/License-MPL_2.0-brightgreen.svg)](LICENSE)

## What is Budgie?

Budgie lets you run containerized applications across multiple Linux machines with automatic failover, no Kubernetes required. Install Budgie on each machine, join them into a trusted cluster, deploy your apps with a simple `budgie.yaml`, and Budgie keeps them running even if a node goes down.

### Key features

- **Single binary install** — one command to get running
- **Zero-config LAN discovery** — nodes find each other automatically
- **Explicit consent model** — no node shares resources without opt-in
- **Local web UI** on port 1234 — see your cluster, deploy apps, manage nodes
- **Stateless failover** — if a node dies, Budgie reschedules its workloads
- **Honest storage semantics** — Budgie tells you exactly what it can and cannot recover
- **Secure by default** — mTLS between nodes, local-only UI unless configured

### What Budgie is not

Budgie is not Kubernetes. It does not replace k8s for large-scale orchestration. It does not claim seamless stateful migration. It does not silently join machines into clusters. It is designed for home labs, small businesses, and edge deployments where simplicity matters more than feature completeness.

## Quick start

```bash
# Install (Linux, requires Docker)
curl -fsSL https://budgie.dev/install.sh | sh

# Start the Budgie daemon
sudo budgie daemon

# Open the UI
open http://localhost:1234

# Or use the CLI
budgie status
budgie deploy ./budgie.yaml
```

## Example budgie.yaml

```yaml
app: my-web-app
image: nginx:latest
replicas: 2
ports:
  - 8080:80
env:
  - FOO=bar
healthcheck:
  path: /
  interval: 10s
  timeout: 3s
restart_policy: always
failover_priority: high
storage_mode: ephemeral
```

## Project status

Budgie is in **active development**. See [docs/roadmap.md](docs/roadmap.md) for the full milestone plan.

| Phase | Status |
|-------|--------|
| Phase 0: Discovery and specification | In progress |
| Phase 1: Repo bootstrap | Pending |
| Phase 2: Local single-node | Pending |
| Phase 3: Peer discovery and trust | Pending |
| Phase 4: Stateless scheduling and failover | Pending |
| Phase 5: Cluster coordination and event model | Pending |
| Phase 6: Storage and recovery alpha | Pending |
| Phase 7: Hardening | Pending |
| Phase 8: Packaging and adoption | Pending |

## Documentation

- [Product Vision](docs/product-vision.md)
- [Architecture](docs/architecture.md)
- [budgie.yaml Spec](docs/budgie-yaml-spec.md)
- [Failover Semantics](docs/failover-semantics.md)
- [Storage Modes](docs/storage-modes.md)
- [Threat Model](docs/threat-model.md)
- [Testing Strategy](docs/testing-strategy.md)
- [Roadmap](docs/roadmap.md)
- [Contributing](CONTRIBUTING.md)

## Community

- [GitHub Discussions](https://github.com/FeverDream-dev/Budgie/discussions)
- [Code of Conduct](CODE_OF_CONDUCT.md)
- [Security Policy](SECURITY.md)

## License

Budgie is released under the [Mozilla Public License 2.0](LICENSE).
