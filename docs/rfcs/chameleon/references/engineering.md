# Engineering

## Mandatory engineering quality and rollout gates

These are owner-required completion conditions for every slice, not optional
cleanup or work deferred to final acceptance. They apply to new/touched
implementation and tests, CI-only helpers and maintained Go example code. Slice
02 establishes repository-owned enforcement in `.golangci.yml`, `AGENTS.md` and
`docs/dev/QUALITY.md` before feature Go code proceeds. Until that guidance
exists, this RFC is authoritative. Code review must use these gates without
waiting for another owner reminder.

### Native lint and responsibility boundaries

| Requirement | Enforcement and limit |
| --- | --- |
| Mandatory golangci-lint | Pin one compatible golangci-lint v2 version and explicit configuration. Use the same version/config locally and in CI. `golangci-lint config verify` and `golangci-lint run ./...` are required for Go-affecting slices, including authored tests. Add a documented direct `just lint-go` recipe while old tooling coexists. At retirement, `just lint` owns the Chameleon lint entrypoint. No permanent legacy recipe contract or additional checker wrapper |
| Go file budget: target 300, hard cap 330 | Use native golangci-lint revive `file-length-limit` with `max: 330`, `skip-comments: false`, `skip-blank-lines: false`. The owner allows 10% tolerance above the 300-line design target, so 301-330 needs no per-file waiver and 331 fails lint. Count physical source lines including comments/blanks rather than claiming logical LoC. Apply to hand-authored Go implementation and test files and maintained Go examples. Keep other authored code near 300 using its owning tools/review, this Go tolerance does not raise Markdown or other-language limits. Genuinely generated output, unchanged reference source and third-party data retain provenance-based exclusions. No fake generated marker, arbitrary file split, removed comments or compressed statements to pass |
| No magic numbers | Enable mnd for suspicious production numeric literals using its argument/assign/case/condition/operation/return checks. Upstream mnd unconditionally skips `_test.go` and self-evident 0/1 literals. Test numeric semantics therefore require review, not a fictional lint-coverage claim or a custom checker. Give policy limits, permission modes, protocol values and decision thresholds meaningful constants, typed values or owned configuration. Use existing standard-library/framework constants where they carry the meaning. Do not invent `zero`/`one` constants for self-evident iteration or replace independent test expectations with production constants |
| No magic strings | Enable goconst for repeated strings with `ignore-tests: false`. Include call-site literals via the supported `exclude-types: []` setting, not deprecated `ignore-calls`. Its default minimum-length/occurrence thresholds still miss single or short domain literals, which remain review-owned. Name behavior-driving literals such as command/flag names, vendor IDs, lock keys, schema versions and output status values at their owning boundary, even when a one-off literal escapes static detection. Human-facing prose and arbitrary fixture data are not automatically magic constants. Do not centralize unrelated equal text into a global constants package |
| SoC and inward imports | Use depguard to prevent domain imports of application/adapters/CLI/parsers and application imports of concrete adapters/Cobra. Keep configuration, invocation mapping, policy, orchestration, rendering and I/O owned separately. Domain/application values cross interfaces, not framework DTOs |
| SRP and meaningful extraction | Review each touched unit for one coherent reason to change and each interface for a real consumed boundary. Main/DI only wire. No catch-all common/utils packages, service locators, pass-through interfaces or splitting into helpers solely to lower a line/complexity score. Lint is a proxy for selected constraints, not proof of SRP or a complete magic-string detector |

