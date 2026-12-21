# Quality Gates

This page defines Chameleon's repository-owned Go, Markdown, shell and CI quality boundaries.

## Go quality

Pinned golangci-lint 2.16.0 runs with `.golangci.yml`, both locally and in
normal CI. Run:

```bash
just lint-go
just lint-deadcode
golangci-lint config verify
golangci-lint run ./...
```

`just lint-go` checks `gofmt -l cmd internal schemas test`, runs `go vet ./...`,
verifies the configuration, runs all configured linters, and then runs
`just lint-deadcode` once. `just lint` runs `just lint-go` and `just lint-markdown`.
Standard Go linters remain enabled alongside revive, mnd, goconst, depguard, and
nolintlint. Pure unit tests stay beside their domain, application, or adapter
owner. Integration, acceptance, and end-to-end suites live under root `test/` by
observable boundary. Retained Go suites use native `testing` with direct pinned
Testify `require` and `assert`: fatal `require` for setup prerequisites, explicit
assertions for outcomes, no assertion wrappers, and no suite or mock scaffolding.
Test-only assertion modules must stay outside the release binary dependency
closure.

### Production reachability (deadcode)

`ci/quality/deadcode.sh` is the sole gate owner for pinned
`golang.org/x/tools/cmd/deadcode` v0.54.0 built from source by `scripts/setup.sh`
or CI with prepared Go 1.27.5. It analyzes production `./...` for CGO0
darwin/linux amd64/arm64 with no custom tags and no `-test`, filters output to
`github.com/soulcodex/chameleon` first-party packages, and emits explicit
qualified function names and file positions labeled by target. Upstream
deadcode returns zero when it reports findings; the gate maps any nonempty
finding report to nonzero, preserves tool stderr, and refuses missing or wrong
tools, missing owned telemetry-off mode, missing prepared public modules, or
analyzer/load failures. The gate installs or fetches nothing and never cleans
source. It reads prepared public modules in `.tools/go-test/gomodcache` and
private Go state in `.tools/go-state` without reading or writing personal
caches or owner telemetry settings. Local `just lint-go`/`just lint` and
ordinary CI call this same gate once.

- `run.tests` is explicitly `true`, so authored tests are analyzed.
- Revive keeps default rules via `enable-default-rules: true` and adds native
  `file-length-limit` with `max: 330`, `skip-comments: false` and
  `skip-blank-lines: false`; target 300 physical lines, 330 pass, 331 fail.
- mnd covers production literals with argument, assign, case, condition,
  operation and return checks; `_test.go` numeric semantics remain review-owned.
- goconst sets `ignore-tests: false` and `exclude-types: []` so tests and
  call-site literals participate. Pinned golangci-lint v2.16.0 retains its
  built-in `[Call]` default when `exclude-types` is empty, so `.golangci.yml`
  clears it with `ignore-calls: false`. Expected test literals remain
  independent from production constants.
- depguard forbids domain imports of application, adapters and CLI, Cobra, and
  parser packages. It forbids application imports of concrete adapters and
  Cobra. File patterns cover direct and nested files, including test files.
- nolintlint requires specific linter names and explanations and rejects unused
  directives.

Authored Go tests and maintained examples are in native lint scope.

## Responsibility boundaries

Depguard checks import direction, not semantic ownership. Application owns
portable intent, use-case orchestration and consumed ports. Concrete
destination-tool layout, serialization and receipt interpretation belong to its
adapter. OpenCode configuration keys, paths and ownership receipts stay in
`internal/adapters/opencode`; Chameleon's state/staging namespace and opaque
adapter selection are product policy.

Return concrete Go types unless a consumed contract requires an interface or
`any`; each exception needs actual implementations, consumers and a specific
capability, lifetime or dynamic-data reason. Do not add a wrapper or leak an
adapter or SDK type inward merely to change a return signature.

## Test admission and failure sensitivity

Before adding or changing a test, identify its observable boundary, protected
contract, realistic failing defect, smallest proving layer and existing
equivalent. Retain distinct protection, not counts. Expected results must be
independent of the production decision; a test name, Testify syntax or green
suite does not prove that a regression would fail.

