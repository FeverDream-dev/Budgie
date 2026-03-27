# budgie.yaml Specification

## Overview

`budgie.yaml` is Budgie's application descriptor format. It is inspired by Docker Compose but oriented around high availability, failover, and multi-node deployment.

## Schema

```yaml
# Required
app: string                    # Application name (DNS-safe: lowercase, alphanumeric, hyphens)
image: string                  # Container image reference (e.g., "nginx:latest", "ghcr.io/user/app:v1.2")

# Optional: replicas and scheduling
replicas: integer              # Number of instances (default: 1, min: 1, max: 100)
restart_policy: string         # "never" | "on_failure" | "always" (default: "always")
failover_priority: string      # "low" | "normal" | "high" | "critical" (default: "normal")
placement_preference: string   # Preferred node ID or label (default: none)
anti_affinity: boolean         # Spread replicas across nodes (default: true)

# Optional: networking
ports:                         # Port mappings (default: none)
  - string                    # Format: "[bind_addr:]host_port:container_port[/protocol]"
                              # Examples: "8080:80", "127.0.0.1:8443:443", "3000:80/udp"

# Optional: environment
env:                           # Environment variables (default: none)
  - string                    # Format: "KEY=VALUE" or "KEY" (references host env)
env_from:                      # Reference secrets/configs (v1: file-based only)
  - name: string              # Variable name
    secret_ref: string        # Path to secret file (e.g., "/etc/budgie/secrets/db_password")

# Optional: storage
storage_mode: string           # "ephemeral" | "host_local" | "replicated" (default: "ephemeral")
volumes:                       # Volume mounts (default: none)
  - string                    # Format: "host_path:container_path[:mode]"
                              # Mode: "ro" (read-only) or "rw" (default)
                              # Example: "/var/data/app:/data:ro"

# Optional: storage replication (only when storage_mode is "replicated")
replication:
  factor: integer              # Number of replicas (default: 2, min: 2, max: 5)
  snapshot_interval: string    # Snapshot frequency (default: "5m")
  retention: string            # Snapshot retention period (default: "24h")

# Optional: resource limits
resources:
  limits:
    cpu: string               # CPU limit (e.g., "0.5", "2") (default: no limit)
    memory: string            # Memory limit (e.g., "256m", "1g") (default: no limit)
  requests:
    cpu: string               # CPU request for scheduling (default: "0.1")
    memory: string            # Memory request for scheduling (default: "64m")

# Optional: health checks
healthcheck:                   # Container health check (default: none)
  type: string                # "http" | "tcp" | "exec" (default: "http")
  path: string                # HTTP path (for type: "http", default: "/")
  port: integer               # Port to check (default: first exposed port)
  command: string             # Command to run (for type: "exec")
  interval: string            # Check interval (default: "10s")
  timeout: string             # Check timeout (default: "3s")
  retries: integer            # Consecutive failures to mark unhealthy (default: 3)
  start_period: string        # Grace period after start (default: "5s")

# Optional: node constraints
node_selector:                 # Node label requirements (default: none)
  key: string                 # Match: label value equals required value
    value: string

# Optional: backup policy
backup:
  enabled: boolean            # Enable automatic backups (default: false)
  schedule: string            # Cron expression (default: "0 3 * * *" — daily at 3 AM)
  retention: string           # Backup retention period (default: "7d")

# Optional: metadata
labels:                        # Application labels (default: none)
  key: string
    value: string
annotations:                   # Application annotations (default: none)
  key: string
    value: string
```

## Validation rules

### Required fields

| Field | Validation |
|-------|-----------|
| `app` | Required. 1-63 characters. Lowercase alphanumeric and hyphens. Must start with a letter. Must not start or end with a hyphen. |
| `image` | Required. Valid container image reference (optionally with tag and registry). |

### Field validation

