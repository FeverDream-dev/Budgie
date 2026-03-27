# Testing Strategy

## Philosophy

Every claim made by Budgie must be backed by a test. Every feature must have tests at the appropriate level. Every failure mode must be demonstrated and verified. No production claim without tests.

## Test categories

### 1. Unit tests

**Scope:** Individual functions, methods, and types.

**Location:** Co-located with source code (`*_test.go`).

**Coverage target:** 80% minimum for all packages.

**What to test:**
- Config parsing and validation
- budgie.yaml schema validation
- Scheduler scoring algorithm
- Resource calculation
- State transitions
- Event formatting
- ID generation
- Certificate handling

**Tooling:** Go standard `testing` package, `testify` for assertions.

### 2. Integration tests

**Scope:** Interactions between components within a single process.

**Location:** `test/integration/`.

**What to test:**
- Agent startup and shutdown
- API request handling
- Config file loading
- Database read/write
- Gossip membership (single node)
- Scheduler + state interaction
- Health checker + container monitor

**Tooling:** Go `testing` with test fixtures, testcontainers for Docker integration.

### 3. End-to-end tests

**Scope:** Complete multi-node scenarios.

**Location:** `test/e2e/`.

**What to test:**
- Single node: deploy, status, stop, logs
- Multi-node: join, discover, deploy, failover
- Drain and uncordon
- Backup and restore
- UI smoke tests (playwright or equivalent)

**Tooling:** Custom test harness that starts multiple Budgie instances in Docker containers or processes.

### 4. API contract tests

**Scope:** API request/response formats and behavior.

**Location:** `test/integration/api/`.

**What to test:**
- All REST endpoints return correct status codes
- Request/response schemas match documentation
- Error responses follow consistent format
- Pagination works correctly
- SSE event streaming format
- Authentication enforcement

**Tooling:** Go `testing` with HTTP client, JSON schema validation.

### 5. CLI tests

**Scope:** CLI command behavior.

**Location:** `test/integration/cli/`.

**What to test:**
- All commands produce correct output
- Help text is complete
- Error messages are human-readable
- Exit codes are correct
- Flags and arguments are validated

**Tooling:** Go `testing` with subprocess execution.

### 6. UI component tests

**Scope:** React components and interactions.

**Location:** `web/src/**/*.test.tsx`.

**What to test:**
- Component rendering
- User interactions
- Form validation
- Data display
- Error states

**Tooling:** Vitest, React Testing Library.

### 7. UI flow tests

**Scope:** Complete user workflows in the browser.

**Location:** `test/e2e/ui/`.

**What to test:**
- Dashboard loads and shows cluster state
- Deploy workflow completes
- Node detail page shows correct info
- Event log filters work
- Settings changes persist

**Tooling:** Playwright.

### 8. Failover tests

**Scope:** Automatic workload rescheduling on node failure.

**Location:** `test/e2e/failover/`.

**What to test:**
- Single node failure → workload rescheduled
- Multiple node failures → workloads distributed across survivors
- Node recovery → clean rejoin
- Drain → workloads moved gracefully
- Stateful workload → NOT auto-rescheduled
- Replicated workload → restored from snapshot

**Tooling:** Custom test harness with Docker-in-Docker or process-based Budgie instances.

### 9. Network partition tests

**Scope:** Behavior during network splits.

**Location:** `test/chaos/network/`.

**What to test:**
- Partition healing → state convergence
- Minority partition → standby mode
- 50/50 partition → both sides standby
- Partition during failover → correct behavior
- Repeated partitions → no state corruption

**Tooling:** Linux network namespaces, `tc` for traffic control, custom test harness.

### 10. Restart/rejoin tests

**Scope:** Agent restart and node rejoin behavior.

**Location:** `test/e2e/restart/`.

**What to test:**
- Agent restart → recovers state from disk
- Agent restart → reconnects to cluster
- Node leave and rejoin → clean state
- Node rejoin after failover → orphaned workloads not restarted
- Multiple rapid restarts → no state corruption

### 11. Backup/restore tests

**Scope:** Data backup and recovery.

**Location:** `test/e2e/backup/`.

**What to test:**
- Backup creates restorable snapshot
- Restore recovers cluster state
- Restore to a fresh cluster works
- Incremental backup behavior
- Corrupted backup detection

### 12. Fuzz/property tests

**Scope:** Finding edge cases through random inputs.

**Location:** `test/fuzz/`.

**What to test:**
- budgie.yaml parsing with random input
- Config parsing with random environment variables
- Scheduler scoring invariants (placement never exceeds capacity)
- State machine transitions (always valid transitions)
- Certificate handling with malformed inputs

**Tooling:** Go `fuzz` package, `rapid` for property-based testing.

### 13. Benchmarks

**Scope:** Performance measurement and regression detection.

**Location:** `test/benchmark/`.

**What to measure:**
- budgie.yaml parse time
- Scheduler placement time (1, 10, 100, 1000 workloads)
- Gossip propagation time
- API response time
- Database read/write throughput
- Snapshot creation/restore time
- Memory allocation per workload

**Tooling:** Go `testing.B`, `benchstat` for comparison.

### 14. Chaos tests

**Scope:** System behavior under adversarial conditions.

**Location:** `test/chaos/`.

**What to test:**
- Random node kills
- Random network delays (10ms, 100ms, 1000ms)
- Random packet loss (1%, 5%, 10%)
- Disk full simulation
- Memory pressure simulation
- Clock skew between nodes
- DNS resolution failures

**Tooling:** Custom chaos framework, `tc` for network, `stress-ng` for resource pressure.

## Parameter sweep matrix

Automated tests must cover the following parameter combinations:

| Parameter | Values |
|-----------|--------|
| Node count | 1, 2, 3, 5, 10 |
| CPU per node | 1, 2, 4 cores |
| Memory per node | 512MB, 1GB, 2GB, 4GB |
| Heartbeat interval | 1s, 5s, 10s |
| Failure detection threshold | 10s, 30s, 60s |
| Replica count | 1, 2, 3, 5 |
| Storage mode | ephemeral, host_local, replicated |
| Network latency | 0ms, 10ms, 100ms |
| Packet loss | 0%, 1%, 5% |
| Workload count | 1, 10, 50, 100 |
| Snapshot interval | 30s, 5m, 15m |

Results are summarized in `docs/perf/` with machine-readable output in `test/benchmark/results/`.

## CI pipeline

```
on push / PR:
  1. Lint (golangci-lint, eslint, prettier)
  2. Unit tests (all packages)
  3. Integration tests (API, CLI)
  4. Build (Go binary, Web UI)
  5. E2E tests (single-node, multi-node)
  6. Chaos tests (network partition, node failure)

on release:
  7. Benchmarks (compare with previous release)
  8. UI flow tests
  9. Security scan (gosec, npm audit)
  10. Cross-compilation (amd64, arm64)
```

## Test data and fixtures

- `test/fixtures/` contains sample budgie.yaml files for various scenarios
- `test/fixtures/bad-yaml/` contains intentionally invalid configs for validation testing
- `test/fixtures/images/` contains minimal Docker images for testing
- Seeded demo scenarios in `test/fixtures/demo/`

## Quality gates

No merge without:
- All unit tests passing
- All integration tests passing
- No lint warnings
- No decrease in benchmark performance > 5%
- Code review approval
- Documentation updated for user-facing changes
