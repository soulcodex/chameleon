# Slice 08: Define scopes, skill declarations and one resolution lock

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 07, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

chameleon.yaml owns skills intent and scope/profile definitions. One generated
chameleon.skills.lock.json resolves every scope reproducibly. It is not another
authoring manifest, and there is no per-scope lock or extra index artifact.

## Affected surfaces and ordered work

1. Extend schemas/chameleon.schema.json, add the embedded skills-lock schema,
   domain/skill scope/profile/source/identity values and application skill/lock
   handlers. Scopes are user-defined, not a shared/work/personal whitelist.
   Profile composition belongs only to skills, not retired Agentic app profiles.
2. Implement scope add/delete/list and skill-profile add/delete/list. Referenced
   scopes cannot be deleted. Profiles list explicit scopes, with no silent
   ordering-based override. Duplicated exported IDs in a selected profile error,
   while disjoint scopes may contain distinct versions of the same skill ID.
3. Add declared local skills under a selected scope, preserving full SKILL.md
   metadata/resources. Canonical identity is the explicit scoped entry ID and
   source path. Validate meaningful name/description, contained resource paths,
   declared Markdown policy and duplicate scoped identities without execution.
4. Generate the single JSON lock deterministically, lock schema version 1. Each
   scope/id entry records declaration digest, sanitized source/path/selector,
   resolved immutable Git revision for remote skills, destination and content
   SHA-256. Hash content/path/executable-mode with a documented stable encoding.
   Do not add timestamps, machine paths or credentials to lock identity.
5. Missing/stale/malformed lock or payload drift is an offline check/doctor
   finding. Empty init produces an empty lock. skill lock refreshes validated
   local-source entries only, preserving remote resolutions. Never bless changed
   remote bytes or infer an upstream revision from old organizer metadata.
6. Define install receipts as ignored ownership metadata, not resolution intent
   or a second lock. Local authors can explicitly re-lock their edits. Managed
   remote edits block update/sync until resolved, never overwritten or
   auto-rebased.

locations.skills.folder is the sole category-root setting. Scope paths are
relative to it, local source/destination paths relative to their named scope.
One shared resolver and actual scope confinement serve acquisition/organization/
check/native composition. No copied skills/ prefix or competing container
setting in the generated lock. Remote skill_path remains an upstream repository
path. Changing the container never moves sources, imports metadata or re-locks
content.

locations.skills owns folder/scopes/profiles/entries/default_profile together.
There is no second top-level skills registry. Keep local/lock path bases scope-
relative and upstream skill_path repository-relative, independent of the
manifest api_version and lock schema version. Init writes actual shared/default
intent.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Custom skill container | Configured container plus relative scopes/sources/lock destinations resolves one source tree, no duplicated prefix or old-folder fallback, remote repository paths remain untouched |
| Generic scopes | Shared/work/personal plus a custom scope use the same domain path. Missing scope and referenced-scope deletion fail before writes |
| One deterministic lock | Actual manifest/lock cooperation produces one sorted lock across scopes, stable on repeat and independent of scope command ordering |
| Drift and identity | Missing/stale lock, changed source selector, wrong commit/hash and duplicate scope/id are diagnosed offline |
| Local re-lock | Explicit local lock refresh records intentional local edits but cannot bless a modified remote installation |
| Resource integrity | Unknown frontmatter and full resource layout/modes remain, unsafe paths fail and no script runs |

## Checks, risks and recovery

Native schemas and focused domain/real manifest-lock tests, Go quality and
same-change references. Reuse shared YAML/count/path checks, not schema-keyword
or source-shape suites. No network is needed for local lock/check. No downloads,
Node bridge, native activation or blind legacy-state takeover. Single-file
lock replacement is atomic, the multi-file operation remains fail-fast with
explicit partial-result reporting, not rollback.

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