| Field | Validation |
|-------|-----------|
| `replicas` | Integer >= 1 and <= 100 |
| `restart_policy` | One of: `never`, `on_failure`, `always` |
| `failover_priority` | One of: `low`, `normal`, `high`, `critical` |
| `storage_mode` | One of: `ephemeral`, `host_local`, `replicated` |
| `ports` | Each entry must be a valid port mapping. Host port: 1-65535. Container port: 1-65535. |
| `env` | Each entry must match `KEY=VALUE` or `KEY` format. Key must be a valid environment variable name. |
| `volumes` | Host path must be absolute. Container path must be absolute. Mode must be `ro` or `rw`. |
| `resources.limits.cpu` | Must be a valid CPU value (e.g., "0.5", "2", "200m"). |
| `resources.limits.memory` | Must be a valid memory value (e.g., "256m", "1g", "1024"). |
| `healthcheck.interval` | Must be a valid duration (e.g., "10s", "1m", "500ms"). Min: 1s. |
| `healthcheck.timeout` | Must be less than `interval`. |
| `replication.factor` | Required when `storage_mode` is `replicated`. Must be >= 2 and <= cluster size. |

### Cross-field validation

- `volumes` cannot be empty when `storage_mode` is `host_local` or `replicated`
- `replication` is required when `storage_mode` is `replicated`
- `replication.factor` cannot exceed the cluster size
- `replicas` with `anti_affinity: true` requires at least as many nodes as replicas
- `node_selector` keys must exist as labels on at least one cluster node
- `healthcheck.port` must be defined if no `ports` are specified

## Defaults

```yaml
app: <required>
image: <required>
replicas: 1
restart_policy: always
failover_priority: normal
anti_affinity: true
storage_mode: ephemeral
resources:
  requests:
    cpu: "0.1"
    memory: "64m"
healthcheck:
  type: http
  path: /
  interval: 10s
  timeout: 3s
  retries: 3
  start_period: 5s
replication:
  factor: 2
  snapshot_interval: 5m
  retention: 24h
backup:
  enabled: false
  schedule: "0 3 * * *"
  retention: 7d
```

## Examples

### Minimal web app

```yaml
app: my-website
image: nginx:alpine
ports:
  - 80:80
```

### Highly available API

```yaml
app: my-api
image: ghcr.io/myorg/api:latest
replicas: 3
restart_policy: always
failover_priority: high
anti_affinity: true
ports:
  - 8080:8080
env:
  - DATABASE_URL=postgres://db:5432/mydb
  - LOG_LEVEL=info
healthcheck:
  type: http
  path: /health
  port: 8080
  interval: 15s
  timeout: 5s
resources:
  limits:
    cpu: "1"
    memory: "512m"
  requests:
    cpu: "0.25"
    memory: "128m"
```

### Database with replicated storage

```yaml
app: my-postgres
image: postgres:16-alpine
replicas: 1
restart_policy: always
failover_priority: critical
anti_affinity: false
ports:
  - 5432:5432
storage_mode: replicated
volumes:
  - /var/lib/budgie/postgres:/var/lib/postgresql/data
replication:
  factor: 2
  snapshot_interval: 10m
  retention: 48h
env:
  - POSTGRES_PASSWORD_FILE=/run/secrets/db_password
env_from:
  - name: POSTGRES_PASSWORD_FILE
    secret_ref: /etc/budgie/secrets/db_password
healthcheck:
  type: tcp
  port: 5432
  interval: 10s
  timeout: 5s
resources:
  limits:
    cpu: "2"
    memory: "2g"
backup:
  enabled: true
  schedule: "0 2 * * *"
  retention: 30d
```

### Resource-constrained worker

```yaml
app: my-worker
image: ghcr.io/myorg/worker:latest
replicas: 5
restart_policy: on_failure
failover_priority: low
anti_affinity: true
resources:
  limits:
    cpu: "0.5"
    memory: "256m"
  requests:
    cpu: "0.1"
    memory: "64m"
node_selector:
  role: worker
```

## Error messages

All validation errors produce human-readable messages:

| Error | Message |
|-------|---------|
| Missing `app` | `budgie.yaml: "app" is required` |
| Missing `image` | `budgie.yaml: "image" is required` |
| Invalid app name | `budgie.yaml: "app" must be 1-63 lowercase alphanumeric characters or hyphens, starting with a letter` |
| Invalid port | `budgie.yaml: invalid port mapping "abc": expected format "[bind:]host:container[/proto]"` |
| Volume without storage mode | `budgie.yaml: "volumes" specified but "storage_mode" is "ephemeral"; set storage_mode to "host_local" or "replicated"` |
| Replication without storage mode | `budgie.yaml: "replication" specified but "storage_mode" is not "replicated"` |
| Not enough nodes | `budgie.yaml: replicas (3) with anti_affinity requires at least 3 nodes; cluster has 2` |
