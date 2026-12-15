# Slice 07: Manage MCP definitions and credential references

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 06, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Manage portable MCP declarations without starting, connecting, authenticating
or supervising servers. The [MCP contract](references/mcp.md) owns field shapes
and credential semantics, not another registry/schema in this slice.

## Affected surfaces and ordered work

1. Implement domain/application MCP operations and a thin standalone
   schemas/mcp-server.schema.json wrapper to the canonical shared definition.
   mcp add <id> --file reads one explicit bundle-relative YAML server object.
   Do not rewrite the input, fetch its editor hint or execute configuration.
2. Define common transport/enabled properties and required transport, then
   disjoint oneOf transport const branches with required/optional fields.
   Outer unevaluatedProperties:false closes the composed object, not a base
   additionalProperties:false that rejects valid branch fields. Unknown/mixed
   shapes fail. Consumers apply defaults, schema default is only an annotation.
3. Preserve command argv/cwd/environment versus HTTP URL/headers/auth placement.
   Credential fields require structured EnvRefs, nonsecret literals are
   explicit. Reject unsafe literals/userinfo/unsupported auth with redacted
   diagnostics. No .env/stored OAuth reads, silent OAuth disabling or legacy SSE
   conversion.
4. Add disables new servers regardless of imported enablement. Enable/disable
   edit portable intent only, delete removes exactly that declaration. No
   native process/OAuth cleanup or other-server mutation.
5. Shared check validates syntax and enabled env-name presence, missing disabled
   refs are warnings. Values are never printed. This is not a connection or
   future native-environment guarantee. Full templates use matching versioned
   schema headers, no separate source registry.

## Acceptance and evidence

| Contract | Smallest useful evidence |
| --- | --- |
| Shared shape | Meta-schema/ref checks and real import/check cover stdio/HTTP and missing/mixed/unknown shapes through one canonical definition |
| Credentials | Public handlers preserve EnvRef/auth/default intent, redact unsafe literal/userinfo/missing-name failures and permit explicit nonsecret values |
| Offline boundary | Add/enable/check ignore external schema authority and do not fetch, launch servers or rewrite imported files |
| Idempotent mutation | Repeat disable/delete affects only selected portable declaration, no other MCP/native cleanup |

## Checks, risks and recovery

Use owning schema/Go/reference checks, real YAML round-trip and one CLI mapping.
Reuse shared schema and mutation cases, no keyword/source-shape test mirror.
Synthetic endpoints/env values only. No Docker/Testcontainers/Compose, MCP SDK
runtime, OAuth login or remote connectivity test is included.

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
