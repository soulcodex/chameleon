# Website product content contract

The RFC is owner-accepted on the local migration rollup, not implemented or
released. Prepare unreleased documentation and reconcile every command/example
with the merged implementation and release before presenting it as an executable
stable workflow.

| Reader task | Required content and distinction |
| --- | --- |
| Understand the product | Own a portable personal harness/config repo. OpenCode is the first adapter, not proof of multi-vendor parity |
| Install and identify a version | Verified binary/platform support, integrity and the actual released version. Homebrew target is planned as `soulcodex/tap/chameleon`, not available until the formula/release is verified |
| Start a harness | Root discovery/manifest, user-owned source versus generated output, existing AGENTS preservation and a safe minimal workflow. No application scaffolding |
| Manage guidance | Markdown defaults to 300 physical lines, with manifest max_lines null disabling only source/generated Markdown ceilings. Document positive exact-path overrides and retained validation, OKF frontmatter, rule add/delete/sync and lazy applicability routing |
| Choose router mode | `ROUTER.md` plus one managed AGENTS reference, or inline routing through `--omit-router-file`, including creation of missing AGENTS. No eager import of all rules |
| Manage agents | Manifest locations.agents.folder (default agents/), relative memberships, unique Chameleon `id` values, duplicate errors and canonical prompt bodies separate from native model/permission settings |
| Manage MCP definitions | Local stdio and remote Streamable HTTP, enabled/disabled declarations, environment references and adapter capability errors. No process/container lifecycle or OAuth connection tests |
| Manage skills | M1 includes Go-native install/select/import/list/inspect/organize/enable/disable/remove/update, generic shared/work/personal scopes and profiles, complete resources/provenance and one generated chameleon.skills.lock.json. chameleon.yaml is the authoring manifest. HTTPS and explicit token_env only, no Node bridge |
| Validate safely | Planned check/doctor validates Markdown budgets, manifest/resource membership, IDs/frontmatter, MCP/env refs, skill scopes/profile/lock/content integrity, router reachability and selected native drift offline. Network skill update inspection is a separate explicit command, not doctor |
| Register in OpenCode | Staged rendering versus explicit apply, native config ownership/preservation and conflict handling. Enabled MCPs may start/connect in OpenCode, even though Chameleon validation never starts them |

Use the corrected contained-rule examples in the eventual verified guide:
chameleon rules add anti-slop creates rules/anti-slop.md, and
chameleon rules add go --path=ddd creates rules/ddd/go.md. The positional name
is the leaf, --path changes only nesting inside the container. Only the manifest
locations.rules.folder changes that folder, default rules. Rule entry paths
stay relative to it, no roots list/prefixed mirror or second editable source.
Check/router/native rendering share that resolver. Config edits do not move
sources or fall back to an old folder. Root-level anti-slop.md is unmanaged,
not an allowed managed rule. Until implemented, label these examples proposed.

The current manifest uses api_version: chameleon.soulcodex.link/v1alpha,
root markdown/router/MCP and locations.<concept>.folder with colocated relative
entries/options. State uses locations.state.folder. Document no flat folder
fields, repeated root prefixes or parallel top-level resource registries.
Location edits never move source or transfer state/native ownership, native
OpenCode directories remain adapter contracts.

Every Chameleon YAML kind has the shared canonical JSON Schema and a generated
version-pinned raw GitHub modeline. No main/latest hints, including development
output. Stable refs derive from VERSION, development refs are explicit immutable
build metadata. Explain editor hints versus embedded/no-network CLI validation,
standalone MCP versus manifest envelope and common-properties/oneOf shapes. Only
claim schema availability after actual versioned URI/ref-closure readback.
Partial snippets/frontmatter and third-party YAML are not standalone Chameleon
configuration. Coordinate source-reference changes without widening
metadata-only release PRs into arbitrary code/docs updates.

OKF means Open Knowledge Format v0.3 in the draft RFC. It requires `type` for a
concept and derives concept identity from its relative path. The requested agent
`id` and applicability metadata belong to Chameleon, not the OKF standard. Do
not describe id-only frontmatter as an OKF concept or suggest every AGENTS/SKILL
file must be one.

The CLI owner selected Apache-2.0 for new Chameleon source, with Valado-style
LICENSE/NOTICE/THIRD_PARTY_NOTICES/CONTRIBUTING and actual release-license
checks. Reflect implemented legal artifacts and preserve required retained MIT
notices. Do not invent conduct/support/security policies, templates or badge
claims just because the website is public. Do not copy Valado brand/artwork
terms. These source/legal companion edits do not authorize any public-site
activation.

Use synthetic examples with credential placeholders, disabled MCP defaults and
no real endpoints/tokens copied from the owner's personal config. Distinguish
structured environment references from resolved values. Do not claim validation
proves remote connectivity, runtime credential availability, agent compliance or
least privilege. Node/pnpm are docs build dependencies, not Chameleon binary
runtime dependencies.

Return to the [website handoff](../DOCS_WEBSITE_HANDOFF.md) for authority and
coordination.
