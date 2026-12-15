# Slice 10: Organize scoped skills and compose isolated native-ready profiles

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 09, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

The full skill lifecycle produces organized source trees and flat selected
profile output reproducibly, without leaking work/personal skills or refreshing
upstream versions during sync.

## Affected surfaces and ordered work

1. Implement skill list/inspect/enable/disable/move plus skill sync and profile
   composition application paths. The selected lifecycle parity inventory in
   the RFC is normative, not a promise to reproduce telemetry/service/analysis.
2. Keep scope directory organization and selected installation folder paths
   explicit. Moving an unchanged managed skill between scopes updates manifest,
   the same lock entry identity and owned paths together. Scope deletion stays
   blocked while referenced. No collision/ID loss through flattening.
3. Build work=shared+work and personal=shared+personal through generic manifest
   definitions. Reject duplicate selected output IDs before any write, even if
   an ordering override would be convenient. A disabled skill stays installed
   and locked but is omitted from composition/native rendering.
4. Ordinary skill sync and global sync are offline and lock-preserving. Verify
   installed content, apply selected organization/metadata/output transforms
   deterministically and stage the flat profile. No implicit latest,
   acquisition, source metadata rewrite or lock regeneration. Missing pinned
   payload asks for explicit skill install --locked. The lock hashes canonical
   upstream bytes, never an adapter-sanitized runtime copy.
5. Global sync --profile selects one declared skills profile, with init's
   default=[shared] when absent. --apply is still a separate native effect. Only
   one skill profile is active in one selected OpenCode root at a time. Changing
   a profile removes only previously owned stale native skills at apply, never
   other users' output. No second shared ~/.agents target is required in M1.
6. Use original portable metadata/resources as canonical input. Native-specific
   normalization is adapter-owned and must be reported, not written upstream.
   Existing unmanaged native files or legacy organizer symlinks remain conflicts
   until explicit operator reconciliation, not silent takeover or recursive
   delete.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Full composition | Actual source/lock trees create work and personal flat views with shared in both and no cross-profile leakage |
| Collision and move | Duplicate selected IDs fail before writes. An explicit managed scope move preserves content/provenance and updates the same one-lock state |
| Disable and sync | Disabled entry stays installed/locked but disappears from selected output, with no network or new revision |
| Reproducible sync | Repeat sync is unchanged, old lock stays pinned after an upstream change, missing payload/drift fails without hidden update |
| Native boundary | Staging leaves live config untouched, profile switch uses explicit apply and only owned stale paths are removed |

## Checks, risks and recovery

Focused scope/profile policy plus one real flat-layout composition and native
handoff integration. Reuse acquisition/lock/core-path evidence, not all skill
policy through a second CLI matrix. Go quality and same-change references apply.
No services/watch, self-update, telemetry, AI overlap/security scanner
execution, Node bridge or implicit background maintenance. No
public-site/release activation.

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
