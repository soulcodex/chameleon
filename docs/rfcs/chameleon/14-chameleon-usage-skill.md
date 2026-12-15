# Slice 14: Provide portable Chameleon CLI usage guidance

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 13 and the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design:
  [RFC 0001](references/distribution-oss.md#first-party-chameleon-usage-skill).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Provide skills/chameleon-usage/SKILL.md so an agent can help a person safely
manage their own harness through the actual Chameleon CLI. Supporting references
are included only when a cohesive conditional workflow needs them. This is one
first-party product-usage skill, not a revival of the curated Agentic library.

## Affected surfaces and ordered work

1. Author skills/chameleon-usage/SKILL.md with portable name/description and
   applicable repository-required metadata. Declare actual support files under
   resources when present. Keep the entrypoint focused and within the default
   300-line Markdown budget. No agents/openai.yaml, vendor wrapper or executable
   helper is needed. Use original Apache-2.0 Chameleon guidance, no private
   harness prompts or copied organizer material.
2. Define task triggers: use when creating/checking/maintaining a personal
   harness or managing rules/agents/MCPs/skills through Chameleon. Do not treat
   it as authority to implement Chameleon itself, redesign the RFC, edit native
   files directly or perform releases/cloud/account/Git operations.
3. Begin with CLI version/help and explicit harness-root/manifest discovery.
   Inspect current state, choose the smallest appropriate command, preview
   changes when supported, obtain authority for the intended effect, execute
   only that effect and validate/report the actual result. Never invent flags,
   output or claims about a version that the skill has not checked.
4. Cover init, file/inline routing, Markdown default 300/null opt-out, rule
   dotted paths, unique-id agents, MCP/env refs, scopes/profile isolation,
   install/update versus locked reproduction, one generated lock and offline
   check/doctor/sync. Preserve user text and source edits. Do not manually edit
   generated lock/native output as the normal way to perform a managed
   operation.
5. Keep safety decisions in the entrypoint: offline validation is not a network
   health probe, explicit remote dry-run may use scratch/network, install/update
   is not native activation, --apply may make OpenCode start enabled MCPs, and
   failed commit stops with partial results and no automatic rollback. Never
   resolve/print credentials, force overwrite, adopt unknown ownership or
   execute downloaded skill scripts. A skill invocation grants no extra
   authority.
6. Add references only as needed, for example references/workflows.md for
   longer verified command sequences and references/diagnostics.md for actual
   conflict/lock/failure recovery. Route each from SKILL.md by task trigger and
   relative path. Avoid a full manual duplicated eagerly in the entrypoint.
7. Verify every example against the actual Slice 13 CLI/help, manifest/lock
   schemas and diagnostic contracts. Keep skill compatibility/version metadata
   explicit without adding SKILL.md to metadata-only release-PR allowlists.
   CLI contract changes update affected guidance in the same normal change.
8. Prepare the version-controlled repo skill and verify normal install from a
   controlled exact prerelease commit/ref in this slice. Document the source
   path, optional scope and eventual release-ref installation with the docs
   owner, labeling unpublished instructions honestly. Include all references in
   the source bundle. Slice 18 owns the actual published-ref installation check
   after release, not this prerelease slice. No automatic install, enablement,
   embedding or new binary subcommand/wrapper is authorized here.

Usage guidance follows the current manifest contract: locations.<concept>
colocates folder/entries/options, api_version is separate from product/lock
versions, modelines always pin schema-source refs. Do not teach old flat fields,
root rule writes, main-schema fallback or native ownership from moved state.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Portable discovery | Actual skill metadata/resource validation and normal install from a controlled exact prerelease commit/ref retain name/description and every referenced file. Published-ref proof belongs to Slice 18 after release |
| First harness workflow | Following the documented short path against the built CLI in an isolated fixture creates/checks a harness and handles default/custom container and nested-rule guidance without touching personal config |
| Correct workflow choice | Review representative skill instructions for local versus network commands, latest versus locked sources, profile selection and explicit native apply, using actual help/contracts |
| Safe failure guidance | Selected real conflict/lock or I/O failure result leads to inspect/report/stop, not force, token exposure, blind rollback or editing generated state |
| Lazy references and compatibility | Relative reference links/resources resolve in the installed bundle, entrypoint stays usable at default 300, version-specific examples are checked and unsupported flags are not advertised |

## Checks, risks and recovery

Use rumdl, the actual skill frontmatter/resource validator and the smallest
isolated CLI example journey. Reuse acquisition/parser/lifecycle tests rather
than duplicating the full product suite or adding file-existence/source-shape
tests. If repository skill/index rules still apply in that slice worktree, use
their owning commands, but do not revive the retired legacy catalogs. No live
MCP/native/personal source, release or account effect is part of validation.
Author only this skill and necessary references, with same-change reference
coordination. Do not implement new CLI behavior to make an invented example
work.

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
