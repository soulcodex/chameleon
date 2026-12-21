# Quality Gates

This page defines the repository-owned Go, Markdown, shell, and CI quality
boundaries for Chameleon.

## Go quality

Pinned golangci-lint 2.16.0 runs with `.golangci.yml`, both locally and in
normal CI. Run:

```bash
just lint-go
golangci-lint config verify
golangci-lint run ./...
```

`just lint-go` checks `gofmt -l cmd internal schemas test`, runs `go vet ./...`, verifies the
configuration, and runs all configured linters. Standard Go linters remain
enabled alongside revive, mnd, goconst, depguard, and nolintlint. Pure unit
tests stay beside their domain, application, or adapter owner. Integration,
acceptance, and end-to-end suites live under root `test/` by observable boundary.
Retained Go suites use native `testing` with direct pinned Testify `require` and
`assert`: fatal `require` for setup prerequisites, explicit assertions for
outcomes, no assertion wrappers, and no suite or mock scaffolding. Test-only
assertion modules must stay outside the release binary dependency closure.

- `run.tests` is explicitly `true`, so authored tests are analyzed.
- Revive keeps default rules via `enable-default-rules: true` and adds native
  `file-length-limit` with `max: 330`, `skip-comments: false`, and
  `skip-blank-lines: false`. The design target is 300 physical lines. Files up
  to 330 lines pass and 331 lines fail with a native diagnostic.
- mnd covers suspicious production literals using argument, assign, case,
  condition, operation, and return checks. Upstream mnd skips `_test.go`, so
  test numeric semantics remain review-owned.
- goconst sets `ignore-tests: false` and `exclude-types: []` so tests and
  call-site literals participate. Because pinned golangci-lint v2.16.0 retains
  its built-in `[Call]` default when `exclude-types` is empty, `.golangci.yml`
  also clears it with `ignore-calls: false`. Expected test literals remain
  independent from production constants.
- depguard forbids domain imports of application, adapters and CLI, Cobra, and
  parser packages. It forbids application imports of concrete adapters and
  Cobra. File patterns cover direct and nested files, including test files.
- nolintlint requires specific linter names and explanations and rejects unused
  directives.

Authored Go tests and maintained examples are in native lint scope.

## Responsibility boundaries

Depguard checks import direction, not semantic ownership. Review application
values and decisions as well as imports. Application owns portable intent,
use-case orchestration and consumed ports. Concrete destination-tool layout,
serialization and configuration receipt interpretation belong to its adapter.
OpenCode configuration keys, destination paths and configuration ownership
receipts stay in `internal/adapters/opencode`. Chameleon's own state/staging
namespace and opaque adapter selection are product policy.

Return concrete Go types unless a consumed contract requires an interface or
`any`. Each exception needs actual implementations, consumers and a specific
capability, lifetime or dynamic-data reason. Do not introduce a wrapper or leak
an adapter or SDK type inward merely to change a return signature.

## Test admission and failure sensitivity

Before adding or materially changing a test, identify its observable boundary,
protected contract, realistic failing defect, smallest proving layer and any
existing equivalent. Retain tests for distinct protection, not counts.

Review the assertions against the subject's responsibility. Expected results
must be independent of the production decision being checked. A test name,
Testify syntax or green suite does not show that a regression would fail.

For uncertain or material-risk protection, run a focused controlled mutation
or red/green check. In disposable Docker, copy the subject source to private
writable storage, introduce the credible defect, record the actual failing
assertion, restore the source and verify green. A compile failure is not
failure-sensitivity evidence. Keep the worktree production source unchanged
and follow the isolation rules below. Mutation harnesses and evidence stay
outside product source.

Remove redundant or false-green tests only after preserving their distinct
assertions at the smallest appropriate consumer boundary. Do not add production
hooks, assertion wrappers, source snapshots or schema-field mirror tests to
manufacture evidence.

## Docker-only test execution

`just test` runs the complete Go suite uncached and with `-race` inside disposable
Docker using this pinned image:

```text
docker.io/library/golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e
```

It prepares public modules into the ignored `.tools/go-test/` cache with pinned
host Go, explicit public proxy/sumdb, telemetry and local toolchain settings,
then mounts only the source and module cache read-only with container-owned
HOME/XDG/build/test tmpfs, no network, privileges or host mounts. Docker is a
test prerequisite. Unavailable Docker refuses without host fallback.

