# Open Source Governance

## Project status

Budgie is an open-source project under the Mozilla Public License 2.0. It is currently in active development with no formal governance body. As the project grows, governance will evolve.

## Code of conduct

See [CODE_OF_CONDUCT.md](../CODE_OF_CONDUCT.md). All contributors must adhere to the code of conduct.

## Contributing

See [CONTRIBUTING.md](../CONTRIBUTING.md) for the full contribution guide.

## Branching strategy

```
main
  └── phase-0-discovery
  └── phase-1-bootstrap
  └── phase-2-single-node
  └── ...
  └── fix/short-description
  └── feat/short-description
```

- `main` is always deployable and passes all CI
- Feature branches are prefixed with `feat/`
- Bug fix branches are prefixed with `fix/`
- Phase branches are prefixed with `phase-N-name`
- All changes require a PR to `main`

## Versioning

Budgie uses [Semantic Versioning](https://semver.org/):

- **MAJOR**: Breaking changes (API changes, config format changes, incompatible cluster protocol changes)
- **MINOR**: New features (backward compatible)
- **PATCH**: Bug fixes (backward compatible)

Pre-release versions use suffixes: `0.1.0-alpha.1`, `0.1.0-beta.1`, `0.1.0-rc.1`.

### Version skew policy

- Nodes with the same MAJOR.MINOR version can communicate
- Nodes with different MAJOR versions cannot communicate (breaking protocol)
- Nodes with different MINOR versions can communicate (newer node adapts)
- A warning is logged when nodes have different PATCH versions

## Release process

1. All tests pass on `main`
2. Changelog is updated
3. Version is bumped in `pkg/version/version.go`
4. Git tag is created: `v0.1.0`
5. GitHub Actions build release artifacts
6. Release is published on GitHub with release notes
7. Docker image is pushed to registry

## RFC process

For significant features or architectural changes, contributors should write an RFC:

1. Create an issue with the `rfc` label
2. Write the RFC using the [RFC template](../.github/ISSUE_TEMPLATE/rfc.yml)
3. Community discussion period (minimum 7 days)
4. Maintainer review and decision (accept, defer, or reject)
5. Accepted RFCs are tracked in the roadmap

### What requires an RFC

- New storage backends
- New discovery mechanisms
- API changes
- Config format changes
- New dependencies
- Performance-critical changes
- Security-related changes

### What does NOT require an RFC

- Bug fixes
- Documentation improvements
- Test additions
- Minor UI improvements
- Code refactoring (no behavior change)

## Labels

| Label | Purpose |
|-------|---------|
| `bug` | Confirmed bug |
| `enhancement` | New feature request |
| `rfc` | Request for comments |
| `good first issue` | Beginner-friendly |
| `help wanted` | Community contribution welcome |
| `documentation` | Documentation changes |
| `testing` | Test-related |
| `security` | Security-related |
| `performance` | Performance-related |
| `phase-0` through `phase-8` | Milestone tracking |
| `breaking` | Breaking change |
| `wontfix` | Will not be implemented |
| `duplicate` | Duplicate of another issue |

## Milestones

| Milestone | Scope |
|-----------|-------|
| v0.1.0-alpha | Phase 2 complete (single-node) |
| v0.2.0-alpha | Phase 3 complete (discovery + trust) |
| v0.3.0-alpha | Phase 4 complete (stateless failover) |
| v0.4.0-beta | Phase 5 complete (cluster coordination) |
| v0.5.0-beta | Phase 6 complete (storage and recovery) |
| v0.9.0-rc | Phase 7 complete (hardening) |
| v1.0.0 | Phase 8 complete (packaging and adoption) |

## Support policy

- **Latest release**: Full support, bug fixes, security patches
- **Previous minor release**: Security patches only
- **Older releases**: No support
- **Pre-releases**: No support (use at your own risk)

## Maintainer responsibilities

1. Review PRs within 7 days
2. Respond to issues within 7 days
3. Keep CI green
4. Maintain documentation
5. Enforce code quality standards
6. Manage releases
7. Shepherd the roadmap

## Security

See [SECURITY.md](../SECURITY.md) for the security policy and vulnerability reporting process.
