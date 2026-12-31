---
root: false
targets:
  - "*"
globs:
  - "**/*.go"
  - "internal/cli/testdata/**/*"
  - "THIRD_PARTY_NOTICES.md"
description: How tests work and how to write them
---

# Tests

Tests must be deterministic and never touch the network: use `httptest.Server`, injected `http.Client`/clocks, and local fake GOPROXY data. End-to-end tests in `internal/cli` build the CLI and run the real `go` command against a fake proxy, including fixed `go.mod` snapshots under `internal/cli/testdata/large-modules` (provenance recorded there and in `THIRD_PARTY_NOTICES.md` — update it when copying upstream files). Process-group/PTY tests are `darwin || linux` only and skip without the `script` utility.
