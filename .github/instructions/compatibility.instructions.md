---
description: v1 compatibility constraints
applyTo: cmd/**/*.go,internal/**/*.go,go.mod
---

# Compatibility constraints

v1 commits to flag names/meanings, defaults, stdout vs. stderr usage, documented exit codes (0, 1, 2, 126, 127, child status, 128+signal), the platform signal behavior, and the module path. Treat changes to any of these as breaking; record behavior corrections in `CHANGELOG.md`.
