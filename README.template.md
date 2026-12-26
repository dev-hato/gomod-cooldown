# gomod-cooldown

[日本語版](README.ja.md)

`gomod-cooldown` hides recent Go module versions from dependency updates.
It starts a temporary loopback-only GOPROXY, filters version discovery while
your command runs and shuts down when the command exits.

> Exact versions and versions pinned in `go.mod` remain downloadable.
> The cooldown is a workflow aid. Keep using Dependabot for security updates.

[Filtering rules](#what-is-filtered) · [Timestamps](#availability-time) · [Troubleshooting](#troubleshooting) · [Contributing](CONTRIBUTING.md)

## Installation

Use Go ${GO_VERSION} or later. From a checkout of this repository, run:

```sh
go install ./cmd/gomod-cooldown
gomod-cooldown --help
```

Ensure the Go installation directory (`go env GOBIN`, or the `bin` directory
under your first GOPATH entry) is on your `PATH`. To build a local binary
without installing it, run `go build ./cmd/gomod-cooldown`.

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

Run it from the root of the module to update. `-t` includes dependencies of
tests. Omit it and use `go get -u ./...` if test dependencies should not be
updated. Review the `go.mod` and `go.sum` diff and run the module's tests after
the update. The separate `go mod tidy` runs outside the temporary proxy.

Avoid `go get -u all` for this workflow. `all` can retain dependency-internal
packages from the existing package graph while their providing modules are
being upgraded. A newer module may have removed one of those internal
packages. If so, the upgrade can fail with "does not contain package" even
though the main module does not import that package directly. Scoping the
update to `./...` starts from packages in the main module instead.

## Command reference

The syntax is `gomod-cooldown [flags] -- command [args...]`. The command is
started directly with its original argv, never through a shell. The child gets
only the temporary local URL as `GOPROXY`; the caller's environment and `go env`
configuration are unchanged.

### Options and defaults

- `--cooldown=14d` accepts Go durations plus `d` as exactly 24 hours. For
  example: `168h`, `1.5d`, `7d`, or `14d12h`. `1.5d` is 36 hours. It must be
  positive.
- `--upstream=https://proxy.golang.org` selects the single fixed upstream.
- `--time-source=commit` is the default. It uses only `.info.Time` and has the
  same per-module discovery shape as normal Go commands. `combined` is an
  explicit, high-cost mode that also uses index timestamps.
- `--upstream-timeout=30s` bounds upstream HTTP requests.
- `--verbose` emits upstream-request and decision diagnostics.

`--help` and `-h` print command help to stdout and exit successfully without
requiring `--`. `--version` prints `gomod-cooldown <version>` to stdout. A
build without embedded module-version metadata reports `devel`.

### Exit codes and signals

- `0`: the child command succeeded, or help/version was requested.
- `1`: wrapper setup or internal execution failed.
- `2`: CLI usage was invalid.
- `126`: the child command was found but could not be started.
- `127`: the child command was not found.
- Otherwise, a normally exiting child's status is returned unchanged. On
  Linux and macOS, the child and its descendants run in a dedicated process
  group. SIGINT and SIGTERM delivered to the wrapper are forwarded once to
  that group. With an interactive controlling terminal, the child group
  temporarily owns the foreground while it runs. As a result, terminal input
  and terminal-generated SIGINT and SIGTERM retain their normal behavior.
  Signal termination is reported as `128 + signal` (`130` for SIGINT and `143`
  for SIGTERM).

Help and version output use stdout. Wrapper diagnostics use stderr, and the
child process inherits the caller's stdin, stdout, and stderr.

## What is filtered

The proxy filters only `/<module>/@v/list` and `/<module>/@latest`. Other
endpoints, including version-specific `.info`, `.mod` and `.zip`, pass through
to the configured upstream. For example, `go get example.com/mod@v1.2.3`
can download that exact version during its cooldown.

If `@latest` is too recent, the proxy filters `@v/list` and returns the
highest eligible tagged release, or the highest tagged prerelease if no
release remains. It never invents pseudo-versions. If only older
pseudo-versions remain, `@latest` can return 404.

### Unavailable versions and caching

An upstream `@v/list` may name a version whose `.info` endpoint returns 404 or 410. When that happens, the wrapper treats only that unavailable version as
unusable and omits it from discovery. That negative result is cached for the
rest of the CLI invocation. Other `.info` failures, including 403, 429, 5xx,
transport errors, and malformed or inconsistent metadata, continue to fail
discovery with 502.

The wrapper caches validated `.info` data for one invocation. It fetches
`@v/list` and `@latest` anew for each request. It never appends another proxy
or `,direct` to the child's `GOPROXY`, as that could bypass a discovery 404.

### Compatibility across major versions

Removing the highest usable compatible version must not silently promote
a higher `+incompatible` tag.
If the removed compatible
version has a real, module-aware `.mod` file, higher `+incompatible`
candidates are omitted too. A synthetic legacy `.mod` containing only
`module <path>` is not treated as evidence of module awareness, so those
candidates remain visible. An exact or already-pinned `+incompatible` version
remains downloadable through the version-specific pass-through endpoints.

GOPROXY discovery requests do not tell the proxy the original version query or
the currently selected version. Consequently, this safeguard can also make a
version-prefix query such as `@v2` invisible to implicit discovery. Request an
exact version when that distinction matters.

## Availability time

`.info.Time` is a commit time, not a publish time. A new tag can point at an
old commit. This is the default availability source because it only requires
per-module proxy requests and remains practical for interactive use.

The official `index.golang.org` feed supplies the time a module version was
first cached by `proxy.golang.org`. That first-cached time is an availability
time, not an exact tag publish time.

`--time-source=combined` is deliberately opt-in. The index has no per-module
lookup API. So startup reads the complete chronological global feed from the
cutoff through the present using `since` and `limit=2000`, paging until the
final short page. It can take a long time for a large cooldown window. A
malformed record, HTTP failure, timeout, or cursor that does not advance fails
setup before the child starts. The proxy never falls back to commit time. This mode requires
the exact official `https://proxy.golang.org` upstream.

For each discovery candidate:

```text
availableAt = max(commitTime, firstCachedTime)
cutoff = now - cooldown
allow when availableAt <= cutoff
```

Versions absent from the fully read recent snapshot are treated as first-cached
before the cutoff. The index/proxy relationship can race, so this is not a
strict security boundary.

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

The v1 compatibility contract covers flag names and meanings, defaults, and
stdout/stderr behavior. It also covers the documented exit codes and the
platform-specific signal behavior documented above. The contract includes the
`github.com/dev-hato/gomod-cooldown` install/module path. A corrective patch
that brings filtering behavior back into line with the documented policy may
change an individual version decision. Such changes are documented in
[CHANGELOG.md](CHANGELOG.md).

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
