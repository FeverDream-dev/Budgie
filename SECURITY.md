# Security Policy

## Supported versions

| Version | Supported |
|---------|-----------|
| Latest release | Yes |
| Previous minor release | Security patches only |
| Older releases | No |

## Reporting a vulnerability

If you discover a security vulnerability in Budgie, please report it responsibly.

1. **Do not** open a public issue.
2. Email security vulnerabilities to: TODO-add-security-email
3. Include: description of the vulnerability, steps to reproduce, affected versions, and any potential mitigations.

We will acknowledge receipt within 48 hours and provide a timeline for the fix. We will coordinate disclosure with you.

## Security best practices

- Keep Budgie updated to the latest version
- Bind the API to localhost unless remote access is explicitly needed
- Use join tokens for cluster enrollment
- Protect the CA private key on the bootstrap node
- Review node consent before approving join requests
- Do not expose Budgie ports to the public internet
- Use firewall rules to restrict inter-node traffic to cluster members

## Known limitations

- The local API has no authentication by default (localhost-only access)
- Certificate rotation is manual in v1
- There is no RBAC in v1 (any local user can control Budgie)
- Secret files on disk have the same security as the host filesystem

See the [threat model](docs/threat-model.md) for the full security analysis.
