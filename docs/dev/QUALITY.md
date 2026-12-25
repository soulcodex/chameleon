# Quality Gates

This page is Chameleon's repository-wide quality entrypoint and agent routing
boundary. Go engineering rules are in [GO.md](GO.md).

## Scope and ownership

Chameleon owns the CLI source, quality tooling, `docs/commands.md` and
`docs/dev/`. Website-owned Markdown under `website/` belongs to the
documentation workstream: do not format, refactor or delete it.

Canonical contribution workflow and licensing live in
[CONTRIBUTING.md](../../CONTRIBUTING.md). The current CLI command reference and
development recipes live in [docs/commands.md](../commands.md). Local tool setup
and `.tools/` ownership live in [LOCAL_QUALITY_SETUP.md](LOCAL_QUALITY_SETUP.md).
Do not add competing contribution, quality or setup entrypoints.

Preserve `.github/workflows/sast.yml`, `CODEOWNERS`, Dependabot and remote
protections unless explicitly authorized. PR can forge workflow success, so
CODEOWNERS, required-workflow protection, the eight named required status checks
(owner-configured in the remote ruleset) and release activation remain external
controls that repository source does not provision or prove.

## Go quality

Go implementation, package boundaries, manual DI, linter configuration,
deadcode, required commands and semantic ownership live in [GO.md](GO.md). Go
test layout and assertion rules are there too; test admission and Docker-only
execution rules are below.

## Test admission and failure sensitivity

Before adding or changing a test, identify its observable boundary, protected
contract, realistic failing defect, smallest proving layer and existing
equivalent. Retain distinct protection, not counts. Expected results must be
independent of the production decision. A test name, Testify syntax or green
suite does not prove that a regression would fail.

For uncertain or material-risk protection, run a focused controlled mutation or
red/green check in disposable Docker: copy subject source to private writable
storage, introduce the defect, record the failing assertion, restore source and
verify green. Compile failure is not failure-sensitivity evidence. Keep
worktree source unchanged and mutation harnesses outside product source.
Remove redundant or false-green tests only after preserving their distinct
assertions at the smallest consumer boundary. Do not add production hooks,
assertion wrappers, getter or setter tests, mock choreography, source snapshots
or schema-field mirror tests.

## Docker-only test execution

`just test` runs the complete Go suite uncached and with `-race` inside
disposable Docker using this pinned image:

```text
docker.io/library/golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e
```

It prepares public modules into ignored `.tools/go-test/` with pinned host Go,
explicit public proxy/sumdb, telemetry and local toolchain settings, then mounts
only source and module cache read-only with container-owned HOME/XDG/build/test
tmpfs and no network, privileges or host mounts. Docker is a test prerequisite.
Unavailability refuses without host fallback.

The compiled CLI journey uses a loopback-only HTTPS fixture for fixed
`api.github.com`. `just test` adds only `--add-host=api.github.com:127.0.0.1`
and `--sysctl=net.ipv4.ip_unprivileged_port_start=0` so UID 65534 can bind
`127.0.0.1:443` with network none, read-only rootfs, no capabilities, and only
read-only source and module mounts. A per-run synthetic CA exists only in
container tmpfs and reaches compiled children via `SSL_CERT_FILE`. Certificate
and hostname verification stay enabled. No production transport or trust changes.

