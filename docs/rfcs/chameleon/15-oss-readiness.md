# Slice 15: Complete Valado-style OSS attribution and contributor readiness

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 14 and the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design:
  [RFC 0001](references/distribution-oss.md#oss-readiness-and-license-policy).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Apache-2.0 for new Chameleon code and accurate contribution/attribution
artifacts, with the actual Valado OSS/release-license approach adapted to this
CLI. No invented generic community-health gate or weakening of existing
Chameleon CI.

## Verified baseline and affected surfaces

Valado main a2b312a38a786a9574ddc7dfc5462e9c79bad13a has LICENSE, NOTICE,
THIRD_PARTY_NOTICES.md, CONTRIBUTING.md and README license links. It packages
per-target dependency licenses and digest-verified Go LICENSE/PATENTS, while
normal native validation lives separately. It has no SECURITY/conduct/support
policy, issue/PR template, CODEOWNERS, Dependabot or dedicated scanner workflow.
Chameleon's current source was MIT, not Apache. Source/release owners must not
copy Valado branding/copyright/dependency inventory or erase prior MIT notices.

## Ordered work

1. Reconcile LICENSE/NOTICE/THIRD_PARTY_NOTICES.md/CONTRIBUTING.md and README
   against actual new source. Slice 02 introduces the selected Apache policy and
   contribution entrypoint early, this slice completes the release-ready set.
   Identify retained MIT/third-party material and carry its required notices.
   Historical licenses remain historical, no claim of retroactive relicensing.
2. Adapt Valado's contribution approach: small one-purpose PRs, contributor
   understanding/responsibility for AI-assisted changes, concrete validation
   evidence and actual Go/CLI/schema commands. No new CLA/DCO/support-response
   promise or source-dependent claim copied from Valado.
3. Follow the owner's Valado-surface-only choice. Deliberately retire obsolete
   Agentic-only SECURITY, PR template, CODEOWNERS, Dependabot and contribution
   duplicates during Slice 13/this reconciliation. No new
   conduct/support/funding policies, issue forms, vulnerability service or
   dependency-bot requirement. A separately required code/release control is not
   removed by this choice.
4. Identify the actual per-target linked module closure and Go texts for the
   release bundle. Keep source attribution, linked dependency licenses and
   development/build tools distinct. Plan pinned go-licenses as a release-only
   generator, not a shipped CLI dependency or a custom license classifier.
5. Supply Slice 16's concrete GoReleaser mappings/verifier inputs: each archive
   includes project LICENSE/NOTICE/THIRD_PARTY_NOTICES, generated dependency
   license/NOTICE/patent files and digest-verified Go LICENSE/PATENTS. Follow
   Valado's pinned upstream-text staging/verification, not a blind copy of its
   notice table or an assumption SDK files are identical across versions.
6. Use direct generator/config commands for fixed operations. A staging helper
   is justified only for the real source/path/digest verification boundary,
   owned by release compliance, when direct GoReleaser mappings cannot express
   it. No unrelated tracked automation, custom license checker or source-shape
   tests.
7. Verify README/docs claims at exact source state. Keep README compact like the
   local Valado reference and all authored Markdown within 300 lines using the
   Slice 02 gates. Contributor setup must use the actual single scripts/setup.sh
   entrypoint with linked detailed instructions. License/badges/commands must
   match actual artifacts/checks. Releases/Homebrew remain unavailable claims
   until Slice 18's evidence. Public-site redesign/activation stays with docs.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| License/attribution | Maintainer review of new Apache scope and retained MIT/third-party inventory, accurate project/source links and no borrowed Valado name/terms |
| Contributor workflow | Isolated scripts/setup.sh --install/--check and documented real build/lint commands work on macOS/Linux, with narrow prerequisites, no obsolete catalog requirements or invented support commitment |
| Complete target closure | Native go-licenses generation for linked target modules, independent of development-tool dependencies |
| Release handoff | Concrete archive manifest and expected Go-text digests supplied to Slice 16, with missing/modified notice rejection scenarios selected |
| Honest OSS surface | Static route/reference review and current source show only owner-selected artifacts, no imaginary scans/templates or weakened required validation |

## Checks, risks and recovery

Use rumdl, owning Go/Actions/GoReleaser validators and actual generated license
reports/archive evidence at the release boundary. Carry Valado native checks
only for languages actually maintained: ShellCheck for shell, Ruff/Pyright and
its pinned Python line-size tool for Python release helpers, and the separately
owned docs app checks for website source. Do not invent empty language suites.
Static success is not legal approval or live repository-setting evidence. Do not
copy upstream organizer source without a granted license. Root license changes
are authorized only by this accepted owner policy during later implementation,
not by planning writes. Repository metadata/private-reporting/settings changes
require separate authority.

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
