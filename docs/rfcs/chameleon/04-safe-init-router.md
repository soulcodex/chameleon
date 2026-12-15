# Slice 04: Initialize a harness and maintain lazy routing safely

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 03, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Initialize a harness and maintain lazy routing through one bounded mutation
mechanism, preserving user content and manifest budgets. Follow
[authoring safety](references/authoring-safety.md) and
[manifest/scaffold](references/manifest.md).

## Affected surfaces and ordered work

1. Implement application change plans and root-confined filesystem commits.
   Snapshot/preflight all owned changes, acquire supported nonblocking directory
   locks and stop before content writes on unsupported/failed locking. Create
   absent roots exclusively only after valid preflight. Per-file replacement
   does not promise multi-file/crash atomicity, fail fast with partial results.
2. Implement init [path], --omit-router-file and --dry-run. Never overwrite an
   existing manifest. Emit api_version, nested locations defaults/empty entries,
   root markdown.max_lines300, shared/default skill intent and one empty lock.
   Create needed real directories only. Preserve the selected state-folder
   ignore entry and user .gitignore content.
3. Generated YAML carries a version-pinned raw schema header derived from
   VERSION/build metadata. No main/latest fallback or independently editable
   schema version. Unconfigured dev YAML generation fails before writes, while
   help/check stay available. Preserve existing modelines/comments on updates.
4. Render active rule path/description/when/unless through the shared location
   resolver into ROUTER.md. Add one marked AGENTS reference, or create a minimal
   missing AGENTS. Preserve outside-section bytes/line endings. Do not invent a
   personal system prompt or eagerly inline rule bodies.
5. Inline mode persists router.mode and embeds that same table. Repeats/mode
   switches never duplicate it. Remove old ROUTER only with unchanged ownership.
   Preflight complete files/budgets/markers/destinations, null waives no other
   validation. Dry-run creates no staging, locks, receipts or directories.

## Acceptance and evidence

| Contract | Smallest useful evidence |
| --- | --- |
| Existing/missing AGENTS | Real-filesystem init preserves outside-section bytes or creates only the documented minimal file |
| Schema/source identity | Real init/check and isolated editor consumer use the versioned schema/source, comments and header survive normal updates |
| File/inline/repeat | Focused renderer plus one filesystem switch journey establishes correct lazy paths and one section |
| Preflight refusal | Malformed markers/unmanaged output/contained-link escape or over-budget content leaves entire tree unchanged, explicit null only relaxes budgets |
| Partial failure | Injected later-write failure reports committed/failed/remaining, stops further writes and never restores stale preimages |

## Checks, risks and recovery

Use actual renderer/filesystem integration and owning Go/Markdown/schema checks.
Reuse shared commit/count/containment evidence, no per-CRUD repetition or full
suite for prose-only updates. No native apply, process/network probe, broad
cleanup or blind recovery. Changed/unknown source requires an operator decision.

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
