# RFC 0001: Chameleon portable harness manager

- Status: Accepted by the owner on 2026-12-15. Record this RFC on the local
  migration/chameleon rollup before implementation. No separate RFC-only PR or
  main merge. Acceptance does not authorize external activation.
- Product target:0.1.0. Repository: rename existing soulcodex/agentic in place
  to soulcodex/chameleon, retaining identity/history. No replacement repository.
- Destination: docs/rfcs/0001-chameleon-portable-harness.md, with supporting
  contracts and rollout plans under docs/rfcs/chameleon/. Execution status:
  [scratchpad](chameleon/scratchpad.md).

## Decision

Build a self-contained Go CLI for a person's portable agent-harness repository.
The manifest owns location/membership/MCP/skill intent, Markdown owns guidance
and prompt content, and adapters derive native views. OpenCode V2 is the only
M1 adapter. Offline authoring/checking is separate from network acquisition,
native apply and release activation.

Agentic is retired. Its1.x continuity, curated content library, profiles/app
starters, six-adapter parity and compatibility aliases are not requirements.
Preserve user files and retained licenses, not obsolete product behavior.

## Scope

| Included in M1 | Boundary |
| --- | --- |
| Manifest/init | One chameleon.yaml, root discovery, user AGENTS preservation |
| Rules/router | Contained Markdown add/delete/sync, lazy ROUTER.md or inline routing |
| Agents | Arbitrary valid unique role IDs, source prompts separate from native policy |
| MCPs | Definitions/transports/EnvRefs and disabled-by-default declarations, no lifecycle management |
| Skills | Full Go-native install/select/import/inspect/organize/enable/disable/remove/update/recover, generic scopes/profiles and one generated lock |
| Validation | Offline read-only check, doctor alias, shared structural/domain engine |
| OpenCode | Isolated staging, explicit owned native apply and drift reporting |
| Delivery | Go quality/setup, portable usage skill, OSS attribution and verified binaries/Homebrew |

Exclude a second adapter, arbitrary application deployment/scaffolding, Node/
skills-organizer/system-Git bridges, SSH/helper credential fallbacks, watch/
service/self-update/telemetry/AI scanning, MCP process/container supervision,
OAuth/network health probes, starting OpenCode, and marketing/cloud activation.
The independent docs-only website retains its own owner/worktree/activation.

## Core decisions

| Concern | Contract |
| --- | --- |
| Public keys | snake_case for Chameleon-owned serialized contracts, preserve standard/native field spellings |
| Manifest identity | api_version: chameleon.soulcodex.link/v1alpha, independent from CLI 0.1.0, lock schema 1 and OKF 0.3 |
| Locations | locations.<concept>.folder plus its relative entries/options. Rules/agents/skills/adapters/state each have one location owner |
| Rules CLI | rules add <name> with directory-only --path, always beneath locations.rules.folder |
| Markdown | Root markdown.max_lines defaults300, explicit null disables only source/generated Markdown ceilings, exact-path positive overrides |
| Schemas | One published/embedded draft 2020-12 suite for all Chameleon YAML kinds. Version-pinned raw GitHub modelines, no main/latest fallback |
| MCP shape | Common properties plus transport-discriminated oneOf, shared manifest/standalone definition |
| Go design | Valado-style inward layers/manual DI, Cobra and concrete I/O only at adapters/composition |
| Quality | Mandatory native lint, Go target 300/hard cap 330 including tests/examples, project Markdown cap 300, responsibility-based refactoring |
| Deletion/failure | Preserve unowned content/local edits, complete preflight then fail fast on I/O, report partial state, no automatic rollback |
| Native boundary | No implicit activation. OpenCode apply is explicit and can cause enabled MCP connections |
| Distribution | release-please owns metadata, GoReleaser packaging, one verified release lane and trusted formula PR automatic exact-head squash merge |

These decisions replace earlier flat container keys, schema_version:"1" and
whole-file rule locators. No compatibility/migration aliases are added. Folder
edits change resolution, never implicitly move sources or transfer receipts.

## Canonical manifest