The
[native revive settings](https://golangci-lint.run/docs/linters/configuration/#revive)
and
[rule source](https://github.com/revive-lint/revive/blob/813650e82ebbd1087e17a608aaccad6ac3972909/rule/file_length_limit.go)
confirm this rule and the inclusive boundary. Select a supported golangci-lint
pin bundling the rule, retain enable-default-rules when preserving the baseline
and verify actual file/test/example coverage in Slice 02. Do not copy a partial
config snippet over the full lint policy.

Reference verification used golangci-lint v2.15.0 and Valado's pinned
configuration. Pin a compatible supported version and verify its exact native
schema in Slice 02. Keep standard Go lint checks and explicitly choose revive
default-rule behavior, using enable-default-rules when retaining its baseline
checks rather than accidentally replacing them with only file-length-limit.
Depguard patterns must cover Go files directly in and nested below each layer
and use the actual module path, with test-role rules explicit. Do not add a
custom LoC scanner, architecture checker or test suite that reads lint YAML. A
one-off disposable lint probe must show that over-limit files, magic-literal
diagnostics and forbidden imports actually produce native diagnostics. Report
that as static-tool enforcement evidence, not product behavior testing.

The native Go rule already exists in golangci-lint through revive, no custom
file scanner is needed. Treat 300 as the design/refactoring target and 330 as
the blocking ceiling, not a reason to grow every file to 330. Keep cohesive
responsibility and inward dependencies when extracting code. This cap measures
physical file size, not executable statements, complexity or proof of SRP. Slice
02 must verify the pinned native rule with exact 330/331-line production and
test probes, plus a maintained example at its actual lint entrypoint. A 330-line
file passes the size rule, a 331-line file emits its diagnostic. Other linters
may still reject either fixture for independent reasons, isolate those when
proving this boundary. A trailing newline does not add a phantom line, a final
unterminated line counts and actual blank lines count. Verify those semantics at
the supported implementation pin, and preserve the default standard rules rather
than replacing the rule set.

Set `run.tests: true` explicitly. Revive/goconst and applicable depguard rules
cover authored tests. The native mnd test skip is an upstream limitation, not
permission to exclude tests from other rules. Do not add blanket `_test.go`
exclusions to our configuration, exclude whole packages or treat all
generated-looking source as generated. Preserve independently specified expected
literals in tests. Where the pinned native linter cannot distinguish those from
production policy, use the smallest documented linter-specific
fixture/expectation exemption rather than coupling the test to production
constants. Tests remain covered by size, applicable import boundaries and the
rest of lint. Every exception identifies exact linter/path or diagnostic,
reason, owner and scope. Enable nolintlint with require-specific,
require-explanation and no unused directives to enforce narrow documented
suppressions where truly needed. No broad nolint, config weakening, threshold
increase or boundary waiver. A genuine size/boundary exception needs explicit
owner acceptance before implementation continues. Generated-file exemptions
require a real generator/provenance and cannot exempt maintained example code
from its consumer lint.

Normal code PRs and full main validation must fail on these lint errors, without
continue-on-error. The already-approved metadata-only release PR path remains
policy-only and does not start Go lint/build/tests. Docs-only changes use
applicable static checks, not a gratuitous full Go suite. No per-slice fresh
tool install when the pinned environment already exists.

### Project Markdown and concise documentation

Slice 02 adds pinned rumdl with .rumdl.toml and direct just lint-markdown and
fmt-markdown recipes. Use the same version/config locally and in normal CI:
rumdl check and rumdl fmt --check own Markdown lint/format. Adapt Valado's
100-character MD013 width and deliberate code/table handling, not an assumption
that MD013 limits file length. Preserve generated CHANGELOG.md ownership under
release-please, excluded from rumdl rewriting and the authored-file cap.

Project-authored Markdown has a 300-physical-line maximum per file, including
README, AGENTS, CONTRIBUTING, skills/references, internal docs and published
RFCs. Count frontmatter, blanks and fences, CRLF as one terminator, and a final
newline without adding an extra line. Keep prose substantially smaller when
possible, split cohesively by task/ownership and preserve discoverability.
This project policy is independent of users' configurable harness
markdown.max_lines. A user's null opt-out never disables Chameleon's own
repository checks or the Go size gate.

Use a direct tracked-file enumeration and portable physical-line count in the
owning just recipe, shared by local/CI, not a second Markdown linter, new Python
runtime or experimental diagnostic-protocol integration merely to count lines.
Include every maintained .md/.mdx file in the repo, including hidden guidance.
Exclude only verified generated changelog/license reports, unmodified legal or
third-party texts, vendored fixtures and ignored build/tool state. Record exact
excluded paths with provenance/owner in docs/dev/QUALITY.md, no broad
docs/skills/ RFC exclusion or generated-looking shortcut. An authored-file
exception requires explicit owner approval rather than raising the global
threshold. Native rumdl and a disposable exact 300/301-line input show format
versus file-size enforcement separately. No tests inspect config/source shape.

README is a compact entrypoint modeled on Valado's approximately 100-line main
README, not a CLI manual or development runbook. Include purpose, available
installation, one working quick start, documentation/contribution/usage-skill
links and license/notice links. Use supplied Chameleon identity, not Valado's
branding. Move command matrices, setup details, architecture, credentials,
troubleshooting and release operations to linked owner docs. Advertise only
actually available release/formula behavior. Do not retain obsolete Agentic
catalogs or create a marketing application to replace them.

The RFC entrypoint and linked normative contracts are each <=300 lines. Keep
one plan file per slice and one progress record, move conditional detail to its
owned reference with task-based links. Do not copy the full RFC into AGENTS or
repeat a second editable policy in every slice.

### One macOS/Linux development setup entrypoint

Slice 02 owns scripts/setup.sh for contributors preparing a checkout, not
end-user CLI installation or CI provisioning. One explicit scripts/setup.sh
--install prepares the pinned tools required for the CLI's actual
build/test/lint gates on macOS/Linux amd64/arm64. The host needs only the
documented minimal bootstrap utilities: Bash, HTTPS download, archive extraction
and SHA-256 support. Missing Go, golangci-lint, rumdl, ShellCheck or just must
not require a series of separate manual installers. Matching external tools may
be reused, otherwise prepare pinned official native distributions under ignored
.tools/ with a checkout-local bin directory. Add other tools only when a real
maintained workflow consumes them, updating setup in that same slice. Website
Node/pnpm and release credentials/keys/account provisioning are not
prerequisites.

Use Valado's default/--check read-only offline mode, explicit --install,
compatible-state reuse, integrity verification and honest prerequisite/failure
reporting as references. Adapt its behavior, not its 725-line script or
unrelated Rust/Python/collector tool inventory. Valado currently requires
external Go/lint/ rumdl installation separately, Chameleon's single setup
entrypoint prepares its own required developer tools after the minimal host
preflight. Use Bash with ShellCheck-clean code, bounded by the independent
code-size/SRP policy.

Document the callable interface, pin ownership, supported hosts/architectures,
ignored state, network/writes, local tool resolution, update/removal and
recovery in docs/dev/LOCAL_QUALITY_SETUP.md, linked from CONTRIBUTING.md.
Recipes resolve .tools/bin explicitly, allowing .tools/bin/just after bootstrap
without editing shell startup/PATH or relying on a global just. Preserve the
existing just-based command surface and expose a setup recipe for
already-prepared callers, while the requested script also works before just is
installed. No second wrapper.

Before writes reject unsupported hosts/architectures, invalid options and
missing bootstrap prerequisites. Download only fixed official HTTPS assets and
verify reviewed per-platform digests before extraction/execution. No
curl-to-shell, sudo, global/user package replacement, automatic Homebrew/apt
installation, credential reads or personal harness/native config effects.
Default/--check never fetches or creates caches, use GOTOOLCHAIN=local for Go
probes. --install owns only .tools/ and private temporary download state,
reports partial progress and stops on failure without rollback or deleting
unknown/incompatible state. Repeated successful setup reuses verified matching
state. No general OS package manager or product self-updater is introduced.

Native macOS/Linux setup smoke must demonstrate an isolated clean checkout with
only documented prerequisites reaches real CLI build/lint/help, plus repeated
install and offline no-write check. Narrow controlled invocations prove
unsupported host/prerequisite refusal and corrupt-download preservation without
touching the host. Report unavailable native architecture evidence, do not call
a mocked uname value portability proof. CI retains pinned setup actions and its
own least-privileged environment, never calls this mutating local script or
receives new credentials because of it.

### Valuable-test admission and deduplication

Every added or materially changed test must identify all four: the observable
boundary, the protected behavior/consumer contract, a realistic defect that
would fail the assertion, and why this is the smallest layer that proves it.
Also identify an existing equivalent before adding another case. Capture this
briefly in the slice scenario/evidence map and handoff, not in mandatory
comments beside every test. Without those answers, do not add it. Remove or
replace a new/touched redundant test before completing the slice.

- Domain rules use focused unit/property cases. Use cases test public outcomes
  with narrow dependencies, not private call sequences. Real
  filesystem/vendor/serialization cooperation uses integration evidence.
  CLI/build/install needs a focused public smoke/journey for its own
  mapping/wiring contract, not all lower-layer rules repeated end to end.
- Reuse lower-layer evidence across wrappers, vendor/tier combinations and
  shared template components. Add an integration case only for a distinct
  composition risk. Cover happy, meaningful error and critical paths selected by
  the real change, not an exhaustive Cartesian matrix.
- The M1 scenario inventory covers the new harness contracts, not Agentic
  feature parity. Use the supplied config harness only as evidence for relevant
  behavior. Do not mechanically port its tests, old Agentic assertions or
  24-profile/starter matrices. Every supported portable resource and the
  OpenCode adapter need their own smallest consumer proof.
- Reject getter/setter tests, language/compiler guarantees, mock-call
  choreography, source/AST/config-field snapshots, schema mirroring, huge
  whole-tree goldens without a named artifact contract, and tests added for
  counts/coverage. Use actionlint, schemas and native linters for static
  configuration, not unit tests that inspect workflow/HCL/lint configuration
  source.
- Keep expected values independent from the implementation, fixtures small, and
  filesystem/network/time controlled where relevant. Check whether a plausible
  contract-breaking change would fail the assertion. Mutation is optional
  evidence only when uncertainty justifies it, not another mandatory framework.
- A test is not valuable merely because it fails. Its failure must indicate the
  named behavior regression. Passing coverage/line/branch totals are not
  acceptance. Do not lower existing meaningful coverage, weaken assertions or
  update goldens to hide a defect.
- Existing unrelated weak legacy tests remain out of scope unless relied on as
  the only evidence. Comments/docs/static-only changes get their owning static
  validation and an explicit behavioral-tests-not-applicable reason, not
  manufactured tests.

### Continuous refactoring during every slice

Consider bounded refactoring after understanding the touched boundary, before a
behavior change when preparation helps, and after a coherent change passes
focused checks before handoff. Do not restart the loop after each edit or invent
cleanup to prove that a checkpoint occurred.

1. Name a concrete obstacle in the touched code and its effect on the current
   change, such as mixed policy/I/O, duplicated owned policy or a blurred
   responsibility.
2. Bound its owner, callers, contracts and side effects within the current
   slice. Select the smallest cohesive transformation. Choose tidy first, tidy
   after, defer or no change. No change is a valid checkpoint result.
3. Establish passing deterministic preservation evidence for the affected
   behavior before structural edits. Reuse an existing result only while its
   inputs are unchanged. Weak, flaky or failing evidence is not a baseline. Add
   characterization only if it passes the test-admission gate, otherwise
   reduce/defer the refactor.
4. Take one behavior-preserving structural step with its diff distinguishable
   from the feature/fix. Preserve exits, outputs, state transitions and
   side-effect order. Re-run the affected checks and inspect the diff before
   considering another step.
5. Stop on unexplained failures. Correct or back out only this refactor while
   preserving other work. Do not stack cleanup on failing code, suppress
   warnings, weaken assertions or alter expected behavior to make it pass.
6. Defer a refactor that changes public/persisted contracts, crosses ownership,
   needs broad callers/migrations, materially widens review or lacks evidence.
   If it is required for the authorized outcome, return that precise scope
   decision to the owner before continuing. Otherwise record the material
   follow-up without blocking completed in-scope work.

Skill-management work and final acceptance are not the first opportunity
for refactoring. Agentic compatibility is withdrawn, but Chameleon must preserve
user-owned config and the contracts selected for each structural change. New
abstractions need real owners/consumers, and every transformation stays inside
existing compatibility, filesystem, release and external-authority boundaries.
Terminal audit approval is not reopened for optional cleanup.

### Delegation and completion evidence

Before delegating a slice, include this gate reference, the concrete touched
boundary, selected behavior scenarios, validation commands and refactoring stop
conditions in the standard packet. Workers cannot silently waive the gate or
defer all design work until the final slice.

Before marking a slice complete, record four concise items in its scratchpad
evidence: lint/static result and any approved scoped exception, the admitted
scenario/evidence map including why new tests add distinct value, the refactor
checkpoint decision and its preservation checks (or a brief no-candidate/defer
reason), and the exact diff/review verdict. Reviewers enforce missing relevant
evidence and concrete quality violations within the current diff, not unrelated
style cleanup. Missing relevant gate evidence blocks completion, rather than
passing on a promise to tidy later.

For this RFC/docs-only slice, lint execution and code-refactor behavior checks
are not applicable because no code changes. Static document checks and review of
the planned enforceable gates are the evidence. This distinction prevents a
quality policy from creating redundant work.