For uncertain or material-risk protection, run a focused controlled mutation or
red/green check in disposable Docker: copy subject source to private writable
storage, introduce the defect, record the failing assertion, restore source and
verify green. Compile failure is not failure-sensitivity evidence. Keep
worktree source unchanged and mutation harnesses outside product source.
Remove redundant or false-green tests only after preserving their distinct
assertions at the smallest consumer boundary. Do not add production hooks,
assertion wrappers, source snapshots or schema-field mirror tests.

## Docker-only test execution

`just test` runs the complete Go suite uncached and with `-race` inside
disposable Docker using this pinned image:

```text
docker.io/library/golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e
```

It prepares public modules into ignored `.tools/go-test/` with pinned host Go,
explicit public proxy/sumdb, telemetry and local toolchain settings, then mounts
only source and module cache read-only with container-owned HOME/XDG/build/test
tmpfs and no network, privileges or host mounts. Docker is a test prerequisite;
unavailability refuses without host fallback.

The compiled CLI journey uses a loopback-only HTTPS fixture for fixed
`api.github.com`. `just test` adds only `--add-host=api.github.com:127.0.0.1`
and `--sysctl=net.ipv4.ip_unprivileged_port_start=0` so UID 65534 can bind
`127.0.0.1:443` with network none, read-only rootfs, no capabilities, and only
read-only source and module mounts. A per-run synthetic CA exists only in
container tmpfs and reaches compiled children via `SSL_CERT_FILE`; certificate
and hostname verification stay enabled. No production transport or trust changes.

All Go, OpenCode-specific, compiled-CLI journeys and OpenCode runtime validation
run only in disposable Docker, including inside `just test`; never on the host
with temporary HOME/XDG. OpenCode compatibility uses the verified 2.6.4 image
with container-owned HOME/XDG and MCPs disabled; Go compiler and OpenCode
runtime images have separate roles.

Quality gate tests under `ci/quality` run in pinned Python 3.12 Docker with
prepared Linux Go, deadcode and public module inputs read-only, network disabled,
UID 65534, dropped capabilities, no-new-privileges and container-owned temporary
state. They use tiny real Go modules and public setup boundaries, not host
production execution.

## Release bundle verification

`python3 ci/release/verify.py` verifies selected local bundles without network
or archive execution. It needs Python 3.12, GnuPG and pinned Go on `PATH`; see
the [manual release lane](RELEASE.md) for dispatch, layout and recovery.

```bash
python3 ci/release/verify.py snapshot --bundle DIR --version 0.0.0-SNAPSHOT-<short-sha> --sha <full-sha>
python3 ci/release/verify.py unsigned --bundle DIR --tag vX.Y.Z --sha <full-sha>
python3 ci/release/verify.py bundle --bundle DIR --tag vX.Y.Z --sha <full-sha>
```

Snapshot verifies four archives and `SHA256SUMS`; unsigned verifies the same
five entries against canonical `--tag`/`--sha`; bundle requires
`SHA256SUMS.sig`. GnuPG runs in isolated temporary `GNUPGHOME` against pinned
`release/public.asc` primary and signing subkey fingerprints after checking the
certificate SHA256. All modes enforce canonical identity, exact asset layout,
archive member safety, source attribution, build information and clean Git
metadata. Exit 0 means selected local checks passed; diagnostics use stderr and
temp files are removed on success or failure. Verification does not execute the
binary, use GitHub state, or modify source or trust anchor. Trimpath omits
injected `-ldflags`, so runtime version still needs native smoke evidence.
Attribution presence is not legal completeness; `go-licenses` assembly warnings
remain non-fatal. CI signing and activation stay separate gates.

Run release-verifier tests in pinned Python 3.12 Docker with pinned Go 1.27.5
mounted read-only, network disabled, read-only source, UID 65534 and
container-owned temporary directories:

```bash
python3 -B -m unittest discover -s ci/release -p 'test_*.py' -v
```

