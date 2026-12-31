---
root: true
targets:
  - "*"
globs:
  - "**/*"
description: Guide for AI agents working in this repository
---

# Working on gomod-cooldown

- See `README.md` for discovery rules, timestamps and the v1 compatibility contract.
- Follow `CONTRIBUTING.md` for checks, offline test fixtures and documentation generation.
- Edit `.rulesync/rules/` and run `npx --no-install rulesync generate` to update the agent guides. Do not edit generated files directly.
- Omit session links and `Claude-Session:` trailers from PRs and commits. Co-author credits are fine.
- Report vulnerabilities privately via `SECURITY.md`.
