# Slice 06: Manage canonical agents with unique IDs

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 05, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Portable agents have one canonical id in Markdown, path-based OKF identity and
strict duplicate detection, without hardcoded roles or native model policy.

## Affected surfaces and ordered work

1. Add domain/agent and application/agent handlers, parser mapping and check
   contributions. Use the portable lower-case ID grammar shared with MCP IDs,
   documented before implementation. Agent id lives in the frontmatter only,
   manifest membership records its path, not an independently editable ID copy.
2. agent add <id> creates `<agents-container>/<id>.md`, default agents/<id>.md,
   with type Agent, id and draft metadata. Read only manifest
   locations.agents.folder and register the container-relative leaf path.
   No agents.root or prefixed membership mirror.
   Do not inject a model, permission allow, system role content or five-role
   list.
3. agent sync reads only the configured real agents container plus relative
   registrations through the shared resolver. Reject sibling/outside symlink
   escapes, use the same confinement policy as rules. Validate IDs
   across managed scope even when filenames differ, and registers valid paths. A
   filename need not equal id for existing sources. Duplicate IDs error and no
   lossy name normalization is allowed. Missing membership reconciliation uses
   the same selected-scope rule as guidance, not a second implementation.
4. agent delete <id> removes exactly the selected registered source and its
   membership with one write plan. Native deletion occurs only on later apply.
   Draft/deprecated agents are not native active output. Active agents need a
   meaningful description/body before export.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Configured agent container | A nondefault locations.agents.folder changes add/sync/check/native input resolution through one resolver, with relative membership, unchanged id and no scan/fallback/move of old sources |
| Unique custom role | Add/sync accepts a role outside the owner's current five and records path/id correctly |
| Duplicate or absent ID | Files with duplicate IDs under different names, missing IDs or unsafe IDs error before any write |
| Stable source ownership | Existing unfamiliar metadata/body remains intact and no native model/permission fields leak into the canonical contract |
| Delete identity | Selected id deletes only its registered source/membership and leaves other agents/native config untouched |

## Checks, risks and recovery

Focused ID/agent policy and one real parser/manifest composition, native Go
quality checks and references. Reuse shared mutation/line-count tests rather
than replaying every failure. The literal id is a Chameleon extension, not an
OKF standard requirement. Stop if a requested native field would widen core.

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
