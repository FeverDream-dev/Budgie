# Contributing to Budgie

Thank you for your interest in contributing to Budgie! This guide explains how to get started.

## Getting started

### Prerequisites

- Go 1.22+
- Node.js 20+
- Docker
- Make

### Setup

```bash
git clone https://github.com/FeverDream-dev/Budgie.git
cd Budgie
make setup
make dev
```

### Development

```bash
make dev       # Start development environment
make test      # Run all tests
make lint      # Run linters
make build     # Build all artifacts
make e2e       # Run end-to-end tests
make bench     # Run benchmarks
make demo      # Run seeded demo scenario
```

## Making changes

1. Create a branch: `git checkout -b feat/your-feature`
2. Make your changes with tests
3. Run `make lint` and `make test`
4. Open a pull request

### Code style

- Go: Follow [Effective Go](https://go.dev/doc/effective_go). Run `gofmt` and `golangci-lint`.
- TypeScript: Follow the ESLint configuration. Run `npm run lint` and `npm run format`.
- No comments unless necessary for clarity.
- Keep functions under 50 lines.
- Write tests for all new code.

### Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/):

```
feat: add workload drain command
fix: correct heartbeat timeout calculation
docs: update failover semantics
test: add e2e test for node rejoin
refactor: extract scheduler scoring into package
```

### Pull request checklist

- [ ] Tests pass (`make test`)
- [ ] Lint passes (`make lint`)
- [ ] Documentation updated (if user-facing change)
- [ ] ADR created (if architectural change)
- [ ] Changelog updated (if user-facing change)

## Reporting bugs

See the [bug report template](.github/ISSUE_TEMPLATE/bug_report.yml).

## Requesting features

See the [feature request template](.github/ISSUE_TEMPLATE/feature_request.yml).

## Proposing major changes (RFC)

For significant features or architectural changes, see the [RFC template](.github/ISSUE_TEMPLATE/rfc.yml) and the [governance document](docs/open-source-governance.md).

## Code of conduct

All contributors must follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Questions?

Open a [GitHub Discussion](https://github.com/FeverDream-dev/Budgie/discussions).
