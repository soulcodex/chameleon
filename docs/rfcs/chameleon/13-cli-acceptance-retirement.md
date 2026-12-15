# Slice 13: Prove the M1 workflow and retire the Agentic implementation

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 12, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

One coherent Chameleon command surface works outside its source repository, and
the retired Agentic library/tooling no longer defines this product or CI.

## Affected surfaces and ordered work

1. Complete help/errors/text/JSON across init/rules/agent/MCP/skill/sync/check
   and doctor. Freeze positional requirements, dry-run propagation, stable
   diagnostic codes/order/exit semantics and no secret-bearing raw diagnostics.
   Do not add old aliases/importers or a second diagnostic engine.
2. Run one small personal-harness journey: init, add/edit active rule/agent,
   install a remote skill and import a local skill across shared/work/personal,
   advance an upstream revision, check/update/reproduce from the one lock,
   compose isolated profiles, register disabled MCP, check/sync and explicit
   native apply, detect drift and reconcile a source change. Use fake user
   directories, not the owner's harness. This proves CLI wiring, not all domain
   edge cases.
3. Remove tracked retired bin/agentic, composition/profile/vendor/content/index
   distribution and obsolete schema/tooling/installer references using Slice
   01's direct-consumer inventory. Preserve unrelated user work and useful
   internal architecture/release docs. Do not copy the owner's private prompts
   as defaults.
4. Retire only the owner-selected obsolete Agentic community/automation surface
   in coordination with OSS Slice 15. Do not remove independent required release
   or native Go checks merely because Valado lacks their equivalent.
   Update repository AGENTS/README/current command docs/justfile for the new Go
   product. Direct just lint/test own Chameleon. Remove obsolete index/kcov/Bash
   CI dependencies only when their owners are gone. No 24-profile parity suite.
   Public Starlight work/Pages retirement remains the separate docs stream, not
   this cleanup. Coordinate required references in the same change.
5. Record the scenario-to-evidence map and dependency/license inventory, with
   bounded refactoring evidence from each touched boundary. Close actual M1
   regressions only, not optional unrelated cleanup.

Keep the final README at a compact entrypoint comparable to Valado's 100-line
README, within the project 300-line cap. Show purpose, actually available
installation, one canonical harness journey and docs/contribution/license links.
Link detailed CLI/setup/architecture/diagnostics and the forthcoming usage skill
rather than copying their manuals. Keep install/Homebrew availability honest
until Slice 18, no retired library catalogs. Reconcile just lint so it includes
pinned rumdl lint/format and the repository Markdown cap alongside Go/shell
gates. Preserve scripts/setup.sh and its actual tool-resolution/development
commands when retiring legacy tooling, one-script setup is a new product
workflow.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Complete public workflow | Built executable runs the selected fake-home journey outside the repo with no Node/Bash/jq/yq/Go runtime dependency |
| Safe CLI errors | One invalid invocation, policy finding and incomplete I/O case prove exit/stream mapping and redaction, reusing lower-layer evidence |
| No old product owner | Static direct-reference/entrypoint scan shows no active curated-library/profile/vendor/index owner or stale Agentic module/install URLs |
| Quality retained | Native lint, smallest focused tests and same-change references pass after retirement. No fake generated markers/exclusions |

## Checks, risks and recovery

Run normal Go build/vet/lint/tests and the one focused CLI workflow. Race checks
only for introduced concurrency. Run just test on remaining owning tooling when
required by current instructions, do not preserve a deleted legacy test runner
for count/coverage optics. Review tracked deletions against the inventory, never
blanket-remove docs/ or coordination-checkout files. No release/native-user
activation or website deployment is authorized.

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
