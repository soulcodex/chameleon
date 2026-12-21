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

`python3 ci/release/verify.py` verifies a selected local asset bundle without
network access or archive execution. It requires Python 3.12, GnuPG, and the
pinned Go toolchain on `PATH`.

```bash
python3 ci/release/verify.py snapshot --bundle DIR --version 0.0.0-SNAPSHOT-<short-sha> --sha <full-sha>
python3 ci/release/verify.py bundle --bundle DIR --tag vX.Y.Z --sha <full-sha>
```

Snapshot mode verifies four `chameleon_<version>_<os>_<arch>.tar.gz` archives and
`SHA256SUMS`. Bundle mode also requires `SHA256SUMS.sig`, verified by GnuPG in an
isolated temporary `GNUPGHOME` against the pinned `release/public.asc` primary and
signing subkey fingerprints. The certificate SHA256 is checked before import. Both
modes enforce canonical identity inputs, exact asset layout, archive member safety,
source attribution, build information, and clean Git metadata.

Exit 0 means the selected local checks passed. Diagnostics use stderr. Temporary
files are removed on success and failure. Verification does not execute the
binary, use GitHub state, or modify the source tree or trust anchor. Trimpath build
information omits injected `-ldflags`, so runtime application version still needs
native version and minimal-harness smoke evidence. Structural attribution presence
is not legal-completeness evidence, and stock `go-licenses` assembly-inspection
warnings remain non-fatal limits. CI signing and release activation remain separate
gates.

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

Unfiltered PR and main triggers call one shared Python quality workflow with
Python 3.12 and one `core-quality` job. `core-quality` runs pinned setup-go
1.27.5, golangci-lint 2.16.0 through its pinned action (configuration verify and
run), just 1.59.0, and rumdl 0.4.2 followed by `just lint-markdown`. Go
formatting over `cmd internal schemas test`, vet, build, uncached race tests,
and Markdown gates fail on error with no `continue-on-error`. It also runs the
existing `ci/release` unittest suite and `sh -n install.sh` once in the pinned
Python 3.12 Docker image with the read-only Go 1.27.5 toolchain, network none,
UID 65534, a read-only source mount, dropped capabilities,
no-new-privileges, and container-owned temporary HOME/XDG/GPG/cache
directories. `docs-build` remains an ordinary validation job. The final
`validate` job needs `core-quality`, `python-quality`, `sast`, and `docs-build`,
runs with `always()`, and fails unless every result is `success` (including
cancelled, skipped, or missing results).

`sast` is one reusable security/static owner called once by `validate` and also
scheduled weekly. Its blocking `static-quality` job runs direct ShellCheck
0.12.0 at style severity with external sources over tracked `*.sh` files and
actionlint 1.7.12 over all workflows. Its blocking `go-advisory` job installs
govulncheck 1.11.0 into a runner-temporary `GOBIN` with Go 1.27.5 and runs the
default text/symbol scan on `./...`. `semgrep` (1.117.0) and `trivy`
(action-pinned 0.36.0, secret-only) remain advisory report jobs; findings do not
fail them, scanner or setup errors still do, and advisory SARIF uploads are
non-blocking so forks still scan when write permission is unavailable, with no
`checks: write` or `pull-requests: write`. The website publisher remains
separate in `docs.yml`.

## Setup and recovery

See [local quality setup](LOCAL_QUALITY_SETUP.md) for `.tools/` ownership,
update, removal, offline checks, and failure reporting.