The compiled CLI journey uses a loopback-only HTTPS fixture for the fixed
`api.github.com` origin. The existing `just test` container therefore adds only
`--add-host=api.github.com:127.0.0.1` and
`--sysctl=net.ipv4.ip_unprivileged_port_start=0`: UID 65534 can bind
`127.0.0.1:443` while the container keeps network none, a read-only rootfs, no
capabilities, and only read-only source and public module cache bind mounts as
host inputs, with no home, config, credentials, socket or writable host-state
mounts. A per-run synthetic CA exists only in the container-owned tmpfs and is
passed only to compiled child processes through `SSL_CERT_FILE`. Certificate
and hostname verification remain enabled. No production transport, endpoint or
trust behavior changes.

All Go tests, OpenCode-specific tests, compiled-CLI journeys and OpenCode
runtime validation execute only in disposable Docker, including inside `just test`.
Never run those tests on the host with temporary HOME/XDG. OpenCode
compatibility uses the exact verified 2.6.4 image with container-owned HOME/XDG
and all MCPs disabled. Go compiler and OpenCode runtime images have separate roles.

## Release bundle verification

`python3 ci/release/verify.py` verifies a selected local asset bundle without network access or
archive execution. It requires Python 3.12, GnuPG, and the pinned Go toolchain on `PATH`. See the
[manual release lane](RELEASE.md) for manual dispatch, retained layout and recovery.

```bash
python3 ci/release/verify.py snapshot --bundle DIR --version 0.0.0-SNAPSHOT-<short-sha> --sha <full-sha>
python3 ci/release/verify.py unsigned --bundle DIR --tag vX.Y.Z --sha <full-sha>
python3 ci/release/verify.py bundle --bundle DIR --tag vX.Y.Z --sha <full-sha>
```

Snapshot mode verifies four archives and `SHA256SUMS`. Unsigned release mode verifies the same
five entries against canonical `--tag` and `--sha`. Bundle mode requires `SHA256SUMS.sig`. GnuPG
checks it in an isolated temporary `GNUPGHOME` against the pinned `release/public.asc` primary
and signing subkey fingerprints. The certificate SHA256 is checked before import. All modes
enforce canonical identity inputs, exact asset layout, archive member safety, source attribution,
build information, and clean Git metadata.

Exit 0 means the selected local checks passed. Diagnostics use stderr. Temporary files are
removed on success and failure. Verification does not execute the binary, use GitHub state, or
modify the source tree or trust anchor. Trimpath build information omits injected `-ldflags`, so
runtime application version still needs native version and minimal-harness smoke evidence.
Structural attribution presence is not legal-completeness evidence, and stock `go-licenses`
assembly-inspection warnings remain non-fatal limits. CI signing and release activation stay
separate gates.

Run the release-verifier tests only inside the pinned Python 3.12 disposable
Docker image with the pinned Go 1.27.5 toolchain mounted read-only, network
disabled, a read-only source mount, UID 65534, and container-owned temporary
directories:

```bash
python3 -B -m unittest discover -s ci/release -p 'test_*.py' -v
```

## Python helper quality

`ci/release` helpers use the same development-only Python gates as the verified
shared workflow. Python 3.12, uv 0.13.9, Ruff 0.17.7, Pylint 4.2.0,
Pymaxlines 0.7.0, and native Pyrefly 1.5.3 are pinned in `ci/pyproject.toml`,
`ci/uv.lock`, and `.github/workflows/shared.quality-python.yml`. They do not
enter the Go module, runtime, or release archives. `setup.sh` and `just` do not
prepare these helpers. Prepare the locked environment with uv 0.13.9 and the
official Pyrefly 1.5.3 archive separately, or use the shared CI workflow.

With `UV_PROJECT_ENVIRONMENT` set to a separately prepared Python 3.12 environment:

```bash
uv sync --locked --no-build --project ci --python 3.12
"$UV_PROJECT_ENVIRONMENT/bin/ruff" format --check --config ci/pyproject.toml ci .
"$UV_PROJECT_ENVIRONMENT/bin/ruff" check --no-cache --config ci/pyproject.toml ci .
"$UV_PROJECT_ENVIRONMENT/bin/pymaxlines" --config ci/pyproject.toml ci .
PYTHONPATH="$PWD/ci/release" "$UV_PROJECT_ENVIRONMENT/bin/pylint" --rcfile ci/pyproject.toml --recursive=y ci/release
pyrefly check --config ci/pyproject.toml
```

Ruff uses 100-column formatting and E/F/I/ANN/B/C90/PLR/S/PERF rules with
complexity 10, five arguments, ten branches, 40 statements, and six returns.
Pymaxlines limits every maintained production and test file to 300 physical
lines, production functions to 40 lines, and test functions to 80 lines, counting
blanks, comments, and docstrings. Pylint enforces cyclic-import,
consider-using-with, and unspecified-encoding. Pyrefly uses the strict preset
with the configured error rules and `search-path` `.` and `release`. Native
discovery over `ci .` includes all helpers and tests; there are no added
exclusions or broad ignores. Normal validation calls the shared Python quality
workflow and fails the validate job when that job fails, cancels, or has no
successful result.

