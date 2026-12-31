# Working on gomod-cooldown

- See `README.md` for discovery rules, timestamps and the v1 compatibility contract.
- Follow `CONTRIBUTING.md` for checks, offline test fixtures and documentation generation.
- Edit `.rulesync/rules/` and run `npx --no-install rulesync generate` to update the agent guides. Do not edit generated files directly.
- Omit session links and `Claude-Session:` trailers from PRs and commits. Co-author credits are fine.
- Report vulnerabilities privately via `SECURITY.md`.

# Changelog

Keep the `[Unreleased]` section of `CHANGELOG.md` consistent with the implementation.
When a change makes an existing entry there inaccurate, correct that entry in the same pull request instead of leaving it or adding a second, contradictory one.
For example, when raising the `go` directive in `go.mod`, update the minimum supported Go toolchain version listed there; no workflow does this automatically.
When reviewing, flag any `[Unreleased]` entry that no longer matches the code.
Do not rewrite sections for versions that are already released.

# Compatibility constraints

v1 commits to flag names/meanings, defaults, stdout vs. stderr usage, documented exit codes (0, 1, 2, 126, 127, child status, 128+signal), the platform signal behavior, and the module path. Treat changes to any of these as breaking; record behavior corrections in `CHANGELOG.md`.

# Generated docs

`README.md`, `README.ja.md`, and `CONTRIBUTING.md` are generated from `*.template.md` via `envsubst '$GO_VERSION'` in `.github/workflows/format.yml`. Edit the templates (and keep the English and Japanese READMEs in sync); edit the generated files only to match.

# Security

gomod-cooldown sits between the Go command and an upstream GOPROXY and decides which module versions dependency updates can see.
CI jobs here also run with write-capable tokens.
When implementing or reviewing, check that the change withstands malicious input and operations.
Working correctly is not enough.

- Treat everything from the upstream proxy and `index.golang.org` as attacker-controlled.
  Module paths, version lists, `.info`/`.mod` bodies, timestamps, and headers can all be crafted by module authors or a hostile upstream.
- Discovery must fail closed.
  Malformed, inconsistent, or unverifiable metadata must yield an error (502, or a setup failure for the index), never an unfiltered list or a silent fallback that lets a version bypass the cooldown.
  Preserve the exception for unavailable `.info` responses documented in `README.md`.
  Never add a `,direct` or secondary-proxy fallback to the child's `GOPROXY`.
- Hostile responses must never cause panics, hangs, or unbounded memory, goroutine, or cache growth.
  Keep upstream requests bounded by `--upstream-timeout` and the request context.
- Keep the local proxy bound to loopback only. Validate the Host header in `internal/cli` and request paths in `internal/proxy`.
  Treat requests from the child as untrusted too, and never let a crafted request path reach a different upstream host or escape the configured upstream path.
- Start the child directly with its original argv, never through a shell.
  Change only `GOPROXY` in its environment.
- Do not leak credentials or secrets (for example, upstream URL userinfo or environment values) in logs or error messages.
- In GitHub Actions workflows and scripts, keep values from outside inside their string or code:
  - Do not embed `${{ }}` values directly in `run:`; pass them via `env:`.
  - In shell, always double-quote variables, and never use `eval` or build commands from strings.
  - In jobs with write permissions, keep least-privilege `permissions`.
    Also keep `npm install --ignore-scripts` there.
- Avoid dependency versions that were published only very recently.
- When fixing a security issue, always write tests that confirm the issue no longer reproduces.
  - Use the inputs an attacker would use, and confirm the fixed code rejects them safely.
    For example, a fake upstream returning malformed `.info`, oversized or inconsistent lists, or crafted module paths.
  - Confirm the tests fail against the code before the fix, so they actually detect the issue.

# Tests

Tests must be deterministic and never touch the network: use `httptest.Server`, injected `http.Client`/clocks, and local fake GOPROXY data. End-to-end tests in `internal/cli` build the CLI and run the real `go` command against a fake proxy, including fixed `go.mod` snapshots under `internal/cli/testdata/large-modules` (provenance recorded there and in `THIRD_PARTY_NOTICES.md` — update it when copying upstream files). Process-group/PTY tests are `darwin || linux` only and skip without the `script` utility.
