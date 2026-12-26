# gomod-cooldown

[日本語版](README.ja.md)

`gomod-cooldown` hides recent Go module versions from dependency updates.
It starts a temporary loopback-only GOPROXY, filters version discovery while
your command runs and shuts down when the command exits.

> Exact versions and versions pinned in `go.mod` remain downloadable.
> The cooldown is a workflow aid. Keep using Dependabot for security updates.

[Filtering rules](#what-is-filtered) · [Timestamps](#availability-time) · [Troubleshooting](#troubleshooting) · [Contributing](CONTRIBUTING.md)

## Installation

Use Go ${GO_VERSION} or later. Add the directory shown by `go env GOBIN` to
`PATH`. If it is empty, use `bin` under the first GOPATH entry.
Run these commands from the repository root.

```sh
go install ./cmd/gomod-cooldown
gomod-cooldown --help
```

To build without installing, run `go build ./cmd/gomod-cooldown`.

The [v0.7.0 tag](https://github.com/dev-hato/gomod-cooldown/blob/v0.7.0/go.mod)
declares the previous module path. Until a stable tag declares the
[current path](go.mod), installing the new path with `@latest` can fail.
Use a specific checkout for reproducible builds.

## Usage

```sh
cd /path/to/your/module
gomod-cooldown --cooldown=14d -- go get -u -t ./...
go mod tidy
```

Run the update from the module root. Omit `-t` to skip test dependencies.
The separate `go mod tidy` runs outside the temporary proxy. Review the
`go.mod` and `go.sum` changes and run the module's tests.

Use `./...` to start from packages in your module. With `go get -u all`,
Go may also try to update internal packages that a dependency has since
removed, causing a "does not contain package" error.

## Command reference

`gomod-cooldown [flags] -- command [args...]` starts the command with the
original arguments and no shell. It sets only the child's `GOPROXY` to the
temporary local URL, leaving the caller's environment and `go env` unchanged.

### Options and defaults

- `--cooldown=14d` accepts Go durations plus `d` as exactly 24 hours. For
  example: `168h`, `1.5d`, `7d`, or `14d12h`. `1.5d` is 36 hours. It must be
  positive.
- `--upstream=https://proxy.golang.org` selects the single fixed upstream.
- `--time-source=commit` uses commit times. The slower `combined` mode also
  reads [index timestamps](#availability-time).
- `--upstream-timeout=30s` bounds upstream HTTP requests.
- `--verbose` emits upstream-request and decision diagnostics.

`--help` and `-h` print help. `--version` prints `gomod-cooldown <version>`,
using `devel` if the build lacks module-version metadata. These options
write to stdout and need no `--`. Diagnostics go to stderr. The child
inherits the caller's stdin, stdout and stderr.

### Exit codes and signals

- `0`: the child command succeeded, or help/version was requested.
- `1`: wrapper setup or internal execution failed.
- `2`: CLI usage was invalid.
- `126`: the child command was found but could not be started.
- `127`: the child command was not found.
- A normally exiting child's status is returned unchanged.

On Linux and macOS, the wrapper forwards SIGINT and SIGTERM once to the
child's dedicated process group. On an interactive terminal the group runs
in the foreground, so input and terminal signals work as usual. Signal
termination returns `128 + signal` (`130` for SIGINT and `143` for SIGTERM).

## What is filtered

The proxy filters only `/<module>/@v/list` and `/<module>/@latest`. Other
endpoints, including version-specific `.info`, `.mod` and `.zip`, pass through
to the configured upstream. For example, `go get example.com/mod@v1.2.3`
can download that exact version during its cooldown.

If the upstream `@latest` is too recent or its tagged `.info` is unavailable
(404 or 410), the proxy filters `@v/list` and returns the
highest eligible tagged release, or the highest tagged prerelease if no
release remains. It never invents pseudo-versions. If only older
pseudo-versions remain, `@latest` can return 404.

### Unavailable versions and caching

If `.info` returns 404 or 410 for a listed version, the proxy skips only
that version. Other failures, including 403, 429, 5xx, transport errors and
malformed or inconsistent metadata, fail discovery with 502.

For one run, the proxy caches validated `.info` data and `.info` responses
of 404 or 410. It fetches `@v/list` and `@latest` anew for each request.
It never appends another proxy or `,direct` to the child's `GOPROXY`,
as that could bypass a discovery 404.

### Compatibility across major versions

If the highest usable compatible version is in cooldown and higher
`+incompatible` tags remain, the proxy checks the compatible version's `.mod`.
It hides those tags for a module-aware file and keeps them for a synthetic
legacy file containing only `module <path>`.

GOPROXY discovery requests do not tell the proxy the original version query or
the currently selected version. Consequently, this safeguard can also make a
version-prefix query such as `@v2` invisible to implicit discovery. Request an
exact version when that distinction matters.

## Availability time

The default `commit` mode uses `.info.Time` and needs only per-module proxy
requests. A new tag on an old commit can be eligible immediately.

`--time-source=combined` also considers when `proxy.golang.org` first cached
the version. This timestamp can differ from the tag's publication time.
This mode requires `https://proxy.golang.org` as the upstream.

```text
availableAt = max(commitTime, firstCachedTime)
cutoff = now - cooldown
allow when availableAt <= cutoff
```

`index.golang.org` has no per-module lookup. At startup the wrapper reads
the global feed from just before the cutoff through the present using `since`
and `limit=2000` until it reaches a short page. Longer windows take more
time. A malformed record, HTTP error, timeout or stalled cursor stops setup
before the child starts.

The wrapper treats versions absent from this snapshot as cached by the cutoff.
Delays between the index and proxy can let recent versions through.

## Troubleshooting

- Traditional interactive shell job control with `Ctrl-Z` and `fg` is not
  currently supported while the Linux or macOS wrapper has handed the terminal
  foreground to the child. Avoid suspending a wrapped command; SIGINT and
  SIGTERM remain supported. Other Unix targets are best-effort. Non-terminal
  children use a dedicated process group, while character-device stdin keeps
  the wrapper and child in a shared group to preserve interactive input. The
  one-delivery process-group guarantee above is limited to Linux and macOS.
- Cooldown decisions are made independently for each module path. The tool
  does not solve compatibility across a family of related modules that must be
  released together. If an ecosystem requires coordinated versions, follow
  its upgrade guide or request a known-compatible set of exact versions.
- The tool cannot resolve an ambiguous import caused by the same package being
  present in both a parent module and a newly split nested module. Remove the
  obsolete module requirement or select the intended module versions before
  retrying.
- `GOPRIVATE` and `GONOPROXY` may cause the Go command to bypass this proxy.
  That is normal Go behavior; this tool does not control private-module access.
- The module cache may satisfy a command without a network request. Use a fresh
  cache when testing proxy behavior.
- For a 502, check stderr for errors fetching or validating discovery
  metadata. In combined mode an incomplete index snapshot instead prevents
  startup.
- Exclusion logs show the module, version and timing decision or the
  compatible version that caused a higher `+incompatible` tag to be hidden.

## Compatibility

The v1 contract covers flag names, meanings and defaults, stdout and stderr,
exit codes, platform-specific signal handling and the module path
`github.com/dev-hato/gomod-cooldown`. Fixes that restore documented filtering
can change individual version decisions. See [CHANGELOG.md](CHANGELOG.md).

## Project information

For development, tests and release procedures see [CONTRIBUTING.md](CONTRIBUTING.md).
Report vulnerabilities privately via [SECURITY.md](SECURITY.md).

### License and notices

This project is licensed under the [MIT License](LICENSE). Bundled dependencies
and test fixtures remain under their respective licenses. See
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for details.

### Inspiration

This project was inspired by [imjasonh/go-cooldown](https://github.com/imjasonh/go-cooldown).
It is not affiliated with, endorsed by, or sponsored by the Go project or Google.
