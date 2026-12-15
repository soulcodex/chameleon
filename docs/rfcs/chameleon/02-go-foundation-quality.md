# Slice 02: Establish the Go CLI and mandatory quality boundary

- Status: Current. Dependency/bootstrap feasibility preflight, no product
  changes.
- Depends on: Slice 01, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

A real self-contained help/version entrypoint and inward dependency topology,
with enforceable Go/Markdown quality, compact documentation and one macOS/Linux
developer setup entrypoint before feature code is added.

## Affected surfaces and ordered work

1. Add go.mod/go.sum, cmd/chameleon/main.go, cmd/di, the minimal consumed
   internal/application and internal/adapters/cli/cobra boundaries,
   internal/adapters/output and internal/pkg/buildversion. Use the renamed
   canonical module. Do not create empty packages for every future capability.
2. Verify/pin a supported Go patch, Cobra and the maintained native lint tools.
   Domain and application cannot depend on Cobra, YAML/JSONC nodes or concrete
   adapters. Manual DI wires explicit streams/context. No Viper or DI framework.
3. Introduce new-code Apache-2.0 LICENSE/NOTICE and CONTRIBUTING.md early,
   preserving required MIT notices for retained legacy material. Coordinate the
   docs owner and remove competing contribution entrypoints. OSS Slice 15 owns
   final attribution/readiness, not a license change invented at release time.
   Establish .golangci.yml, repository AGENTS routing and docs/dev/QUALITY.md.
   Enforce the RFC's Go target 300/hard cap 330 through native revive
   file-length-limit, max: 330, skip-comments/skip-blank-lines false. Keep
   run.tests true and maintained examples in scope. No separate Go line scanner.
   Preserve production mnd, test-inclusive goconst, actual-path depguard and
   nolintlint. Keep authored tests analyzed, standard checks and explicit revive
   default-rule behavior. Do not claim mnd inspects tests. Run disposable native
   diagnostic probes, not YAML-shape tests.
4. Add direct just build/test/lint-go commands and matching current command
   docs. Keep old checks only while their source remains. Normal code/main CI
   gets same-version lint/build/vet and focused tests with no continue-on-error.
   Coordinate docs/required-check identities, do not redesign release policy
   yet.
5. Implement help, version and --version with injected dev/release source
   identity. No aliases, old catalog listing or Agentic env vars are required.

## Project documentation and developer setup

- Add .rumdl.toml and pin rumdl consistently in local setup and normal CI. just
  lint-markdown runs rumdl check, rumdl fmt --check and a direct physical line
  count over tracked authored Markdown. just fmt-markdown owns formatting. Use
  the RFC's 300-physical-line cap independently from MD013 100-character width
  and user harness max_lines/null. Include hidden guidance, skills/references,
  docs and future .mdx. Exempt only exact verified generated/legal/third-party/
  fixture paths with owner/provenance, never whole docs/skills/RFC trees.
- Keep README small, aiming at Valado's 100-line entrypoint. In this foundation
  keep only truthful available help/build/setup/contribution/license links, add
  installed quick-start/release claims only when their owning evidence exists.
  Detailed setup goes in docs/dev/LOCAL_QUALITY_SETUP.md and CONTRIBUTING.md.
- Author scripts/setup.sh as the sole local development bootstrap entrypoint,
  exposed through just setup for prepared callers as well. This script owns
  real multi-tool/host coordination, not a one-command wrapper. Default and
  --check are offline/read-only version/availability checks. --install prepares
  pinned Go/golangci-lint/rumdl/ShellCheck/just plus tools actually required by
  maintained gates under ignored .tools/, using only documented host Bash/
  HTTPS/archive/SHA-256 prerequisites. It must not merely leave core tools as
  separate manual-install tasks. Use official reviewed assets with fixed
  per-host digests and compatible external reuse, not global package managers.
- Support only macOS/Linux amd64/arm64. No Windows, sudo, curl-to-shell, startup
  edits, global overwrite, credentials, personal/native installs or CI use.
  Document .tools/bin/just and recipe-local tool PATH so prepared commands work
  without persistent shell mutation. Align version pins with owning go.mod/CI
  configurations and future release-helper needs, no unrelated Python/Rust/
  website dependency suite. Use Bash and zero ShellCheck style findings.
- Preflight unsupported hosts/options/prerequisites before writes. Repeated
  install reuses matching verified state, unknown/incompatible paths conflict.
  A download/integrity/I/O failure stops and reports prepared/failed/remaining
  tools without rollback, leaves unmanaged state untouched and cleans only its
  private scratch. Document owned-tool removal/update. Keep script/code files
  around 300 lines through cohesive responsibility, not Valado's 725-line copy.
- CI uses pinned owning setup actions and the same versions/quality recipes,
  never scripts/setup.sh --install. Normal/main checks require Markdown/static
  evidence where affected, metadata-only release PRs retain policy-only rules.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Real CLI mapping | Focused built-binary help/version and invalid-flag smoke, exact output stream/exit policy |
