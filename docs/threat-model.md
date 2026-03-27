# Threat Model

## Scope

This document describes the threat model for Budgie v1. It covers threats to confidentiality, integrity, and availability of the Budgie system and the workloads it manages.

## Trust boundaries

```
┌──────────────────────────────────────────────┐
│              Local Machine                    │
│  ┌─────────────┐    ┌──────────────────┐    │
│  │ Budgie Agent│◄──►│ Docker Engine    │    │
│  │ (root)      │    │ (root socket)    │    │
│  └──────┬──────┘    └──────────────────┘    │
│         │                                    │
│  ┌──────┴──────┐    ┌──────────────────┐    │
│  │ Local UI    │    │ Local CLI        │    │
│  │ :1234       │    │ (unix socket)    │    │
│  └─────────────┘    └──────────────────┘    │
│              │ mTLS                          │
└──────────────┼───────────────────────────────┘
               │
┌──────────────┼───────────────────────────────┐
│              │         LAN                    │
│  ┌───────────┴──────────┐                   │
│  │ Other Budgie Nodes   │                   │
│  │ (trusted peers)      │                   │
│  └──────────────────────┘                   │
│                                              │
│  ┌──────────────────────┐                   │
│  │ Untrusted LAN hosts  │                   │
│  └──────────────────────┘                   │
└──────────────────────────────────────────────┘
```

## Threat categories

### T1: Unauthorized node joining

**Threat:** A malicious host on the LAN joins the cluster, gains access to cluster state, and can deploy workloads or modify scheduling decisions.

**Mitigations:**
- Node identity based on Ed25519 key pairs — cannot be forged
- Explicit join approval flow — no silent enrollment
- mTLS for all inter-node communication
- Join tokens for pre-authorized enrollment (time-limited, single-use)
- Certificate pinning — nodes only trust certificates signed by the cluster CA

**Residual risk:** If the cluster CA private key is compromised, an attacker can issue arbitrary certificates. Mitigation: secure storage of the CA key, key rotation plan for v2.

### T2: Inter-node communication interception

**Threat:** An attacker on the LAN intercepts or modifies communication between Budgie nodes.

**Mitigations:**
- All inter-node traffic uses mTLS with mutual authentication
- gRPC with TLS for service-to-service communication
- UDP discovery messages contain only non-sensitive metadata (node ID, version, capabilities)
- No cluster secrets are transmitted over discovery protocol

**Residual risk:** If a node's private key is compromised, the attacker can impersonate that node. Mitigation: node key is stored with restricted permissions, key rotation plan.

### T3: Local UI/API unauthorized access

**Threat:** A local user or process accesses the Budgie API or UI without authorization.

**Mitigations:**
- API and UI bind to localhost (127.0.0.1) by default
- Optional authentication token for remote access (configurable)
- Rate limiting on API endpoints
- No sensitive data in URLs or query parameters

**Residual risk:** Any local user with access to port 1234 can control Budgie. This is acceptable for single-user scenarios. For multi-user, v2 will add RBAC.

### T4: Malicious budgie.yaml

**Threat:** A user deploys a budgie.yaml that exploits the Budgie agent or Docker Engine.

**Mitigations:**
- YAML schema validation before deployment
- Image reference validation (no arbitrary commands)
- Resource limits enforced (CPU, memory) to prevent denial of service
- Volume mount restrictions (no host root mount by default)
- Privileged mode disabled by default

**Residual risk:** If Docker Engine is misconfigured (e.g., allowing privileged access), Budgie cannot prevent all container escapes. Budgie documents Docker security requirements.

### T5: Denial of service via workload flooding

**Threat:** A user deploys too many workloads, exhausting node resources.

**Mitigations:**
- Per-node workload limit (configurable, default: 50)
- Resource validation before placement
- Scheduler rejects workloads that exceed node capacity
- Node policy can disable resource sharing

**Residual risk:** A cluster administrator can still overwhelm nodes. This is by design — the admin has full control.

### T6: Data exfiltration via discovery protocol

**Threat:** An attacker passively observes LAN discovery traffic to learn about the cluster.

**Mitigations:**
- Discovery messages contain only: node ID (public key fingerprint), version, capabilities
- No IP addresses, hostnames, workload names, or resource details in discovery packets
- Discovery can be disabled if required

**Residual risk:** An attacker can determine that Budgie nodes exist on the LAN. This is acceptable — the discovery protocol is designed for visibility, not secrecy.

### T7: Cluster state tampering

**Threat:** An attacker modifies the cluster's desired state to deploy malicious workloads or disrupt existing ones.

**Mitigations:**
- State changes require mTLS authentication
- All state changes are logged in the audit trail
- State mutations go through the API, which validates inputs
- Optimistic locking prevents conflicting writes

**Residual risk:** A compromised node with valid credentials can modify cluster state. Mitigation: revoke node certificates, remove node from cluster.

### T8: Supply chain attacks

**Threat:** Budgie binary or dependencies are compromised.

**Mitigations:**
- Reproducible builds (goal for v1)
- Signed release artifacts
- Go module checksum verification
- Minimal dependency tree
- vendored dependencies for release builds

**Residual risk:** Full supply chain security requires ecosystem-level solutions. Budgie documents its dependency tree and build process.

### T9: Secrets leakage

**Threat:** Application secrets stored in budgie.yaml or environment variables are exposed.

**Mitigations:**
- Secrets can reference external secret providers (file-based in v1, HashiCorp Vault in v2)
- Secrets are never logged
- Secrets are never included in API responses unless explicitly requested
- UI masks secret values by default

**Residual risk:** File-based secrets on disk have the same security as the host filesystem. Budgie documents secret handling best practices.

### T10: Privilege escalation via Budgie agent

**Threat:** Budgie agent runs as root and is exploited to gain root access.

**Mitigations:**
- Agent runs as root only when necessary (Docker socket access)
- Option to run agent as non-root with limited functionality
- Minimal attack surface — agent only listens on configured ports
- Regular dependency updates and security auditing

**Residual risk:** Running as root is inherent to managing Docker. Budgie documents the security implications and recommends running in containers or VMs for isolation.

## Threat matrix summary

| ID | Threat | Severity | Likelihood | Mitigation Status |
|----|--------|----------|------------|-------------------|
| T1 | Unauthorized join | High | Medium | Addressed in v1 |
| T2 | Communication interception | High | Medium | Addressed in v1 |
| T3 | Local API access | Medium | High | Partially addressed (localhost-only) |
| T4 | Malicious config | High | Medium | Addressed in v1 |
| T5 | Workload flooding | Medium | Low | Addressed in v1 |
| T6 | Discovery leakage | Low | High | Accepted risk |
| T7 | State tampering | High | Low | Addressed in v1 |
| T8 | Supply chain | High | Low | Partially addressed |
| T9 | Secrets leakage | Medium | Medium | Partially addressed |
| T10 | Privilege escalation | High | Low | Documented, deferred to v2 |

## Security milestones

- **v1.0**: mTLS, localhost-only UI, config validation, audit log
- **v1.1**: Optional remote auth, secret references, certificate rotation
- **v2.0**: RBAC, non-root mode, Vault integration, full supply chain signing
