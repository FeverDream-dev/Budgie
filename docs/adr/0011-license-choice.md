# ADR-0011: License Choice — MPL-2.0

## Status

Accepted

## Context

Budgie is an open-source project. We need a license that encourages contribution while protecting the project from being closed-source forked without contribution.

## Decision

Use the Mozilla Public License 2.0 (MPL-2.0).

## Rationale

1. **File-level copyleft**: Changes to MPL-licensed files must be shared, but the license doesn't infect other files in a larger project
2. **Patent grant**: Includes a patent grant from contributors, protecting the project and its users
3. **Compatibility**: MPL-2.0 is compatible with Apache 2.0 and GPL (one-way)
4. **Commercial friendliness**: Companies can use Budgie in proprietary products as long as changes to Budgie files are contributed back
5. **Well-understood**: Used by Firefox, Hashicorp (formerly), and many other projects

## Consequences

### Positive
- Encourages contributions (changes must be shared)
- Protects against patent trolls
- Allows commercial use with contribution requirement
- Well-tested license

### Negative
- File-level copyleft can be confusing (what counts as a "file"?)
- Some companies prefer Apache 2.0 or MIT for simplicity
- Not as permissive as MIT/BSD for embedding

### Alternatives considered
- **Apache 2.0**: More permissive, patent grant, but no copyleft
- **GPL v3**: Strong copyleft, but may discourage commercial adoption
- **MIT/BSD**: Very permissive, but no patent grant, no copyleft
- **BSL (Business Source License)**: Not truly open source, would undermine community trust
- **Dual license (AGPL + commercial)**: Too complex for a new project

## References

- MPL-2.0 text: https://www.mozilla.org/en-US/MPL/2.0/
- SPDX identifier: MPL-2.0
