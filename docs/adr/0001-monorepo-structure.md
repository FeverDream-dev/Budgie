# ADR-0001: Monorepo Structure

## Status

Accepted

## Context

Budgie has multiple components: a Go daemon, a React web UI, tests, and documentation. We need to decide how to organize these in version control.

## Decision

Use a monorepo with the following structure:

```
Budgie/
├── cmd/budgie/          # Main entry point
├── internal/            # Private Go packages (not importable by external code)
│   ├── agent/           # Node agent
│   ├── api/             # HTTP API
│   ├── config/          # Configuration handling
│   ├── discovery/       # Peer discovery
│   ├── health/          # Health checking
│   ├── scheduler/       # Workload scheduling
│   ├── storage/         # Storage management
│   ├── state/           # Cluster state management
│   └── trust/           # Trust and certificate management
├── pkg/                 # Public Go packages (importable by external code)
│   ├── runtime/         # Container runtime abstraction
│   ├── types/           # Shared type definitions
│   └── version/         # Version information
├── web/                 # React web UI
│   ├── src/
│   └── public/
├── docs/                # Documentation
├── test/                # Integration, e2e, chaos tests
├── scripts/             # Build and utility scripts
├── configs/             # Example configurations
├── Makefile
├── go.mod
└── go.sum
```

## Consequences

### Positive
- Single repository simplifies CI, branching, and release management
- Atomic commits can change both backend and frontend
- Easier dependency management between components
- New contributors clone one repo and have everything

### Negative
- Larger repository size over time
- CI must be smart about what to build/test on changes
- Go module path must not conflict with web dependencies

### Alternatives considered
- **Multi-repo**: More complex CI, harder to keep in sync, but cleaner separation
- **Go workspace**: Adds complexity without clear benefit at current scale

## References

- Go project layout: https://go.dev/doc/modules/layout
