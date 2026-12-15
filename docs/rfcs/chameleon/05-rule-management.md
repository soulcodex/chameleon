# Slice 05: Manage rule sources and reconcile their registration

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 04, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Rule add/delete/sync owns its Markdown source, manifest membership and derived
local routing inside the single manifest-owned rule container. --path changes
only nested directories, never the container or Markdown filename.

## Affected surfaces and ordered work

1. Implement domain/guidance and application/rule with Cobra input mapping.
   Use `chameleon rules add <name> [--path=<dotted-nesting>]` with optional
   `--format markdown`.
   Read only chameleon.yaml locations.rules.folder for the container,
   default rules. Positional name is the leaf stem, --path is directory-only
   nesting. anti-slop -> rules/anti-slop.md, go --path=ddd -> rules/ddd/go.md.
   With container guidance, go --path=ddd -> guidance/ddd/go.md. One shared
   resolver serves add/delete/sync/check/router/rendering. Reject invalid
   names/nesting/container, collisions and non-Markdown formats before writes.
   Rule membership is container-relative anti-slop.md or ddd/go.md, no repeated
   prefix, rules.roots list, CLI/env override or competing root config.
2. Add creates an OKF Guidance draft with documented description/applicability
   placeholders, manifest membership and no invented substantive policy. Active
   routing requires meaningful body/description/when/unless metadata. Empty
   unless may explicitly mean no exclusions. Drafts are reported, not exported.
3. `rules delete <name> [--path=<dotted-nesting>]` uses the same container
   and requires exactly one registered selected source. Remove it and its
   membership, refresh router through the shared plan and never remove parent
   directories, unrelated rules or installed native copies implicitly.
4. Sync scans only the configured container, or the directory subtree selected
   by --path, and its relative memberships. Register well-formed sources and
   prune selected missing membership only after an otherwise valid scan. Never
   scan/adopt a root-level anti-slop.md, old container or sibling resource.
   Invalid/ambiguous/plain Markdown blocks selected reconciliation, no partial
   adoption or automatic frontmatter conversion. A changed container setting
   never physically moves/copies/deletes sources or rewrites relative entries.
5. Source frontmatter/body owns its metadata. Preserve unfamiliar fields and
   unknown OKF types. Unknown lifecycle statuses are reported/excluded, not
   coerced to active. Extend the existing check engine for membership/routing.

Open the real container as its own confined filesystem root, not merely the
harness root. Reject container symlinks/non-directories and child links that
escape to another harness directory or outside the harness. Reuse shared final-
symlink refusal and preflight/fail-fast semantics. This is path policy for the
current boundary, not a second filesystem/check engine. Existing outside files
are preserved, no relocation/compatibility command is added.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Container and nesting contract | Focused resolver cases for default/custom container and leaf/no nesting/deep nesting, plus one actual CLI journey proving only the contained file and relative membership, repeat conflict preserves state |
| One root SoT | Changing the manifest folder updates shared check/router/render resolution without another edited root field. Missing sources fail, no old-folder fallback, auto-move or prefixed entry duplication |
| Container confinement | Real symlink to a sibling harness directory and traversal cases refuse access/mutation, inside/outside sentinels and root-level anti-slop remain untouched |
| Existing conflict | Add/delete error leaves entire proposed change untouched, no overwrite/adoption |
| External edit and sync | Existing valid source becomes/refines membership and router once, repeat sync is unchanged |
| Narrow reconciliation | Missing selected registration is pruned, invalid/plain/unrelated Markdown remains untouched |
| Correct lazy state | Draft/deprecated/unknown-status rules are not active. Active metadata reaches router without inlining bodies |

## Checks, risks and recovery

Reuse counting/frontmatter/write-plan evidence. Add only rule policy and the
composition case that could miswire it. Run owning Go/static checks and current
command references. No old Agentic fragment/index behavior or native activation.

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