## Python helper quality

`ci` helpers and tests use the shared development-only Python gates pinned in
`ci/pyproject.toml`, `ci/uv.lock` and
`.github/workflows/shared.quality-python.yml`: Python 3.12, uv 0.13.9, Ruff
0.17.7, Pylint 4.2.0, Pymaxlines 0.7.0 and native Pyrefly 1.5.3. They do not
enter the Go module, runtime or release archives. `setup.sh` and `just` do not
prepare these helpers; prepare the locked environment with uv 0.13.9 and the
official Pyrefly 1.5.3 archive separately, or use shared CI.

With `UV_PROJECT_ENVIRONMENT` set to a separately prepared Python 3.12 environment:

```bash
uv sync --locked --no-build --project ci --python 3.12
"$UV_PROJECT_ENVIRONMENT/bin/ruff" format --check --config ci/pyproject.toml ci .
"$UV_PROJECT_ENVIRONMENT/bin/ruff" check --no-cache --config ci/pyproject.toml ci .
"$UV_PROJECT_ENVIRONMENT/bin/pymaxlines" --config ci/pyproject.toml ci .
PYTHONPATH="$PWD/ci/release:$PWD/ci" "$UV_PROJECT_ENVIRONMENT/bin/pylint" --rcfile ci/pyproject.toml --recursive=y ci
pyrefly check --config ci/pyproject.toml
```

Ruff uses 100-column formatting and E/F/I/ANN/B/C90/PLR/S/PERF rules with
complexity 10, five arguments, ten branches, 40 statements and six returns.
Pymaxlines limits production and test files to 300 physical lines, production
functions to 40 lines and test functions to 80 lines, counting blanks, comments
and docstrings. Pylint enforces cyclic-import, consider-using-with and
unspecified-encoding across the full consumed `ci` tree. Pyrefly uses the strict
preset with configured error rules and `search-path` `.` and `release`. Native
discovery over `ci .` includes helpers and tests under `ci/release` and
`ci/quality`, with no added exclusions or broad ignores. Docker discovery runs
both suites once each. Normal validation calls the shared Python quality
workflow and fails validate when that job fails, cancels or has no result.

## Project Markdown

Pinned rumdl 0.4.2 uses `.rumdl.toml`. Run:

```bash
just lint-markdown
just fmt-markdown
```

`just lint-markdown` runs a direct physical-line count over tracked authored
`.md` and `.mdx` files, including hidden guidance, then `rumdl check .` and
`rumdl fmt --check .`. The cap is 300 physical lines per file, counting
frontmatter, blanks and fences; CRLF is one terminator, a final newline adds no
phantom line and a final unterminated line counts. It is independent of user
harness configuration and MD013 width. Chameleon-owned Markdown, including
`README.md`, `AGENTS.md`, `CONTRIBUTING.md`, `docs/commands.md`, `docs/dev/` and
skills, must pass both gates without exclusion.

Exact exclusions:

| Path | Owner | Provenance and reason |
| --- | --- | --- |
| `CHANGELOG.md` | release-please | Generated release notes. Excluded from formatting and cap. |
| `website/docs/DESIGN.md` | website workstream | Impeccable token-bearing design schema. Prettier owns formatting. The 300-line cap still applies. |
| `docs/agents.md`, `docs/custom-rules.md`, `docs/customization.md`, `docs/getting-started/installation.md`, `docs/index.md`, `docs/profiles.md`, `docs/skills.md`, `docs/vendors.md` | website workstream | Website-owned MkDocs source. |

These exact paths are excluded because they are owned outside the CLI
workstream; no directory-wide `docs/` or `skills/` exclusion is permitted. The
design-schema exact-file exclusion preserves its metadata and headings, is
validated by `pnpm --dir website format:check`, and remains in the direct
line-count check.

## Shell and workflow checks

Maintained shell scripts, including `scripts/setup.sh` and `install.sh`, must
pass ShellCheck 0.12.0 at style severity with external sources and zero
suppressions:

