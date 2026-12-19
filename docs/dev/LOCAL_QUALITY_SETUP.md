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
state, reuse matching external tools on `PATH`, and run version probes with
`GOTOOLCHAIN=local` and telemetry and environment writes disabled. They never
fetch or create caches.

`--install` downloads only fixed official HTTPS assets with per-host SHA-256
digests into ignored `.tools/`, verifies each digest before extraction,
validates the extracted binary version before installing it, and leaves
existing unmanaged paths untouched. Matching external tools on `PATH` may be
reused instead of downloaded, except `just`, which `--install` always prepares
under `.tools/bin` as the documented local entrypoint. No fetched script is
executed.

## Pinned tools and provenance

Pins live in `scripts/setup.sh` and match CI and Go module configuration:

| Tool | Version | Asset provenance |
| --- | --- | --- |
| Go | 1.27.5 | go.dev official release archives and download JSON digests |
| golangci-lint | 2.16.0 | Official GitHub release upload digest |
| rumdl | 0.4.2 | Official GitHub release upload digest with Linux musl archives |
| ShellCheck | 0.12.0 | Official GitHub release upload digest (no separate checksum file) |
| just | 1.59.0 | Official GitHub release upload digest |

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
`.tools/bin/just`, Go, golangci-lint, rumdl, ShellCheck, and gofmt are used
after bootstrap while fallback `PATH` tools still work for prepared callers.
`just setup` exposes the same script for callers that already have `just`.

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
  bin/                         # symlinks to managed tool binaries (go, gofmt, ...)
  tools/<tool>-<version>/      # verified extracted distributions
  tools/<tool>-<version>/.chameleon-tool  # version, host, digest marker
```

Repeated `--install` reuses complete verified local state with no writes.
Missing links for valid owned directories are repaired. Existing paths with a
wrong marker, wrong symlink target, non-directory shape, or mismatched binary
version are conflicts: setup stops before writes and never overwrites or
deletes unknown state.

To update pins, edit `scripts/setup.sh` and CI and module pins together, remove
`.tools/` explicitly, and run `scripts/setup.sh --install`. To remove owned
tools, delete `.tools/` directly. No other files are owned.

On download, digest, extraction, version, or I/O failure, setup stops without
rollback, keeps previously prepared tools, preserves existing state, removes
only its private scratch, and reports prepared, failed, and remaining tools.
Corrupt assets are verified before extraction and never executed or installed.
