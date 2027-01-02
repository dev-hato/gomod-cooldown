# Contributing to gomod-cooldown

See the [release checklist](.github/RELEASE_CHECKLIST.md) for publishing
and resuming a release.

## Before opening an issue

Search existing issues first and include the `gomod-cooldown` version, Go
version, operating system, command, relevant environment settings, and a
minimal reproduction where possible. Report suspected vulnerabilities through
the private process in [SECURITY.md](SECURITY.md), not a public issue.

## Development setup

Go ${GO_VERSION} or later is required. Install
[pre-commit](https://pre-commit.com/) and enable the repository's Gitleaks
hook after cloning:

```sh
pre-commit install
```

Use the golangci-lint version in [.tool-versions](.tool-versions). Run the
core checks from the repository root:

```sh
go fix ./...
golangci-lint fmt
go mod tidy
go test ./...
go vet ./...
go test -race ./...
golangci-lint run
go tool govulncheck ./...
```

The [CI workflow](.github/workflows/ci.yml) tests the minimum Go version
and also the stable toolchain when newer. It runs tests, builds and smoke
checks on Linux, macOS and Windows.

Keep tests deterministic and offline. Use `httptest.Server`, injected clocks
and clients, and fake GOPROXY data. End-to-end tests run the real Go command
against a local proxy. Linux and macOS process-group tests that need a PTY
require `script`. See the [fixture guide](internal/cli/testdata/large-modules/README.md)
before copying upstream files.

## Regenerate documentation

Edit both README templates for a change in user behavior. Edit
`CONTRIBUTING.template.md` for this guide and `.rulesync/rules/`
for the agent instructions. The [format workflow](.github/workflows/format.yml)
generates their published copies. To reproduce the documentation steps,
use the Node.js version in [package.json](package.json) and install GNU
`envsubst`. Run from the repository root:

```sh
# Construct the placeholder at runtime so this guide can render itself.
export GO_VERSION="$(awk '/^go / {print $2; exit}' go.mod)"
for name in README README.ja CONTRIBUTING
do
  envsubst "$(printf '$%s' GO_VERSION)" < "$name.template.md" > "$name.md"
done
npm ci --ignore-scripts
npx --no-install rulesync generate
npx --no-install prettier --write '**/*.md'
git diff --check
```

Review the templates and their generated copies together. When the minimum Go
version changes, check the unreleased changelog entry too.

## Pull requests

- Keep each pull request focused and explain the user-visible behavior it
  changes.
- Add regression tests for bug fixes and tests for new behavior.
- Check the [v1 compatibility contract](README.md#compatibility) and record
  user-visible changes in [CHANGELOG.md](CHANGELOG.md).
- Run the checks above and review generated `go.mod` and `go.sum` changes before
  submitting.

For a branch in this repository, CI can propose Go fixes, formatting and
generated updates in a separate pull request. For pull requests from forks, CI skips the formatting
job and verifies `.github/workflows/actions.lock` without updating it.
If the lockfile is out of date, the check fails. Update it on your branch
and push the change.

## License

Unless explicitly stated otherwise before submission, any contribution
intentionally submitted for inclusion in this project is provided under the
project's [MIT License](LICENSE). You must have the right to submit the work and
must preserve applicable third-party copyright and license notices.
