# Slice 18: Activate the first verified release and unattended stable Homebrew publishing

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 17 and locally integrated Accepted Slice 00. Source
  preparation joins the local rollup, live activation additionally requires the
  final migration PR merged to main, exact-main validation and separate
  external-write authority.
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

With explicit release authority, publish the verified first Chameleon release
and complete mandatory stable Homebrew distribution through a trusted formula
PR lane with automatic squash merge, matching the inspected local Valado main
flow. Local preparation can finish while activation is blocked. Reference is
/Users/soulcodex/Code/Personal/.worktrees/valado/main at
a41976d5809ac41a4e0effcdcf67abbf7885cd1e, particularly
.github/workflows/homebrew-tap.yml and its homebrew_release/homebrew_pr helpers.
Do not confuse this locally available source with a remotely activated workflow.

## Source-ready versus live activation

Before the final migration PR, this slice implements/checks only its source,
controlled formula/release fixtures, validators and inactive activation gate in
its own local branch/worktree. That source is integrated into the rollup so the
single migration PR contains the complete implementation. Use the owning
static tools and deterministic admission/receipt cases, no real PR/release/
credential/native effect as a prerequisite for source readiness.

After the migration PR is merged and full actual-main validation passes,
separately authorize live steps below. Bind evidence/artifacts to the actual
merged main SHA and verified tag, not a local slice or pre-rebase bundle. Mark
release/Homebrew/current-head canary/published-skill cases pending until they
actually run. An accepted code PR alone never means this slice or M1 release
activation is complete. Final source PR readiness does not require that future
release already exist, keeping this dependency acyclic.

## Affected surfaces and ordered work

1. As source preparation only, prepare .github/workflows/homebrew-tap.yml,
   bounded formula rendering/verification and the release runbook. Install
   project/dependency attribution files with the formula as in the verified
   Valado approach, not the executable alone. The tap change is
   Formula/chameleon.rb in soulcodex/homebrew-tap with initial README
   install/upgrade/uninstall references. Use a separate verified tap worktree
   and separately authorized publication. Routine releases change only the
   formula.
2. After the migration main merge and separate activation authority, reverify
   live renamed repository/App installation/bot identity, effective
   rulesets, Actions events/check identity, merge policy, signing ownership,
   release environments/immutability and tap permissions. Confirm this lane is
   a normal main-targeting PR, not a stack/merge queue unsupported by the direct
   merge endpoint. Incompatible queue/policy settings block activation rather
   than triggering a silent alternate publisher. Previous Agentic App
   IDs/ruleset snapshots are evidence leads, not proof of current authorization.
3. Preserve the owner-selected unattended tap-PR requirement: ordinary PRs need
   one review, trusted release Apps use an existing explicitly authorized
   pull_request-only bypass as the merging actor, only owner direct pushes.
   Never introduce a second-bot approval or new human-review gate, always
   bypass, direct App push or credential reuse. If current settings cannot
   support the accepted lane, stop activation for the owner, not a silent
   fallback.
4. With separate authority, run the current-head metadata-PR canary and assert
   heavy jobs do not execute. Exercise native artifact/installer evidence and
   draft verification. Publish stable v0.1.0 only after complete M1 acceptance
   evidence from every required preceding slice, including Slices 03-17. No
   website/Cloudflare cutover prerequisite.
5. Consume that verified published tag/assets/checksums. Exclude draft,
   prerelease, failed and superseded releases. Follow Valado's open-PR-and-
   automatic-merge flow: deterministic chameleon release branch, create/reuse
   exactly one same-tap main-targeting App-owned formula PR, capture all changed
   paths/head/base/author and compare candidate formula bytes against fresh tap
   main and the current stable source. Unexpected paths, identity, branches,
   closed-unmerged PRs or stale releases conflict, no blind adoption/force push.
   After admission, automatically call the pull-request merge API with
   merge_method=squash and sha=the admitted head, through the verified App's
   PR-only bypass. Validate merged=true/commit ID, then re-read the PR and
   exact squash-commit formula bytes. No human/second-bot gate, direct main push
   or dependency on deferred native auto-merge. Keep one-formula Chameleon
   scope, not Valado's TypeScript companion family or secrets. Preserve exact
   version/platform/checksum identity, idempotency and no downgrade.
6. Verify native brew installation/test and version, plus actual merged formula.
   First release has no previous stable to upgrade from. Record upgrade evidence
   honestly when a second stable exists. A formula PR left open is incomplete.
7. After main/schema merge and release publication, verify actual raw GitHub
   schema URLs/ref closure match the released source and generated YAML hints.
   This is schema availability evidence, never offline CLI schema fetching.
   Verify the normal skill install path against the exact
   published tag contains skills/chameleon-usage/SKILL.md and its references.
   Use an isolated harness with no native apply or real MCPs. Record this as
   post-release distribution evidence, not a prerequisite for Slice 14
   authoring.
8. Retry failed tap publication from the retained release, not by republishing
   the CLI or changing tags/assets. Surface mandatory Homebrew failure clearly
   and refuse to overwrite a newer formula.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Authorized current release | Exact source/main run/tag/draft/bundle/published IDs and native checks, no mutable-main or reconstructed bundle |
| Current-head PR gate | Authorized Actions run shows policy-only validate on metadata PR and real failures blocking ordinary PRs |
| Stable tap lane | Merged trusted formula PR updates only intended paths with matching artifact URLs/checksums, no added human/second-bot gate |
| PR automatic merge/readback | Controlled admission rejects altered identity/path/formula/head and stale stable versions. REST merge binds expected SHA, receipt and fresh PR/squash-formula readback match the admitted candidate |
| Native distribution | brew style/audit/test/install and chameleon version for supported native targets, explicit unavailable upgrade case |
| Published usage skill | Normal installation from the actual published tag retains metadata/references and matches the release source, with no native activation |
| Retry and exclusions | Prerelease/draft ignored, repeated stable update idempotent and older version cannot downgrade newer formula |

## Checks, risks and recovery

Run owning GoReleaser/Actions/formula validators and controlled behavior checks
before activation. Actual publication requires owner authority and fresh live
readbacks. Published assets/tags are immutable. Failed tap work remains visibly
incomplete and can be retried alone. No App/credential/ruleset/DNS/Cloudflare
change or website deployment is authorized by this plan.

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
