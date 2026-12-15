# Slice 03: Read and validate the portable harness offline

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 02, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

One manifest/Markdown interpretation and a read-only check/doctor engine, with
policy established before source mutation. Normative inputs are
[manifest](references/manifest.md),
[MCP schema](references/mcp.md#mcp-schema-composition) and
[source safety](references/authoring-safety.md).

## Affected surfaces and ordered work

1. Add the canonical schemas/chameleon.schema.json and skills-lock schema,
   embedded from exact tracked sources with a closed local reference resolver.
   Manifest api_version is chameleon.soulcodex.link/v1alpha. Enforce snake_case
   for Chameleon-owned keys/schema definitions and no camelCase alias,
   preserving external schema/native/metadata conventions. Use the shared draft
   2020-12 suite, useful editor metadata and no duplicated structural rules.
2. Implement locations.<concept>.folder with its colocated entries/options,
   named defaults and typed reference bases. State has only folder. Remove old
   flat/root aliases and parallel registries. Check real category/scope roots,
   collisions and escaping links, no moves or ownership adoption on location
   edits.
3. --root selects a manifest explicitly. Otherwise search cwd and ancestors for
   the nearest chameleon.yaml. No invalid-root fallback or home/repository scan.
4. Pin compatible Go schema/YAML/Markdown dependencies and licenses. Prove YAML
   1.2 core decoding, duplicate-key diagnostics, exact frontmatter framing,
   UTF-8, unknown frontmatter/body preservation and no custom tags. Implement
   selected OKF 0.3 semantics, not an attestation platform or every optional
   metadata field.
5. Decode Markdown missing/default 300 versus explicit null distinctly. Positive
   exact-path overrides are validated even while disabled. Shared counting and
   full proposed-content preflight apply, no truncation/force bypass.
6. Wire check and doctor to one engine, text/JSON output and documented exits.
   No writer, process launcher or HTTP schema loader is injected. Later resource
   slices contribute semantic checks, not independent validators. User modelines
   cannot select schema authority. Standalone MCP wrappers reuse canonical defs.

## Acceptance and evidence

| Contract | Smallest useful evidence |
| --- | --- |
| Resource/count policy | Default/exact/over/CRLF/final-line/null/re-enable cases plus one real resource-set composition, other invalid content still fails under null |
| Locations | Actual manifest/check fixtures resolve custom category/scope paths, reject collisions/sibling escapes and diagnose absent relocated sources without old-root scan or mutation |
| Parser/profile | Real source round trip preserves unknown metadata/body, reports malformed/duplicate/type/path/ID errors with stable redacted locations |
| Schema/editor | Native meta-schema/reference checks and isolated pinned editor association/completion smoke against controlled resources, public URI proof later |
| Offline validation | Public check with external schema hints cannot invoke HTTP/process/write paths, input tree stays unchanged |

## Checks, risks and recovery

Run owning schema/native Go/static checks and focused public parser/check
behavior. Do not mirror schema keywords or read config source in tests. No
schema URI availability, native runtime behavior or live ownership is proved by
static success. Schema/CLI changes include same-change references. No check/
doctor source/staging/lock/receipt/native writes.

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