## Project Markdown

Pinned rumdl 0.4.2 uses `.rumdl.toml`. Run:

```bash
just lint-markdown
just fmt-markdown
```

`just lint-markdown` runs a direct physical-line count over tracked authored
`.md` and `.mdx` files, including hidden guidance, then runs `rumdl check .`
and `rumdl fmt --check .`. The project cap is 300 physical lines per file,
counting frontmatter, blank lines, and fences. CRLF counts as one terminator,
a final newline does not add a phantom line, and a final unterminated line
counts. The project cap is independent of user harness configuration and of
MD013 line width.

Chameleon-owned Markdown, including `README.md`, `AGENTS.md`, `CONTRIBUTING.md`,
`docs/commands.md`, `docs/dev/`, and skills, must pass both gates without
exclusion.

Exact exclusions:

| Path | Owner | Provenance and reason |
| --- | --- | --- |
| `CHANGELOG.md` | release-please | Generated release notes. Excluded from formatting and cap. |
| `website/docs/DESIGN.md` | website workstream | Impeccable token-bearing design schema. Prettier owns formatting. The 300-line cap still applies. |
| `docs/agents.md` | website workstream | Website-owned MkDocs source. |
| `docs/custom-rules.md` | website workstream | Website-owned MkDocs source. |
| `docs/customization.md` | website workstream | Website-owned MkDocs source. |
| `docs/getting-started/installation.md` | website workstream | Website-owned MkDocs source. |
| `docs/index.md` | website workstream | Website-owned MkDocs source. |
| `docs/profiles.md` | website workstream | Website-owned MkDocs source. |
| `docs/skills.md` | website workstream | Website-owned MkDocs source. |
| `docs/vendors.md` | website workstream | Website-owned MkDocs source. |

These exact paths are excluded because they are owned outside the CLI
workstream. No directory-wide `docs/` or `skills/` exclusion is permitted.
Chameleon-owned Markdown must pass both gates. The design schema's exact-file
formatter exclusion preserves its required metadata and heading structure.
`pnpm --dir website format:check` validates it with the website's formatter.
The direct line-count check still includes this file.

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

Installer command tests use fixed local curl/uname fixtures and real tar, SHA,
and GnuPG tools. Run them only in the pinned Python 3.12 disposable Docker image
with the pinned Go 1.27.5 toolchain mounted read-only, network disabled, a
read-only source mount, UID 65534, and container-owned temporary directories:

```bash
python3 -B -m unittest discover -s ci/release -p 'test_install*.py' -v
```

Fixture binaries and synthetic transport tags prove installer behavior only.
They do not prove a published release, release-tag/version agreement, or native
runtime behavior; final release verification still checks the actual snapshot
and native smoke path.

ShellCheck suppressions are forbidden. GitHub Actions workflow changes are
checked with `actionlint`. No test asserts workflow or lint-config source shape.
Native lint probes are disposable and do not belong in the repository.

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

`core-quality` runs pinned setup-go 1.27.5, golangci-lint 2.16.0 pinned action, just 1.59.0, rumdl
0.4.2 then `just lint-markdown`, and one `ci/release` unittest + `sh -n install.sh` run in pinned
Python 3.12 Docker (read-only Go 1.27.5, network none, UID 65534, read-only source, dropped
capabilities, no-new-privileges, container-owned HOME/XDG/GPG/cache). `python-quality` calls
shared Python 3.12 once. `sast` calls reusable `sast.yml` once with blocking ShellCheck 0.12.0
style/external-sources on tracked `*.sh`, actionlint 1.7.12 on all workflows, and govulncheck
1.11.0 text/symbol on Go 1.27.5. Semgrep 1.117.0 and secret-only Trivy action pin 0.36.0 stay
advisory with non-blocking SARIF upload. `docs-build` strict MkDocs stays ordinary. `validate`
runs `always()` and rejects failed, cancelled, skipped, missing, or unexpected results.

`release-please-config.json` pins 17.13.1 schema, root Go, initial-version 0.1.0, component-free v
tag, draft, and only `install.sh` generic extra-file. `.release-please-manifest.json` is empty.
Manual default-off release source is in the [manual release lane](RELEASE.md). PR can forge
workflow success, so CODEOWNERS/required-workflow protection and activation stay 18 live gates.

## Setup and recovery

See [local quality setup](LOCAL_QUALITY_SETUP.md) for `.tools/` ownership,
update, removal, offline checks, and failure reporting.
