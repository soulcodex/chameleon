# Go Engineering Guide

This page owns Chameleon Go package boundaries, manual dependency injection,
lint configuration, deadcode policy and required Go commands. Test admission
and Docker-only execution are in
[QUALITY.md](QUALITY.md#test-admission-and-failure-sensitivity) and
[QUALITY.md](QUALITY.md#docker-only-test-execution). Local tool setup and
`.tools/` provenance are in [LOCAL_QUALITY_SETUP.md](LOCAL_QUALITY_SETUP.md).

## Package boundaries and manual DI

- The module is `github.com/soulcodex/chameleon`. Keep domain and application
  inward-facing. Cobra, parsers, concrete adapters, rendering and I/O live at
  adapters or `cmd/di`. Manual DI wires explicit streams and context.
- Do not add Viper, a DI framework, a service locator, a catch-all utils package
  or unused interfaces.
- Respect depguard. It checks import direction, not semantic ownership. Domain
  must not import application, adapters or CLI, Cobra or parser packages.
  Application must not import concrete adapters or Cobra. File rules cover direct
  and nested files, including test files.
- Application owns portable intent, use-case orchestration and consumed ports.
  Concrete destination-tool layout, serialization and configuration receipt
  interpretation belong to adapters. OpenCode configuration keys, paths and
  ownership receipts stay in `internal/adapters/opencode`. Chameleon's
  state/staging namespace and opaque adapter selection are product policy.
- Return concrete Go types unless a consumed contract requires an interface or
  `any`. Each exception needs actual implementations, consumers and a specific
  capability, lifetime or dynamic-data reason. Do not add a wrapper or leak an
  adapter or SDK type inward merely to change a return signature.

## Toolchain and commands

Use pinned tools from `.tools/` after `scripts/setup.sh --install`. Verify an
existing checkout offline with `scripts/setup.sh --check`. Never install tools
globally or use sudo, Homebrew, apt, startup edits or fetched-script execution
for local setup. See [LOCAL_QUALITY_SETUP.md](LOCAL_QUALITY_SETUP.md) for setup
ownership and provenance.

Run `just build`, `just test` and `just lint-go` for Go-affecting work:

```bash
just build
just test
just lint-go
just lint-deadcode
golangci-lint config verify
golangci-lint run ./...
```

`just lint` runs `just lint-go` and `just lint-markdown`. `just test` runs the
complete uncached/race Go suite in pinned disposable Docker. Unavailable Docker
blocks tests with no host fallback. All OpenCode-specific tests, compiled-CLI
journeys and OpenCode runtime validation are Docker-only. Go runtime and local
tests never run on the host with temporary HOME/XDG. Follow the test admission
and Docker execution rules in
[QUALITY.md](QUALITY.md#test-admission-and-failure-sensitivity) and
[QUALITY.md](QUALITY.md#docker-only-test-execution).

## Lint configuration and length

Pinned golangci-lint 2.16.0 uses `.golangci.yml` locally and in CI.
`just lint-go` checks `gofmt -l cmd internal schemas test`, runs `go vet ./...`,
verifies configuration, runs configured linters, then runs `just lint-deadcode`
once. Standard Go linters stay alongside revive, mnd, goconst, depguard and
nolintlint. Local and normal CI use matching pinned versions and configuration
with no `continue-on-error`.

- `run.tests` is explicitly `true`, so authored tests are analyzed.
- Revive keeps default rules via `enable-default-rules: true` and adds native
  `file-length-limit` with `max: 330`, `skip-comments: false` and
  `skip-blank-lines: false`. Target 300 physical lines, 330 pass and 331 fail,
  counting comments and blank lines. Authored Go tests and maintained examples
  are in native lint scope. Do not fake generated markers, split solely to
  satisfy line count, or compress code or comments artificially.
- Use named values for behavior-driving numbers and strings. mnd covers
  production literals with argument, assign, case, condition, operation and
  return checks; `_test.go` numeric semantics remain review-owned. goconst sets
  `ignore-tests: false` and `exclude-types: []` so tests and call-site literals
  participate. Pinned golangci-lint v2.16.0 retains its built-in `[Call]` default
  when `exclude-types` is empty, so `.golangci.yml` clears it with
  `ignore-calls: false`. Expected test literals remain independent from
  production constants.
- nolintlint requires specific linter names and explanations and rejects unused
  directives. Keep directives specific, explained and used. Do not weaken lint
  configuration, raise thresholds or add broad exclusions. A genuine boundary
  or size exception needs explicit owner acceptance.

## Production reachability (deadcode)

`ci/quality/deadcode.sh` is the sole gate owner for pinned
`golang.org/x/tools/cmd/deadcode` v0.54.0 built from source by `scripts/setup.sh`
or CI with prepared Go 1.27.5. It analyzes production `./...` for CGO0
darwin/linux amd64/arm64 with no custom tags and no `-test`, filters output to
`github.com/soulcodex/chameleon` first-party packages, and emits explicit
qualified function names and file positions labeled by target. Upstream
deadcode returns zero when it reports findings. The gate maps any nonempty
finding report to nonzero, preserves tool stderr, and refuses missing or wrong
tools, missing owned telemetry-off mode, missing prepared public modules, or
analyzer/load failures. The gate installs or fetches nothing and never cleans
source. It reads prepared public modules in `.tools/go-test/gomodcache` and
private Go state in `.tools/go-state` without reading or writing personal
caches or owner telemetry settings. Local `just lint-go`/`just lint` and
ordinary CI call this same gate once.

## Go test layout and assertions

Pure unit tests stay beside their domain, application or adapter owner.
Integration, acceptance and end-to-end suites live under root `test/` by
observable boundary. Retained Go suites use native `testing` with direct pinned
Testify `require` and `assert`: fatal `require` for setup prerequisites, explicit
assertions for outcomes, no assertion wrappers, and no suite or mock scaffolding.
Test-only assertion modules must stay outside the release binary dependency
closure.
