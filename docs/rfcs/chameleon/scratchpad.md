# Chameleon migration plan

## Current outcome and authority

Deliver the Go-native portable personal harness manager through validated local
slices collected on migration/chameleon, then one final main-targeting PR.
OpenCode V2 first, full skill lifecycle in M1.

The owner approved the [RFC](../0001-chameleon-portable-harness.md) and its
local integration on migration/chameleon. On 2026-12-15 the owner authorized
continuous ordered execution of the plan: proceed through eligible slices
without routine completion pauses. Stop on an owner stop request or a concrete
execution risk/blocked safety gate, explain root cause and impact, and record a
resumable checkpoint document with exact state and next safe action.

This supersedes per-slice reauthorization for in-scope local source work, not
separate external-write, deployment, credential, protection or
destructive-action gates. Keep one current slice, dedicated worktrees,
proportionate checks, independent review and exact-head ff-only local
integration. No separate RFC PR. Architect owns plans/review/integration, worker
owns production changes.

## Latest decisions

| Concern | Accepted contract |
| --- | --- |
| Public keys | Chameleon-owned serialized fields use snake_case, api_version replaces the earlier casing. Standard/native keys and data IDs retain their contracts |
| Manifest | api_version: chameleon.soulcodex.link/v1alpha. Root markdown/router/mcp, locations owns folder plus entries/options for rules/agents/skills/adapters, state has only folder |
| One source of truth | No flat folder fields, root aliases, parallel registries or prefixed entry mirrors. Typed category/scope paths share one resolver, native paths stay adapter-owned |
| YAML schemas | Canonical draft 2020-12 suite shared by embedded CLI/editor, every generated complete YAML hints a release tag or explicit immutable ref, never main/latest |
| Version ownership | VERSION owns CLI product version, build/scaffold metadata derives schema refs. Independent API/lock/OKF versions. No source rewrites added to policy-only metadata PRs |
| MCP schemas | Common properties plus disjoint transport oneOf and composed-object closure, same definition for manifest and standalone input |
| Markdown | User default 300/null opt-out only affects resource line ceilings. Independent project authored Markdown cap 300 and compact README |
| Go quality | Target300/hard cap 330 physical lines, native revive, tests/examples included, inward ownership/SRP/named values and bounded refactoring |
| Setup | scripts/setup.sh for macOS/Linux only, default offline check and explicit pinned local-tool install, no global/native/CI mutation |
| Skills | Full selected lifecycle/scopes/profiles in M1, one generated lock, Go-native public/private HTTPS with explicit token_env, no SSH/helper/Node bridge |
| Mutation | Full protected-content preflight, scratch isolated for explicit acquisition, fail fast partial reporting, no automatic rollback |
| Release/OSS | New-code Apache with retained MIT duties, selected Valado OSS surface, GoReleaser+release-please, verified stable binaries/Homebrew PR automatic exact-head squash |
| Delivery | Accepted RFC joins the local rollup first, followed by isolated slices and one final PR. No separate RFC PR/main merge. Actual-main/live activation remains later |
| Website | Separate docs-only Astro/Starlight/Workers stream, Impeccable mandatory, selected docs host/permanent old-host301, no marketing app |

## Slice register

Slice 00 is integrated. Eligible local slices are authorized in sequence under
the continuation instruction, not in parallel or without their gates. Details:
[MIGRATION_WORKFLOW.md](MIGRATION_WORKFLOW.md).

| Slice | Outcome | Depends on | Status |
| --- | --- | --- | --- |
|00 | [Accepted RFC](../0001-chameleon-portable-harness.md) | Owner decision | Accepted, local integration baseline |
|01 | [Identity](01-repository-identity.md) | Local Accepted00 | Integrated locally at1949cff: identity/redirects/domain/metadata verified |
|02 | [Go/Markdown quality and setup](02-go-foundation-quality.md) |01 | Current: dependency/bootstrap feasibility preflight, no product changes |
|03 | [Manifest, schemas and offline check](03-manifest-okf-check.md) |02 | Planned |
|04 | [Safe init/router](04-safe-init-router.md) |03 | Planned |
|05 | [Rules](05-rule-management.md) |04 | Planned |
|06 | [Agents](06-agent-management.md) |05 | Planned |
|07 | [MCP declarations/composition](07-mcp-management.md) |06 | Planned |
|08 | [Skills model/single lock](08-skill-model-lock.md) |07 | Planned |
|09 | [Acquisition/update](09-skill-acquisition-updates.md) |08 | Planned |
|10 | [Organization/profiles](10-skill-organization-profiles.md) |09 | Planned |
|11 | [OpenCode rendering](11-opencode-rendering.md) |10 | Planned |
|12 | [Explicit native apply](12-opencode-apply.md) |11 | Planned |
|13 | [Journey/retirement](13-cli-acceptance-retirement.md) |12 | Planned |
|14 | [Usage skill](14-chameleon-usage-skill.md) |13 | Planned |
|15 | [OSS readiness](15-oss-readiness.md) |14 | Planned |
|16 | [Binary/license distribution](16-verified-binary-distribution.md) |15 | Planned, publishing off |
|17 | [Release policy/pipeline](17-release-policy-pipeline.md) |16 | Planned, publishing off |
|18 | [Release/Homebrew](18-release-homebrew-activation.md) |17 for source, final main merge/all evidence for live activation | Planned, source-ready and activation distinct |

