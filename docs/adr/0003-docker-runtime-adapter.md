# ADR-0003: Docker Runtime Adapter First

## Status

Accepted

## Context

Budgie needs to manage containers. Multiple container runtimes exist (Docker, containerd, Podman). We need to decide which to support first and how to design for future extensibility.

## Decision

Implement a Docker Engine API adapter first. Design a runtime abstraction layer so containerd and Podman can be added later.

## Rationale

1. **Ubiquity**: Docker is the most widely installed container runtime
2. **API maturity**: Docker Engine API is stable and well-documented
3. **SDK quality**: Official Go Docker SDK is mature
4. **User familiarity**: Most target users already use Docker
5. **Feature coverage**: Docker supports all features needed for v1 (port mapping, volumes, health checks, resource limits)

## Runtime abstraction

```go
type Runtime interface {
    ListContainers(ctx context.Context) ([]Container, error)
    StartContainer(ctx context.Context, spec ContainerSpec) (ContainerID, error)
    StopContainer(ctx context.Context, id ContainerID) error
    RemoveContainer(ctx context.Context, id ContainerID) error
    ContainerLogs(ctx context.Context, id ContainerID, opts LogOpts) (io.ReadCloser, error)
    InspectContainer(ctx context.Context, id ContainerID) (ContainerInfo, error)
    PullImage(ctx context.Context, ref string) error
    Events(ctx context.Context) (<-chan ContainerEvent, error)
}
```

## Consequences

### Positive
- Fast time to MVP
- Largest potential user base
- Well-understood API surface

### Negative
- Docker dependency (daemon must be running)
- Docker-specific behaviors may leak into abstraction
- Future containerd/Podman support requires maintaining the abstraction

### Alternatives considered
- **containerd directly**: Lower-level, more control, but more complex API and less user familiarity
- **Podman**: Daemonless, good for rootless, but Go SDK is less mature
- **Kubernetes CRI**: Overkill for our use case
- **Abstract from the start**: Would delay MVP significantly

## Future work

- containerd adapter (v1.1+)
- Podman adapter (v1.1+)
- Rootless Docker support (v1.1+)
- nerdctl support (v2+)
