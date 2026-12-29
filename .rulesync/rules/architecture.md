---
root: false
targets:
  - "*"
globs:
  - "cmd/**/*.go"
  - "internal/**/*.go"
  - "go.mod"
description: Architecture and v1 compatibility constraints
---

# Architecture

`gomod-cooldown [flags] -- command [args...]` starts a loopback-only GOPROXY, runs the child with `GOPROXY` set to only that local URL (no `,direct` fallback, by design: a discovery 404 must not bypass the cooldown), then shuts the proxy down. Filtering behavior is specified in the README's "What is filtered" and "Availability time" sections.

## Compatibility constraints

v1 commits to flag names/meanings, defaults, stdout vs. stderr usage, documented exit codes (0, 1, 2, 126, 127, child status, 128+signal), the platform signal behavior, and the module path. Treat changes to any of these as breaking; record behavior corrections in `CHANGELOG.md`.