```bash
shellcheck --version
shellcheck --severity=style --external-sources scripts/setup.sh
shellcheck --severity=style --external-sources install.sh
sh -n install.sh
```

Installer command tests use fixed local curl/uname fixtures and real tar, SHA
and GnuPG tools in pinned Python 3.12 Docker with pinned Go 1.27.5 read-only,
network disabled, read-only source, UID 65534 and container-owned temporary
directories:

```bash
python3 -B -m unittest discover -s ci/release -p 'test_install*.py' -v
```

Fixtures prove installer behavior only, not published release, tag/version
agreement or native runtime behavior. ShellCheck suppressions are forbidden.
Workflow changes pass `actionlint`. No test asserts workflow or lint-config
source shape, and native lint probes are disposable.

## CI mapping

Unfiltered PR/main triggers run required fail-closed `validate`. `policy` runs first: absent or
disabled `vars.CHAMELEON_RELEASE_AUTOMATION_ENABLED` and push/main select full validation without
any PR helper. Opt-in stays unset until later external trust-root gates. An opted-in PR checks out
only `event.pull_request.base.sha` into `trusted-base` (`persist-credentials:false`), uses Python
3.12 and step-scoped read-only `GITHUB_TOKEN`, and never loads PR modules or App/release secrets.
`release_policy.py` pins bot 369084751/`chameleon-s-automation[bot]`/`Bot`, repository
`soulcodex/chameleon`, base `main`, branch `release-please--branches--main`, open same-repo PR,
event/API repo/head/base/author agreement, complete `per_page=100` paginated files with explicit
API version and count <3000, and before/after PR reads over immutable base/head trees and blobs.
Only modified `.release-please-manifest.json` (required, empty or one root semver advancing to one
root stable `X.Y.Z`), added/modified regular `CHANGELOG.md`, and optional modified regular
`install.sh` are admitted. Data files are regular `100644`. The installer keeps its regular mode
and one marked `DEFAULT_VERSION="vX.Y.Z"` line matching head manifest, with only that literal
change allowed. Other paths, renames, links, submodules, mode drift, or installer bytes select
full. API, pagination, tree/blob, or drift failures exit nonzero. `metadata_only=true` requires
all four normal jobs `skipped`, `false` requires all four `success`, and policy success plus exact
event head binding is always required.

`core-quality` runs pinned setup-go 1.27.5, golangci-lint 2.16.0 action, just
1.59.0 and rumdl 0.4.2; `just test` prepares product public modules; a private
owned-state Go install prepares deadcode v0.54.0; then `just lint-deadcode` runs
once, `just lint-markdown` runs, and `ci/release` plus `ci/quality` unittests
with `sh -n install.sh` run in pinned Python 3.12 Docker (read-only Go 1.27.5
and prepared public inputs, network none, UID 65534, read-only source, dropped
capabilities, no-new-privileges, container-owned HOME/XDG/GPG/cache).
`python-quality` calls shared Python 3.12 once. `sast` calls reusable `sast.yml`
once with blocking ShellCheck 0.12.0 style/external-sources on tracked `*.sh`,
actionlint 1.7.12 on all workflows, and govulncheck 1.11.0 text/symbol on Go
1.27.5. Semgrep 1.117.0 and secret-only Trivy pin 0.36.0 stay advisory with
non-blocking SARIF upload. `docs-build` strict MkDocs stays ordinary. `validate`
runs `always()` and rejects failed, cancelled, skipped, missing or unexpected
results.

`release-please-config.json` pins 17.13.1 schema, root Go, initial-version 0.1.0,
component-free v tag, draft and only `install.sh` generic extra-file;
`.release-please-manifest.json` is empty. Manual default-off release source is in
the [manual release lane](RELEASE.md). PR can forge workflow success, so
CODEOWNERS/required-workflow protection and activation stay 18 live gates.

## Setup and recovery

See [local quality setup](LOCAL_QUALITY_SETUP.md) for `.tools/` ownership,
update, removal, offline checks, and failure reporting.
