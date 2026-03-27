# ADR-0002: Go as Core Language

## Status

Accepted

## Context

Budgie's core daemon needs to handle networking, concurrency, system integration, and cross-compilation. We need a language that excels at all of these.

## Decision

Use Go (Golang) for the core daemon, scheduler, peer discovery, API, CLI, and background jobs.

## Rationale

1. **Single binary**: Go compiles to a static binary — critical for "one-command install"
2. **Concurrency**: Goroutines and channels are ideal for heartbeats, gossip, health checking, and event streaming
3. **Cross-compilation**: Easy to build for amd64, arm64, armv7 (Raspberry Pi)
4. **Docker SDK**: Official Docker SDK for Go is mature and well-maintained
5. **System integration**: Direct syscall access, Unix socket support, process management
6. **Performance**: Sufficient for the workload (not a performance bottleneck)
7. **Ecosystem**: Hashicorp Memberlist, bbolt, mTLS libraries all available in Go
8. **Familiarity**: Go is widely known in the infrastructure/DevOps community

## Consequences

### Positive
- Single binary deployment
- Fast build times
- Good standard library for networking
- Easy cross-compilation

### Negative
- No generics maturity (improving in recent Go versions)
- Error handling verbosity
- Smaller web framework ecosystem compared to Node.js

### Alternatives considered
- **Rust**: Better safety guarantees but slower development speed, smaller ecosystem for this domain
- **Python**: Easier prototyping but deployment complexity (runtime, dependencies)
- **Node.js**: Good for async but poor for system-level operations and single-binary deployment
- **C/C++**: Maximum performance but unacceptable development speed and safety trade-offs

## References

- Go 1.22+ generics: https://go.dev/doc/tutorial/generics