| Portable entrypoint | Binary runs outside repo without Node/Bash/jq/yq/Go on PATH |
| Quality enforcement | Native config verification and exact 330/331-line production/test size probes, maintained-example lint coverage, plus distinct literal/inward-import diagnostics. Size passes at 330 and fails at 331, target stays 300 |
| Project Markdown | Actual rumdl lint/format plus direct exact 300/301-line checks including blanks/fences and CRLF/last-line semantics, authored docs fail at 301 while generated/legal exclusions remain narrow |
| Developer setup | Native supported-host clean setup reaches real build/lint/help, repeated install is unchanged and offline --check has no network/write effects |
| Setup refusal/integrity | Controlled public invocation rejects unsupported host/missing prerequisites before state, corrupt asset is not executed/installed and existing tools survive |
| Small README | Reader/reference review shows one concise entrypoint and linked setup/manual content, no unreleased install/badge claims |
| Architecture wiring | Build/lint plus scoped dependency review, no fake tests reading source/lint config |

## Checks, risks and recovery

gofmt, go build ./cmd/chameleon, go vet ./..., focused go test,
golangci-lint config verify and golangci-lint run ./..., rumdl check/format
checks, the direct Markdown size gate and ShellCheck --severity=style
--external-sources for maintained scripts. Native setup smoke is limited to
authorized disposable environments, report runner gaps. Do not run a race
matrix solely for synchronous help/version. Freeze intended exits: 0 success,
1 findings/domain conflict, 2 invocation or incomplete I/O validation. Restore
only this slice if foundation cannot meet the quality guard. No installed CLI
or native personal config is switched.

## Required quality, authority and handoff

Delivery follows the [local rollup workflow](MIGRATION_WORKFLOW.md): this
slice's source uses its own branch/worktree from the current validated rollup
tip, then integrates only the exact checked/reviewed commit with ff-only. No
per-slice main PR/merge. Live external effects remain separately authorized.

Apply
[the RFC quality gate](references/engineering.md#mandatory-engineering-quality-and-rollout-gates)
for touched code/tests: pinned native lint, Go target 300/hard cap 330, inward
imports, SRP/SoC and named meaningful values. Admit only distinct valuable tests
at the smallest proving layer. Record the bounded refactor decision and
preservation evidence, or no-change/defer. Do not defer these gates to final
acceptance. Static-only slices mark irrelevant code/tests/refactors not
applicable.

Only the current eligible slice under recorded owner continuation may run after
the Accepted RFC is integrated into the local rollup. Delegate production work
to worker in its own verified worktree, keep coordination checkout untouched and
preserve user work. Architect owns plans/reviews. Use neutral concurrent
design/security review of the exact diff. Supply verified contract deltas to the
[docs owner](DOCS_WEBSITE_HANDOFF.md), including required same-change reference
edits, without taking website scope. Record exact head, scenario/lint/refactor
evidence, verdict and remaining gates in the scratchpad. Stop on unknown
ownership, leaked values, unsupported format, changed base or wider
contracts/authority. Continuation permits only the next eligible local slice
after all gates pass. External-write, history-rewrite, install, release and
account gates remain.

## Execution preflight

Start from validated rollup1949cff77fb4fa89fdf532a4a89c741937e7bf56 in the
isolated migration/chameleon-slice-02 worktree. Verify current official pins and
asset/checksum closure before implementing setup. Existing Homebrew tools are
not clean-bootstrap evidence. Native Darwin arm64 and an existing Linux aarch64
Docker daemon are available, no native amd64 runner is established yet.

The tracked Markdown baseline has three files over300 lines:
docs/customization.md319, skills/backend/golang-manual-di/SKILL.md330 and
skills/backend/terraform-infrastructure/SKILL.md464. A bounded reference
extraction can preserve their meaning and paths while enabling the project gate.
If touched, declare resources and update affected docs/indexes in the same
change. Do not waive the cap, redesign their content or retire legacy source
early. The unchanged222-line example_di.go is a build-ignored tokenized library
reference, not a compiled Chameleon example. Record its exact provenance while
retained, do not use that to skip maintained product examples.

The new build uses canonical github.com/soulcodex/chameleon and initial
unpublished VERSION0.1.0, not legacy Agentic1.0.0 continuity. Native lint,
CLI output/exit/outside-repo smoke, controlled setup and physical line probes
remain required. Stop/checkpoint any concrete bootstrap/platform conflict
rather than silently adding a new runtime/distributor or weakening acceptance.

### Verified implementation choices

Use Go1.27.5, Cobra1.10.2, golangci-lint2.16.0, rumdl0.4.2, ShellCheck0.12.0 and
just1.59.0. Maintainer release assets/digests and Go download metadata establish
all20 native archives. Go1.27 requires macOS13+, so preflight that floor before
writes. Use rumdl Linux musl archives on Linux rather than adding libc
detection. GitHub's official uploaded-asset SHA256 is accepted reviewed digest
provenance, including ShellCheck, which publishes no separate checksum file.

CLI/library dependencies remain separated from standalone GPL development
tools. Download/extract only after fixed-digest verification, no fetched script
execution. Native proof in this slice covers actual Darwin arm64 and Linux
arm64 environments. Record missing native amd64 evidence honestly alongside
cross-build evidence, without claiming translation proves native execution.
Release-platform acceptance still needs its owning native evidence.
