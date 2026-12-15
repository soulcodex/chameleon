# Slice 12: Apply and reconcile explicitly owned OpenCode output

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 11, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Explicit --apply registers a validated global native view while preserving
unrelated configuration and refusing conflicts or user-edited owned output.

## Affected surfaces and ordered work

1. Resolve one current-user global config root, documented XDG default or
   explicit --config-dir. Create opencode.jsonc only for a new target on apply.
   Both json/jsonc present is an ambiguity error. Existing native global AGENTS
   is not replaced. Do not traverse arbitrary projects/system/MDM settings.
2. Define private ignored receipts under manifest locations.state.folder,
   default .chameleon, keyed by source/target identity:
   owned native paths, selected skills profile, instruction-array entry,
   agent/skill IDs, MCP JSON paths
   and prior digests. No secret values/full native config in durable receipts.
   Copy outputs, never link installed consumers to mutable staging.
3. Preflight every target file/key, complete native config merge and Markdown
   budget. Unmanaged collisions or drift fail before writes. Preserve JSONC
   comments/unowned entries. Use one owned local instruction entry, precise
   native agent/skill paths and complete owned MCP server objects.
4. Commit through the shared bounded filesystem mechanism with separate source
   and native root handles. Remove only previously owned stale unchanged output
   during explicit apply, including deleted sources or disabled MCP state.
   Profile switching removes only unchanged previously owned old-profile skills,
   never unrelated target files. Disabling is a config edit, not runtime
   termination or token revocation. Import is not implicit native adoption.
5. Extend check/doctor to compare the selected root/receipt read-only, report
   missing/modified output and selected-root collisions. Higher-precedence
   settings elsewhere can shadow it, so do not claim final effective policy.
   Warn before apply that OpenCode may reload enabled MCPs automatically.

A changed state container is not native ownership evidence. Use the shared state
resolver without scanning/copying old receipts. Missing receipts preserve
unknown native targets and require explicit reconciliation, not
adoption/deletion.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Preservation/repeat | Real JSONC apply keeps unrelated values/comments/files and second apply is unchanged |
| Collision/drift | Existing unmanaged agent/skill/MCP or modified prior output blocks the entire native plan |
| Deletion/disable | Only receipt-owned stale output is removed or updated, unrelated config remains |
| I/O failure/changed base | Shared fail-fast evidence plus one cross-root apply composition test. Report source/native committed prefixes separately, stop remaining writes and never auto-restore or persist secret-bearing preimages |
| Offline selected check | Drift report leaves target/source unchanged and never invokes OpenCode or a server |

## Checks, risks and recovery

Focused JSONC reconciliation and actual-directory apply integration, Go quality
and reference checks. Use synthetic configs with redaction sentinels. Source
move/target change requires a fresh render/apply, not blind receipt adoption.
No --force/adopt escape hatch, runtime supervision, project deployment or native
permission escalation. Unknown ownership stops recovery for operator review.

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