All Go, OpenCode-specific, compiled-CLI journeys and OpenCode runtime validation
run only in disposable Docker, including inside `just test`. Never run them on
the host with temporary HOME/XDG. OpenCode compatibility uses the verified 2.6.4
image with container-owned HOME/XDG and MCPs disabled. Go compiler and OpenCode
runtime images have separate roles. The exact hosted native installation
exception is owned by
[Installation verification](RELEASE.md#installation-verification).

## Release bundle verification

`python3 ci/release/verify.py` verifies selected local bundles from explicit
captured native evidence and local bytes without network, archive execution or
spawning `go` or `gpg`. It needs Python 3.12 and pinned `release/public.asc`
trust-anchor bytes. See [RELEASE.md](RELEASE.md) for native capture and layout contracts.

Each mode requires `--goroot DIR` for pinned Go `LICENSE` and `PATENTS` bytes
and exactly one of `--build-info-dir DIR` for captured `<os>_<arch>.buildinfo.txt`
and `.sha256.txt` evidence, or `--extract-binaries DIR` to emit binaries for
visible native `go version -m` and `sha256sum` capture. For example:

```bash
python3 ci/release/verify.py snapshot --bundle DIR --version 0.0.0-SNAPSHOT-<short-sha> \
  --sha <full-sha> --goroot DIR --build-info-dir DIR
python3 ci/release/verify.py unsigned --bundle DIR --tag vX.Y.Z --sha <full-sha> \
  --goroot DIR --extract-binaries DIR
python3 ci/release/verify.py bundle --bundle DIR --tag vX.Y.Z --sha <full-sha> \
  --goroot DIR --build-info-dir DIR --gpg-captures DIR
```

Snapshot verifies four archives and `SHA256SUMS`. Unsigned verifies the same
five entries against canonical `--tag`/`--sha`. Bundle requires
`SHA256SUMS.sig` and `--gpg-captures DIR` with native public-key and detached
signature captures. The verifier checks the pinned `release/public.asc`
certificate SHA256 and primary and signing subkey fingerprints from those
captures without running GnuPG. All modes enforce canonical identity, exact
asset layout, archive member safety, source attribution, captured build
information and clean Git metadata. Exit 0 means selected local checks passed.
Diagnostics use stderr. Verification does not execute the binary, run Go or
GnuPG, use GitHub state, or modify source or trust anchor. Trimpath omits
injected `-ldflags`, so runtime version still needs native smoke evidence.
Attribution presence is not legal completeness. `go-licenses` assembly warnings
remain non-fatal. CI signing and activation stay separate gates.

Run release-verifier tests in pinned Python 3.12 Docker with pinned Go 1.27.5
mounted read-only, network disabled, read-only source, UID 65534 and
container-owned temporary directories:

```bash
python3 -B -m unittest discover -s ci/release -p 'test_*.py' -v
```

## Python helper quality

`ci` helpers and tests use development-only gates configured in
`ci/pyproject.toml`, `ci/uv.lock`, `.github/workflows/shared.quality-python.yml`
and the native Pyrefly bootstrap: Python 3.12, pinned uv and native Pyrefly.
Locked Ruff, Pylint and Pymaxlines versions are owned only by `ci/pyproject.toml`
and `ci/uv.lock`; the workflow checks the installed executables without copied
expected-version assertions. They stay out of the Go module, runtime and release
archives. `setup.sh` and `just` do not prepare them. Prepare the workflow-pinned
uv and official Pyrefly separately, or use shared CI. The CI project and its
virtual lock package follow the root release cohort described in
[RELEASE.md](RELEASE.md).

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
discovery over `ci .` includes helpers and tests under `ci/release`, with no
added exclusions or broad ignores. Docker discovery runs the release suite
once. Normal PR validation calls the shared Python quality workflow directly.

## Project Markdown

Pinned rumdl 0.4.2 uses `.rumdl.toml`. Run:

```bash
just lint-markdown
just fmt-markdown
```

`README.md` stays a compact truthful entrypoint linking detailed setup, quality
and command documentation instead of duplicating manuals. Update affected docs
in the same change when adding, renaming or removing commands, recipes, flags
or paths.

`just lint-markdown` runs a direct physical-line count over tracked authored
`.md` and `.mdx` files, including hidden guidance, then `rumdl check .` and
`rumdl fmt --check .`. The cap is 300 physical lines per file, counting
frontmatter, blanks and fences. CRLF is one terminator, a final newline adds no
phantom line and a final unterminated line counts. It is independent of user
harness configuration and MD013 width. Chameleon-owned Markdown, including
`README.md`, `AGENTS.md`, `CONTRIBUTING.md`, `docs/commands.md`, `docs/dev/` and
skills, must pass both gates without exclusion.

Exact exclusions:

| Path | Owner | Provenance and reason |
| --- | --- | --- |
| `CHANGELOG.md` | release-please | Generated release notes. Excluded from formatting and cap. |
| `website/docs/DESIGN.md` | website workstream | Impeccable token-bearing design schema. Prettier owns formatting. The 300-line cap still applies. |

These exact verified paths belong to owners outside the CLI workstream. Only
these exclusions are allowed; never exempt whole docs, skills or reference
trees, and no directory-wide `docs/` or `skills/` exclusion is permitted. The
design-schema exclusion preserves metadata and headings, is validated by
`pnpm --dir website format:check`, and stays in the direct line-count check.

## Shell and workflow checks

Every shell script in `scripts/` must use `#!/usr/bin/env bash`, source
directives for dynamic paths, pure Bash over `sed` where possible, grouped
redirections and no unused variables. Maintained shell scripts, including every
script in `scripts/` and `install.sh`, must pass ShellCheck 0.12.0 at style
severity with external sources and zero suppressions:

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
Workflow changes must pass `actionlint`. No test asserts workflow or
lint-config source shape, and native lint probes are disposable.

## CI mapping

`Validate` runs on pull requests against `main` and calls the reusable Go, Markdown, Python, static
and release-verifier workflows once each, plus `sast.yml`. Every pull request, including
release-please version pull requests, runs the real checks directly without actor, path or policy
selection and produces eight named check contexts:

| Required real check | Outcome |
| --- | --- |
| `Go quality / Go quality` | fmt, vet, lint, build, Docker Go tests, four-target deadcode |
| `Markdown quality / Markdown quality` | rumdl and physical line cap |
| `Python quality / Python quality` | Locked format, lint, size and strict types |
| `Static quality / Static quality` | ShellCheck and actionlint |
| `Release verifier integration / Release verifier integration` | Docker verifier/installer and compiled CLI contracts |
| `SAST / Go vulnerability` | Existing Go advisory scanner |
| `SAST / Semgrep` | Existing scanner behavior |
| `SAST / Trivy` | Existing secret-scanner behavior |

`SAST / Static quality` is schedule-only and is not required on pull requests.
`shared.quality-go.yml` runs the pinned Go format, vet, golangci-lint, build, `just test` and
deadcode gates once; `shared.quality-markdown.yml` runs just 1.59.0, rumdl 0.4.2 and
`just lint-markdown`; `shared.quality-python.yml` runs Python 3.12; `shared.quality-static.yml` runs
ShellCheck 0.12.0 style/external-sources on tracked `*.sh` and actionlint 1.7.12 on all workflows.
`shared.integration-release-verifier.yml` prepares public Go modules, then runs `sh -n install.sh`
and `ci/release` unittests in pinned Python 3.12 Docker (read-only Go 1.27.5 and prepared modules,
no network, UID 65534, read-only source, dropped capabilities, no-new-privileges, owned
HOME/XDG/GPG/cache). `sast.yml` keeps govulncheck 1.11.0 on Go 1.27.5, Semgrep 1.190.0 on pinned
Python 3.12 and secret-only Trivy 0.36.0. Semgrep scan failures block the job; only SARIF uploads
are advisory. Its schedule also calls shared static quality, while normal PR validation calls
shared static once and SAST scanners once.

Release lifecycle and recovery are in [RELEASE.md](RELEASE.md).

## Setup and recovery

See [local quality setup](LOCAL_QUALITY_SETUP.md) for `.tools/` ownership,
update, removal, offline checks, and failure reporting.
