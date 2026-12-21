# Local Quality Setup

`scripts/setup.sh` is the single local development bootstrap entrypoint for
Chameleon. It prepares the pinned tools used by the maintained Go and Markdown
gates on macOS 13+ and Linux (amd64 or arm64). It is not an end-user CLI
installer and is never used by CI provisioning.

## Host prerequisites

The host needs only Bash and the documented minimal utilities:

- `curl` for HTTPS downloads during `--install`
- `tar` for official archive extraction
- `sha256sum` or `shasum` for SHA-256 verification
- standard `uname` and `readlink`, plus `sw_vers` on macOS for the macOS 13+
  floor

No Go, golangci-lint, rumdl, ShellCheck, just, jq, yq, Node, package manager,
Docker, or credentials are required by the script.

## Callable interface

```text
scripts/setup.sh [--check | --install]
  --check    Verify pinned tools offline without writes (default)
  --install  Prepare pinned tools under .tools/
  -h, --help Show this help
```

Exit codes are `0` when the selected mode succeeds or all tools are ready, `1`
for missing or incompatible tools, conflicts, or install failure, and `2` for
invalid invocation, unsupported host, or missing bootstrap prerequisites.

Default and `--check` are offline and read-only. They inspect owned `.tools/`
state, reuse matching external tools on `PATH`, and run Go and deadcode
version probes with private `.tools/go-state` HOME/XDG/cache settings. Go and
deadcode probes require an existing owned telemetry mode file containing `off`
or `off YYYY-MM-DD`; missing or unreadable mode fails check without creating
state or writing. They never fetch or create caches.

`--install` downloads fixed official HTTPS assets with per-host SHA-256 digests
into ignored `.tools/`, verifies each digest before extraction, validates the
extracted binary version before installing it, and leaves existing unmanaged
paths untouched. Deadcode has no standalone archive: with the prepared pinned Go
1.27.5, `--install` runs a versioned public-proxy `go install` of
`golang.org/x/tools/cmd/deadcode@v0.54.0` in private owned caches, verifies
package, module, version and build identity with `go version -m`, and records
source-built provenance separately from archive digests. It creates and
verifies the private telemetry-off mode with managed `go telemetry off` before
other Go probes. Matching external tools on `PATH` may be reused instead of
downloaded, except `just` and `deadcode`, which `--install` always prepares under
`.tools/bin` as documented local entrypoints. No fetched script is executed.

## Pinned tools and provenance

Pins live in `scripts/setup.sh` and match CI and Go module configuration:

| Tool | Version | Asset provenance |
| --- | --- | --- |
| Go | 1.27.5 | go.dev official release archives and download JSON digests |
| golangci-lint | 2.16.0 | Official GitHub release upload digest |
| rumdl | 0.4.2 | Official GitHub release upload digest with Linux musl archives |
| ShellCheck | 0.12.0 | Official GitHub release upload digest (no separate checksum file) |
| just | 1.59.0 | Official GitHub release upload digest |
| deadcode | 0.54.0 | `go install golang.org/x/tools/cmd/deadcode@v0.54.0` with prepared Go 1.27.5; verified by `go version -m`, no archive digest |

Only the macOS and Linux amd64 and arm64 combinations in the script asset table
are supported. Go 1.27 requires macOS 13+. Unsupported hosts and missing
prerequisites are rejected before any writes. The script never runs `sudo`,
replaces global or user packages, invokes Homebrew or apt, edits startup files,
reads credentials, or changes personal harness configuration.

## Local tool resolution

Prepared commands work without persistent shell mutation:

```bash
scripts/setup.sh --install
.tools/bin/just build
.tools/bin/just test
.tools/bin/just lint-go
.tools/bin/just lint-markdown
```

`just` resolves `.tools/bin` explicitly at the front of recipe-local `PATH`, so
`.tools/bin/just`, Go, golangci-lint, rumdl, ShellCheck, gofmt, and deadcode are
used after bootstrap while fallback `PATH` tools still work for prepared
callers. `just setup` exposes the same script for callers that already have
`just`.

`just lint-deadcode` (also run once by `just lint-go` and therefore `just lint`)
runs `ci/quality/deadcode.sh` over production `./...` for CGO0 darwin/linux
amd64/arm64 with no custom tags or tests. The command needs prepared tools,
owned telemetry-off state, and public modules in `.tools/go-test/gomodcache`
(prepared by `just test` or equivalent trusted module preparation). It never
installs or fetches and fails closed on missing or wrong tools/state/modules,
analyzer/load errors, or any first-party finding. Local and ordinary CI invoke
the same gate.

## Docker test prerequisite

`just test` requires a Docker CLI and running daemon; Docker is not installed by
`scripts/setup.sh`. The recipe prepares public modules in the ignored
`.tools/go-test/` cache and runs the complete uncached/race Go suite in pinned
disposable Docker using:

```text
docker.io/library/golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e
```

Read-only source/module mounts, container-owned HOME/XDG/build/test tmpfs,
no network, privileges or host mounts. Failure propagates and Docker
unavailability refuses without host fallback. OpenCode-specific tests,
compiled-CLI journeys and native validation stay Docker-only too; the exact
verified OpenCode 2.6.4 runtime image is separate from the Go compiler image
and never executes on the host.

## Owned state, reuse, updates, and removal

`--install` owns only `.tools/` and a private `.tools/.scratch.*` download
directory cleaned on exit:

```text
.tools/
  bin/                         # symlinks to managed tool binaries (go, gofmt, ..., deadcode)
  tools/<tool>-<version>/      # verified extracted distributions
  tools/<tool>-<version>/.chameleon-tool  # version, host, digest or source provenance
  go-state/                    # private HOME/XDG/caches and telemetry-off mode for Go probes
```

`go-state/` keeps telemetry mode under `home/Library/Application Support/go/
telemetry/mode` on macOS and `xdg-config/go/telemetry/mode` on Linux. `--check`
verifies the existing `off` mode read-only; a missing or unreadable mode fails
because Go would otherwise default to local counters. The script never reads or
changes owner telemetry configuration. Deadcode's `.chameleon-tool` records a
`source:golang.org/x/tools@v0.54.0:h1:...` provenance token rather than an
archive digest.

Repeated `--install` reuses complete verified local state with no writes.
Missing links for valid owned directories are repaired. Existing paths with a
wrong marker, wrong symlink target, non-directory shape, or mismatched binary
version are conflicts: setup stops before writes and never overwrites or
deletes unknown state.

To update pins, edit `scripts/setup.sh` and CI and module pins together, remove
`.tools/` explicitly, and run `scripts/setup.sh --install`. To remove owned
tools, delete `.tools/` directly. No other files are owned.

On download, checksum, source-build, extraction, version, state or I/O failure,
setup stops without rollback, keeps previously prepared tools, preserves
existing state, removes only its private scratch, and reports prepared, failed,
and remaining tools. Corrupt assets are verified before extraction and never
executed or installed.
