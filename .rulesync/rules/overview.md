---
root: true
targets:
  - "*"
globs:
  - "**/*"
description: Guide for AI agents working in this repository
---

# Working on gomod-cooldown

- Start with the relevant section of `README.md` for discovery rules,
  timestamps and the v1 compatibility contract. Flag semantics, defaults,
  streams, exit codes, signal behavior and the module path are commitments.
  Record corrective behavior changes in `CHANGELOG.md`.
- Follow `CONTRIBUTING.md` for checks, offline test fixtures and regeneration.
  Edit the English and Japanese README templates together. This guide comes
  from `.rulesync/rules/overview.md`. Regenerate with `npx --no-install rulesync generate`.
- Omit session links and `Claude-Session:` trailers from PRs and commits.
  Co-author credits are fine.

## Invariants to test

- In `internal/cli`, preserve argv and the child's environment except for
  `GOPROXY`. Start the child without a shell. The local URL must stand alone.
  Adding another proxy or `,direct` would let discovery bypass a 404.
- Bind to loopback and validate the Host header in `internal/cli`.
  Validate request paths in `internal/proxy`.
  A child request must never escape the configured upstream origin or path.
  Treat all proxy and index data as untrusted. Reject inconsistent metadata
  with 502 and abort combined-mode setup on an incomplete index snapshot.
  Keep the documented unavailable-version exception for `.info` responses.
- Respect request cancellation and `--upstream-timeout`. Bound resource use
  on hostile inputs, including buffered data, goroutines and caches. Keep
  credentials and environment values out of diagnostics.
- Report vulnerabilities privately via `SECURITY.md`. Security regression
  tests should reproduce the failure before the fix and verify safe handling.

## CI

Use least privilege. Pass workflow inputs through `env:`, quote shell
expansions and avoid `eval`. Disable credential persistence and npm lifecycle
scripts in write jobs. Pin external Actions by full SHA and avoid newly
published dependencies.
