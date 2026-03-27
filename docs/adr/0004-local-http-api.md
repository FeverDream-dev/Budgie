# ADR-0004: Local HTTP API on Port 1234

## Status

Accepted

## Context

Budgie needs a local API for the web UI and CLI to communicate with the agent. We need to decide the protocol, port, and security model.

## Decision

Expose a REST API on port 1234, bound to localhost (127.0.0.1) by default. Use Server-Sent Events (SSE) for real-time updates. The web UI is served as static assets from the same port.

## Rationale

1. **Port 1234**: Easy to remember, unlikely to conflict with common services, above ephemeral range
2. **REST**: Simple, well-understood, easy to debug with curl
3. **SSE**: Simpler than WebSocket for our use case (server pushes events, client doesn't send much)
4. **Localhost binding**: Secure by default — not accessible from other machines
5. **Single port**: UI and API on the same port simplifies firewall configuration

## API structure

```
GET    /api/v1/status              Cluster and node status
GET    /api/v1/nodes               List cluster nodes
GET    /api/v1/nodes/:id           Node details
POST   /api/v1/nodes/:id/approve   Approve join request
POST   /api/v1/nodes/:id/reject    Reject join request
POST   /api/v1/nodes/:id/drain     Drain a node
POST   /api/v1/nodes/:id/uncordon  Uncordon a node
GET    /api/v1/workloads          List workloads
GET    /api/v1/workloads/:app      Workload details
POST   /api/v1/workloads          Deploy a workload
DELETE /api/v1/workloads/:app      Undeploy a workload
GET    /api/v1/workloads/:app/logs Stream logs (SSE)
GET    /api/v1/events              Event stream (SSE)
GET    /api/v1/events/:id          Event details
GET    /api/v1/config              Node configuration
PUT    /api/v1/config              Update node configuration
POST   /api/v1/backup              Create backup
POST   /api/v1/restore             Restore from backup
GET    /api/v1/metrics             Prometheus metrics
```

## Security

- Default: `127.0.0.1:1234` (local only)
- Remote access: configurable via `api.bind_address` + `api.auth_token`
- Rate limiting: 100 requests/second per client
- CORS: only same-origin by default

## Consequences

### Positive
- Simple to use and debug
- Secure by default
- Single port for everything

### Negative
- REST is not ideal for streaming (but SSE handles our use case)
- Single port means UI and API share availability
- No built-in API documentation generation (will add OpenAPI spec later)

### Alternatives considered
- **gRPC for API**: Better performance but worse developer experience for web UI
- **WebSocket**: Bidirectional, but overkill — we mostly push events
- **Separate ports for UI and API**: More complex configuration
- **GraphQL**: More flexible but more complex for our simple CRUD operations

## Future work

- OpenAPI spec generation
- API versioning strategy
- Remote auth with mTLS or JWT
