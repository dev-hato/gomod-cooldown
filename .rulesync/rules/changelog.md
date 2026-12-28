---
root: false
targets:
  - "*"
globs:
  - "CHANGELOG.md"
  - "**/*.go"
  - "go.mod"
  - ".tool-versions"
  - ".github/workflows/**/*"
description: How to keep the changelog in sync with the code
---

# Changelog

Keep the `[Unreleased]` section of `CHANGELOG.md` consistent with the implementation.
When a change makes an existing entry there inaccurate, correct that entry in the same pull request instead of leaving it or adding a second, contradictory one.
For example, when raising the `go` directive in `go.mod`, update the minimum supported Go toolchain version listed there; no workflow does this automatically.
When reviewing, flag any `[Unreleased]` entry that no longer matches the code.
Do not rewrite sections for versions that are already released.