The [independent website handoff](DOCS_WEBSITE_HANDOFF.md) retains its own
owner, worktree, reader/design/hosting evidence and activation. Required
source-contract reference updates are coordinated, no unrelated website/artwork
gate blocks CLI. Future credentials/pins/native runners/URIs/live settings are
execution gates.

## Requirement-to-evidence map

| Contract | Owning evidence |
| --- | --- |
| Nested locations/API/modelines |03 structural/domain/embedded closure,04 generated init/update and07 standalone schema,18 versioned URI readback |
| One contained source |03 category/scope resolver,05 leaf/nesting,06 unique IDs,08 scopes,11 copied native links,12 no receipt adoption on state move |
| MCP common/variant shape |07 native schema/ref checks plus public import/check valid/missing/mixed/unknown/redaction cases, no keyword-mirroring tests |
| Lazy routing/user text |04 real AGENTS preservation/mode/repeat/conflict cases,11 copied snapshot resolution |
| Resource Markdown budgets |03 omitted/default/null/overrides/counting,04 complete proposed files,11 final native Markdown without waiver of other checks |
| Full skills/one lock |08 deterministic identities/lock/drift,09 complete resource/auth/latest versus locked/local-edit cases,10 profile isolation |
| Offline versus activation |03 no writer/process/HTTP schema loader,09 isolated explicit acquisition,10/11 staged sync,12 separately owned apply |
| Mutation failures |04 shared preflight/commit failure boundary,09 payload validation protection,12 partial cross-root reporting/no rollback |
| Engineering/setup |02 native lint/probes/pinned local setup, every slice meaningful tests/refactor evidence,13 outside-repo journey |
| Usage guidance |14 portable metadata/resources, actual CLI/version-safe examples, controlled prerelease install,18 published-ref evidence |
| OSS/distribution |02 early license/contribution policy,15 actual retained/linked closure,16 archive notices/Go texts,17 source/PR policy,18 immutable stable tap lane |
| Rollup | Fresh recorded base/current candidate, exact-head ff-only checked integration, final rebase/CI, actual-main activation later |

Test evidence names observable boundary, contract, credible failing defect and
smallest layer, checking equivalents. Do not duplicate shared cases or read
configuration source as tests. Static document/schema success is not runtime,
editor, legal, native, publication or live settings proof.

## Baseline and acceptance evidence

Initial RFC/rollup base: freshly fetched origin/main and authenticated remote
main both resolve to 92bc9e49ec420cf0b7887f3bf35be730d8ee093e. The RFC branch is
docs/chameleon-rfc, the collection branch is migration/chameleon. Each has a
dedicated worktree, the unrelated dirty primary checkout remains untouched.

The RFC entrypoint and normative contracts are each at most 300 physical lines.
The website handoff is split by product, brand and hosting responsibility before
local acceptance. Detailed slices retain the full implementation scenarios.
Checks for Slice 00 are rumdl, local links/anchors/fences, JSON/YAML snippet
syntax, physical line caps, governance consistency and git diff --check. These
prove documentation integrity, not schemas/runtime/editor/release availability.
Behavioral suites are not applicable to this architecture-only change.

Before later integration, record exact base/head/worktree, admitted scenarios,
native lint, bounded refactor or preservation decision, independent current-diff
review, ff-only integration and cumulative evidence. Continue to the next
eligible slice when these gates pass under the recorded continuation authority.
Slice01 is integrated at1949cff77fb4fa89fdf532a4a89c741937e7bf56 after scoped
independent approval and cumulative static checks. Correct repository IDs,
canonical origin, old/new Git/web paths, unchanged raw installer and existing
docs domain are verified. No root cause was invented for the earlier transient
redirect assertion. Current work is Slice02 dependency/bootstrap feasibility
and bounded quality-baseline preparation in its own worktree. No product file
has changed. Final PR/main merge and actual-main live activation retain their
separate gates. The existing docs deployment is not activated by local work.