[Manifest contract](chameleon/references/manifest.md#manifest-contract) defines
the complete shape and typed path bases. Its organizing structure is:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/v0.1.0/schemas/chameleon.schema.json
api_version: chameleon.soulcodex.link/v1alpha
markdown:
  max_lines: 300
router:
  mode: file
locations:
  rules:
    folder: rules
    entries: []
  agents:
    folder: agents
    entries: []
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: {path: shared}
    profiles:
      default: {scopes: [shared]}
    entries: []
  adapters:
    folder: adapters
    entries: []
  state:
    folder: .chameleon
mcp:
  servers: {}
```

The 0.1.0 URL is the planned first-release schema reference, not a claim that
the tag or schema is published. Like Valado, API identity and schema-source
release are distinct. Unlike Valado's source-rewriting extra-files lane,
Chameleon derives schema refs from version/build metadata without widening
policy-only release PRs to arbitrary code/docs. No duplicated editable schema
version source.

## Safety and validation

- One typed resolver confines resources to the harness and their narrower
  category/scope. Unknown ownership, escaping links and changed bases block
  writes. Native directories remain adapter contracts, not manifest locations.
- check/doctor have no writer, subprocess, HTTP schema loader or native
  validator. They report structure, metadata, paths/IDs, lock/resource
  integrity, routing and owned drift. Editor modelines never select CLI
  validation authority.
- Explicit HTTPS skill acquisition uses private scratch before full payload
  validation. Protected source/manifest/lock/native content is unchanged on
  validation failure. No downloaded script executes, private auth uses explicit
  token_env only and output never contains resolved values.
- Source mutations plan every file before content writes. Unexpected I/O stops
  remaining actions and reports committed/failed/remaining. Per-file atomic
  replacement is not multi-file/crash atomicity or an adversarial-user sandbox.
- Sync is offline/lock-preserving and writes only derived staging/routing.
  --apply separately reconciles owned native fields/files. Missing receipts do
  not permit adoption/deletion. No rollback/supervision of running MCPs/OAuth.

## Rollout and authority

The [slice register](chameleon/scratchpad.md#slice-register) and
[local integration workflow](chameleon/MIGRATION_WORKFLOW.md) are the executable
sequence:

1. Record this owner-accepted RFC and linked contracts on the local rollup.
   Slice 00 is a local integration, not a separate PR or merge to main.
2. Separately authorize the existing repository rename/identity checks.
   Establish a fresh-main rollup branch/worktree, preserving dirty coordination
   work.
3. Implement one approved slice at a time in its own local branch/worktree from
   the latest validated rollup tip. Run selected deterministic tests/native
   lint and independent review, ff-only the exact accepted head, then validate
   applicable cumulative behavior before the next slice.
4. After 01-17 source work plus 18 preparation, refresh/rebase onto current
   main, rerun affected/final checks and publish one complete migration
   implementation PR. Required GitHub CI/review still applies, no per-slice main
   merges/stack.
5. After that PR merges, validate actual main. Separate Slice18 authority and
   fresh identity/bundle/settings readbacks precede canary, publication and
   Homebrew/published-skill/schema-URI proof. Publishers stay inactive through
   local work, PR and first main merge, not merely credential-less.

| Slices | Outcome |
| --- | --- |
|00 | Owner-approved RFC recorded on the local rollup |
|01-02 | Identity, Go/Markdown quality, one-script macOS/Linux development setup |
|03-07 | Manifest/schema/path foundation, init/router, rules, agents and MCP declarations |
|08-10 | Full skill model/lock, Go-native acquisition/update and profile organization |
|11-14 | OpenCode render/apply, complete journey/retirement and portable usage skill |
|15-17 | OSS/license readiness, verified distribution and inactive exact-source release pipeline |
|18 | Source preparation before final PR, live release/Homebrew activation only after main merge |

No planning or local merge authorizes code execution, next-slice work, PR
publication/merge, rename, credentials/protections, native personal config,
release/tap or Cloudflare/DNS changes. No website dependency blocks CLI source
readiness. Actual release readiness still requires the post-main evidence.

## Acceptance and evidence

RFC acceptance evidence: consistent contracts/examples, valid local links,
Markdown/static checks and independent design/security review. Before each
implementation completion: exact base/head/worktree, relevant native lint, named
behavior-to-evidence map, preservation/refactor decision and current diff
approval. Do not count tests/coverage or inspect config source to simulate
proof.

Critical consumer scenarios are carried by the owning slices: source
preservation and contained paths, default/custom locations, no-network schema
validation, MCP shape/refusal/redaction, locked skill restore versus
latest/local edits, profile/native isolation, partial-write reporting,
same-source release bundles and exact-head formula merge/readback. Native
runners/tool pins/public URIs and live account permissions remain future checks,
not facts of a reviewed plan.

Stop on changed base/head, unsupported format, unknown ownership, missing native
proof, nondeterministic failure, secret exposure, unexpected side effect or
source/tag/bundle disagreement. Preserve evidence and return wider decisions to
the owner. Optional cleanup does not reopen a terminal review.

## Detailed contracts

Read only the contract required by the current task. These are normative parts
of this RFC, not additional slices or competing specifications.

| Task/decision | Contract |
| --- | --- |
| Repo identity, layers and dependency wiring | [Architecture](chameleon/references/architecture.md) |
| Manifest/locations/line budgets/schema headers/source metadata | [Manifest](chameleon/references/manifest.md) |
| CLI behavior, filesystem commits, router and diagnostics | [Authoring and safety](chameleon/references/authoring-safety.md) |
| MCP variants/credentials and composed schema | [MCP](chameleon/references/mcp.md) |
| Skill lifecycle/scopes/profiles/acquisition/single lock | [Skills](chameleon/references/skills.md) |
| Source-to-native mapping, isolated staging/apply/ownership | [OpenCode](chameleon/references/opencode.md) |
| Native lint, developer setup, valuable tests/refactoring | [Engineering](chameleon/references/engineering.md) |
| Usage skill, Apache/attribution, release/Homebrew and docs ownership | [OSS and distribution](chameleon/references/distribution-oss.md) |
| Primary sources and limits on verified claims | [Evidence](chameleon/references/evidence.md) |
