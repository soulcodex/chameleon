# Slice 11: Render a capability-checked OpenCode V2 view

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 10, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Canonical harness state renders to isolated owned staging using documented V2
fields, without changing installed OpenCode or executing it.

## Affected surfaces and ordered work

1. Add internal/adapters/opencode, native DTOs and application sync wiring.
   Verify the exact supported OpenCode V2 build/docs and schema branches.
   Record the tested version instead of claiming every 2.x patch is supported.
2. Resolve the declared skills profile and verify its single-lock/content state
   offline. Include only enabled entries, reject composed-ID collisions and keep
   native normalization out of canonical source/hash. Then render
   chameleon/harness/AGENTS.md and ROUTER.md plus source-relative
   declared guidance under that copied harness root. Copy the full canonical
   harness AGENTS instruction content, updating only its generated routing
   context to resolve within the installed snapshot. Append one absolute local
   instructions entry, leaving ambient global AGENTS untouched. Native agents
   live at agents/<id>.md, skills at skills/<id>/SKILL.md with their resource
   trees. No arbitrary neighboring repo files, eager rules glob, remote URL or
   live symlink to mutable staging. Canonical source/body/provenance stays
   intact.
3. Resolve canonical agent/skill sources and adapter settings through the same
   manifest-owned containers: entries/settings relative to their category,
   skills relative to selected scope. Preserve the native OpenCode agents/skills
   destination names, they are not renamed by canonical container settings.
   Agents emit explicit native name, description and body. Adapter-local
   settings own mode/model/permissions. No invented allow/default model or V1
   prompt/permission/disable. Unsupported required native semantics error.
4. Emit mcp.servers entries with local command argv or remote URL and explicit
   disabled, preserving auth intent. EnvRefs become literal {env:NAME}, with
   prefix where declared. No expanded secret values or blanket oauth:false.
5. Use maintained JSONC parsing/editing that retains unknown user
   values/comments for eventual merges. Draft/deprecated resources do not
   export. Honor the shared canonical line policy for final native Markdown:
   default 300 or positive overrides when enabled, no ceiling for explicit null.
   Native capability/metadata/ownership checks remain active in either mode.
   Render complete native MCP objects, not partial-merge assumptions.
6. Normal sync changes only owned local derived routing/staging through the same
   validated plan. --dry-run writes nothing. Existing installed targets remain
   byte-identical. Do not invoke opencode for offline native validation.

Adapter settings come from locations.adapters.entries selected by id, with
path relative to locations.adapters.folder. Missing optional settings are not
invented. Native OpenCode directories/DTOs stay its contract, not renamed by
canonical source locations. One resolver, no top-level adapter settings mirror.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Native serialization | Focused real serializer fixtures establish V2 agents, skills and mcp.servers/disabled with literal placeholders |
| Cross-file relocation | Actual rendered bootstrap/router finds only intended copied guidance under default/custom rule containers, including anti-slop and deep nesting with one prefix, no editable duplicate source or root-level exception |
| Native policy separation | Adapter-local settings map without changing core source, unsupported/V1 shapes produce diagnostics |
| Safe staging | Native config sentinel unchanged after ordinary sync and dry-run, no copied tree links back to a live staging pointer. One oversized-output integration proves the same opt-out reaches native rendering without disabling other export validation |
| Compatibility proof | Static schema/native-format evidence plus a separately authorized isolated OpenCode smoke with all MCPs disabled, not part of check |

## Checks, risks and recovery

Go quality, JSONC/schema checks, focused serialization and generated-layout
integration. Do not duplicate every core policy at adapter level. Only perform
native runtime smoke under explicit authority in an isolated profile, with
network/process implications reviewed. No real personal config installation.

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
