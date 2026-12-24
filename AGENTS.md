# Chameleon — Agent Instructions

Chameleon is a Go-native portable personal agent-harness manager. Its repository
owns the Chameleon CLI, quality tooling, and developer setup.

## Authority and routing

- Mandatory engineering gates: `docs/dev/QUALITY.md`.
- Local tool setup and ownership: `docs/dev/LOCAL_QUALITY_SETUP.md`.
- Contribution workflow and licensing: `CONTRIBUTING.md`.
- Current command reference: `docs/commands.md`.
- Website-owned Markdown under `website/` belongs to the documentation
  workstream. Do not format, refactor, or delete it. Chameleon owns
  `docs/commands.md` and `docs/dev/`.

Load only the guidance needed by the task. Do not add competing contribution,
quality, or setup entrypoints.

## Chameleon Go quality

- The module is `github.com/soulcodex/chameleon`. Keep domain and application
  inward-facing. Cobra, parsers, concrete adapters, rendering, and I/O live at
  adapters or `cmd/di`. Manual DI wires explicit streams and context. Do not add
  Viper, a DI framework, a service locator, a catch-all utils package, or unused
  interfaces.
- Use pinned tools from `.tools/` after `scripts/setup.sh --install`. Offline
  checks use `scripts/setup.sh --check`. Never install globally or use sudo,
  Homebrew, apt, startup edits, or fetched-script execution for local setup.
- Run `just build`, `just test`, and `just lint-go` for Go-affecting work.
  `just test` runs the complete uncached/race Go suite in pinned disposable
  Docker. Unavailable Docker blocks tests with no host fallback, and all
  OpenCode-specific tests, compiled-CLI journeys and OpenCode runtime validation are
  Docker-only. `just lint-go` owns gofmt check, `go vet ./...`,
  `golangci-lint config verify`, `golangci-lint run ./...`, and
  `just lint-deadcode`. The pinned deadcode 0.54.0 gate runs
  `ci/quality/deadcode.sh` over production `./...` for CGO0 darwin/linux
  amd64/arm64, requires prepared `.tools`, public modules and off telemetry
  mode, and fails on first-party findings or analyzer errors even though
  upstream deadcode exits zero. Local and ordinary CI call the same gate.
  Normal CI uses matching pinned versions and configuration with no
  `continue-on-error`.
- Go target is 300 physical lines and the native hard cap is 330 in
  `.golangci.yml` (`revive` `file-length-limit`, comments and blank lines
  counted). Authored tests and maintained examples are in scope. Do not fake
  generated markers, split solely to satisfy line count, or compress code or
  comments artificially.
- Use named values for behavior-driving numbers and strings. mnd covers
  production literals and skips `_test.go`. goconst covers tests and configured
  literal types. Keep test expectations independent from production constants.
- Respect depguard. Domain must not import application, adapters or CLI, Cobra,
  or parser packages. Application must not import concrete adapters or Cobra.
  File rules cover direct, nested, and test files. Application owns portable
  intent, use-case orchestration and consumed ports. Concrete destination-tool
  layout, serialization and configuration receipt interpretation belong to
  adapters. Return concrete Go types unless a consumed boundary justifies an
  exception. See `docs/dev/QUALITY.md` for semantic ownership and return review.
- Keep `nolintlint` directives specific, explained, and used. Do not weaken lint
  configuration, raise thresholds, or add broad exclusions. A genuine boundary
  or size exception needs explicit owner acceptance.
- Admit only distinct valuable tests. Identify the observable boundary, protected
  contract, realistic failing defect, smallest proving layer, and existing
  equivalent. Do not add tests inspecting lint or workflow configuration shape,
  getter or setter tests, mock choreography, or source snapshots. Follow
  `docs/dev/QUALITY.md` for assertion review and controlled failure-sensitivity
  evidence when protection is uncertain or materially risky.

## Project Markdown and docs

- Chameleon-authored Markdown, including README, AGENTS, CONTRIBUTING,
  `docs/commands.md`, `docs/dev/`, and skills, must be at most 300 physical lines
  per file. Count frontmatter, blanks, and fences. CRLF is one terminator. A
  final newline adds no extra line and final unterminated lines count.
- Run `just lint-markdown` (rumdl check, rumdl fmt --check, direct line count)
  and `just fmt-markdown` for Chameleon Markdown. Only exact verified generated
  or website-owned paths documented in `docs/dev/QUALITY.md` are excluded. Never
  exempt whole docs, skills, or reference trees.
- Keep README a compact truthful entrypoint. Link detailed setup, quality, and
  command documentation instead of duplicating manuals.
- Update affected docs in the same change when adding, renaming, or removing
  commands, recipes, flags, or paths.

## Shell and CI

- Every shell script in `scripts/` must be ShellCheck-clean at
  `--severity=style --external-sources` with zero suppressions. Use
  `#!/usr/bin/env bash`, source directives for dynamic paths, pure Bash over sed
  where possible, grouped redirections, and no unused variables.
- Workflow changes must pass `actionlint`. Do not add unit tests that inspect
  workflow YAML shape. Preserve `.github/workflows/sast.yml`, `CODEOWNERS`,
  Dependabot, and remote protections unless explicitly authorized.

## Hosted installation verification

`.github/workflows/dispatch.installation-verification.yml` is the only native
hosted-installation exception. After a successful `Homebrew tap` run on `main`
or manual dispatch on `main`, it may check the latest published stable release
through tag-pinned `install.sh` and `soulcodex/tap/chameleon` on disposable
`ubuntu-24.04` and `macos-26-intel` runners with isolated temporary HOME, XDG
and cache state and explicit binary paths, with no sudo, startup edits or
retained personal state. Check only the installed binary location, exact
`chameleon VERSION (SOURCE)` output and `--help`. Do not run installed-product
init/check/apply, OpenCode/adapter features, MCPs or npx journeys there. Existing
PR tests and local Docker rules remain unchanged.

## Commits and commands

Use Conventional Commits such as `feat(cli):`, `feat(setup):`, `fix(cli):`,
`fix(tooling):`, `docs(...)`, `test(...)`, and `chore(ci):`.

```text
just setup          # offline check. Pass --install to prepare .tools/
just build          # build bin/chameleon
just test           # full Go suite in pinned disposable Docker
just lint           # Go and Markdown quality gates
just lint-go        # gofmt, go vet, golangci-lint verify/run, deadcode gate
just lint-deadcode  # four-target first-party production deadcode gate
just lint-markdown  # rumdl plus direct 300-line cap and exclusions
just fmt-markdown   # format Chameleon Markdown with rumdl
```
