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

Maintained shell scripts, including `scripts/setup.sh`, must pass:

```bash
shellcheck --severity=style --external-sources scripts/setup.sh
```

ShellCheck suppressions are forbidden. GitHub Actions workflow changes are
checked with `actionlint`. No test asserts workflow or lint-config source shape.
Native lint probes are disposable and do not belong in the repository.

## CI mapping

Normal code and main validation uses the same pinned versions: setup-go 1.27.5,
golangci-lint 2.16.0 through its pinned action (configuration verify and run),
just 1.59.0, and rumdl 0.4.2 followed by `just lint-markdown`. Go formatting
over `cmd internal schemas test`, vet, build, tests, and Markdown gates fail the
job on error with no `continue-on-error`. SAST security checks and the website
docs publisher are owned separately from these CLI gates.

## Setup and recovery

See [local quality setup](LOCAL_QUALITY_SETUP.md) for `.tools/` ownership,
update, removal, offline checks, and failure reporting.
