# Command Reference

## Chameleon CLI

Chameleon manages a portable personal agent-harness repository from one
`chameleon.yaml` manifest.

### Help and version

Help forms write usage to stdout and exit `0`. `version` and `--version` print
`chameleon <version> (<source>)` with local `VERSION` and source `dev`.

### Initialize a harness

```bash
chameleon init [path] [--root <dir>] [--omit-router-file] [--dry-run] [--format text|json]
```

`init` initializes one harness selected by positional `path`, explicit
`--root <dir>`, or the current directory. Combining positional path and
`--root` errors. It never searches ancestors or initializes another harness.

An existing `chameleon.yaml` always conflicts, including with `--dry-run`, as
do an existing lock, malformed managed AGENTS markers, unmanaged or edited
`ROUTER.md`, an edited inline routing payload not matching its digest,
non-regular targets, final symlinks and over-budget proposed Markdown. Target
root must be a real directory or absent beneath a real parent. Missing parents
are not created and unrelated files are preserved.

A fresh harness receives `chameleon.yaml` with `api_version`, `markdown.max_lines: 300`,
selected `router.mode`, nested `locations` defaults with empty entries, shared/default skill
intent, empty `mcp.servers: []`, and an empty `chameleon.skills.lock.json`, a minimal `AGENTS.md`
when absent or one owned section between `<!-- chameleon:router:start -->` and
`<!-- chameleon:router:end -->` preserving outside bytes and line endings, `ROUTER.md` in file
mode or embedded for `--omit-router-file` with a generated digest, and the state `.gitignore`
entry preserving existing content. Only needed directories are created. Init adopts no existing
rules, skills or adapter settings and activates no native tools. `--dry-run` validates and
previews without directories, locks, staging or files.

Generated YAML starts with a version-pinned schema modeline. Release builds derive a strict
`vX.Y.Z` tag from `VERSION`. Explicit development builds inject a full commit through
`CHAMELEON_SCHEMA_SOURCE_REF` and `just build` verifies canonical `schemas/` suite bytes. Channel
metadata is explicit, so `VERSION` alone never emits a release tag. A dev build without immutable
schema identity refuses `init` and `init --dry-run` before locks or writes. Help, version, `check`
and `doctor` remain available. No runtime Git or network schema fetch.

Init reports `conflicts`, `proposed`, `committed`, `failed` and `remaining` with kind and path and
never bodies. JSON uses snake_case keys including `dry_run`. Exit `0` is completed init or
preview, `1` a known preflight or ownership conflict, and `2` invocation, schema identity or
incomplete-I/O failure including partial commit. Partial or failed commits render committed,
failed and remaining state before a concise `Error:` line. Per-file replacement is not multi-file
or crash atomicity. Failed operations stop without rollback and do not restore stale preimages.

### Offline validation

```bash
chameleon check [--root <dir>] [--format text|json]
chameleon doctor [--root <dir>] [--format text|json]
```

`check` and `doctor` share one offline read-only validation engine. They read
the manifest, declared rule and agent sources, full local and installed remote
skill payloads, present `AGENTS.md` and `ROUTER.md`, readable adapter settings,
MCP syntax and environment-name presence, and `chameleon.skills.lock.json`.
They report missing, stale, duplicate, orphan and drifted lock entries plus
skill metadata, resource and Markdown policy findings. They never write, stage,
receipt, launch processes, open connections, read `.env` or OAuth stores, or
resolve credential values. `--format` defaults to `text`.

### Rule sources

```bash
chameleon rules add <name> [--path <dotted>] [--format markdown] [--dry-run]
chameleon rules delete <name> [--path <dotted>] [--dry-run]
chameleon rules sync [--path <dotted>] [--dry-run]
```

Rules resolve once through `locations.rules.folder`, default `rules`. `name` is
the leaf stem and `--path` is directory-only lower-case dotted nesting: `add
anti-slop` writes `rules/anti-slop.md` and registers `anti-slop.md`, and `add go
--path=ddd` under `folder: guidance` writes `guidance/ddd/go.md` and registers
`ddd/go.md`. Invalid names, reserved or case-colliding paths, existing targets
or registrations, and non-Markdown `--format` values refuse before writes.
`--format markdown` is the add source format, not a report selector.

`add` creates a minimal draft OKF Guidance source with description and
applicability placeholders, registers relative membership, refreshes routing
and reports drafts inactive. `delete` removes only one registered regular
selected source, membership and stale routing, keeping parent directories and
unrelated files. Missing targets refuse. `sync` scans the configured container
or selected `--path` subtree, registers valid selected Guidance, prunes
selected missing membership after a valid proposed view, and preserves
unselected memberships and bytes. Invalid or plain selected Markdown blocks
reconciliation without partial writes. Active complete metadata reaches the
router without bodies. Draft, deprecated and unknown statuses stay inactive.
Membership edits may normalize YAML presentation while preserving values,
schema hints, comments, supported styles and read-only aliases. Affected
aliases or referenced anchors refuse before writes. No-op sync does not
reserialize.

### Agent sources

```bash
chameleon agent add <id> [--dry-run]
chameleon agent delete <id> [--dry-run]
chameleon agent sync [--dry-run]
```

Agents resolve once through `locations.agents.folder`, default `agents`.
Literal frontmatter `id` is canonical and must match
`^[a-z][a-z0-9]*([-_][a-z0-9]+)*$` without normalization. `add` derives
`<configured-container>/<id>.md`, rejects `index.md`, `log.md`, invalid or
case-colliding targets, and registers the relative leaf path. `delete`
resolves one registered regular source by frontmatter id rather than guessed
filename. `sync` scans the configured category, registers valid canonical
Agent paths even when filenames differ from ids, and prunes missing membership
in the proposed view before profile validation.

`add` creates only a minimal editable `type: Agent` draft with `id`, draft
status and placeholder description/body, without model, permission, system role
or role-list fields. Existing sources keep unknown metadata, body bytes and
modes. `add` refuses registered duplicate ids or a discovered alternate filename
with the same id and adopts no unrelated files. Sync refuses malformed, plain,
missing-id, invalid-id, duplicate or incomplete active sources without partial
writes. Stable/default-active sources require non-whitespace description and
body. Draft, deprecated and unknown statuses stay inactive with warnings.

Agent mutations edit only `locations.agents.entries` through the shared
raw-node validator, preserving unrelated values, comments, schema hints and
aliases. Affected aliases or referenced anchors refuse before writes. No-op
sync does not reserialize. Agents are not router entries, so mutations leave
`AGENTS.md` and `ROUTER.md` byte-unchanged. `check` and `doctor` remain
declared-scope read-only.

### MCP declarations

```bash
chameleon mcp add <id> --file <relative.yaml> [--dry-run]
chameleon mcp delete <id> [--dry-run]
chameleon mcp enable <id> [--dry-run]
chameleon mcp disable <id> [--dry-run]
chameleon mcp list [id] [--format text|json]
```

`mcp.servers` is an ordered manifest array of server objects with one explicit
unique portable `id` each and default `[]`. The former ID-keyed map, missing or
duplicate IDs, mixed fields and unknown properties refuse without conversion.
Commands target declarations by id after reordering and preserve authored order
and untouched objects.

`mcp add` reads one explicit harness-relative YAML server object through the
confined root and refuses absolute paths, traversal, escaping links, external
hints and URL fetching. The imported file is not rewritten. If it supplies
`id`, it must match the explicit command id. New declarations persist effective
`enabled: false` regardless of imported enablement. Canonical `mcp_server` keeps
optional `id` for the standalone wrapper and requires it for manifest items,
with disjoint `stdio` (`command`, optional contained `cwd`, `environment`) and
`streamable-http` (`url`, nonsecret `headers`, `auth`) shapes.

Environment values and nonsecret headers are structured environment references
with optional `prefix` or explicit nonsecret literals. Credential-bearing
`auth.headers` require structured environment references only. Remote auth
keeps absent, `oauth`, explicit `none` and `headers` intents distinct. Supplied
stdio `cwd` must resolve to a contained directory or `.`, checked read-only
without expansion or creation. No command expands shell variables, starts or
connects servers, reads `.env` or stored OAuth state, or resolves values.

`check` and `doctor` validate MCP syntax and environment-name presence only.
Enabled missing names are errors, disabled missing names are warnings, and
non-loopback plain HTTP warns without DNS lookup or probing. Values never appear
in reports. `enable`/`disable` edit only intent and validate the complete
proposed view, so disabling or deleting repairs an enabled missing-reference
target while enabling an absent reference conflicts. Unknown toggles conflict.
Repeated same-effective toggles and absent-id deletes are successful no-ops with
exact bytes and no lock or write. `delete` removes only that declaration. `list`
is read-only and prints only id, transport and enabled in authored order.

MCP edits reuse raw YAML nodes and locked manifest replacement, preserving
unrelated values, comments, schema-hint presence, styles and modes while
rejecting affected aliases, shared ancestors, selected values and anchors.

### Skill queries, scopes, profiles, declarations, install and lock

```bash
chameleon scope add <id> --path <relative-scope-root> [--dry-run] [--format text|json]
chameleon scope delete <id> [--dry-run] [--format text|json]
chameleon scope list [--format text|json]
chameleon skill-profile add <id> --scopes <scope,...> [--dry-run] [--format text|json]
chameleon skill-profile delete <id> [--dry-run] [--format text|json]
chameleon skill-profile list [--format text|json]
chameleon skill list [--scope <scope>] [--format text|json]
chameleon skill inspect <scope/id> [--format text|json]
chameleon skill enable <scope/id> [--dry-run] [--format text|json]
chameleon skill disable <scope/id> [--dry-run] [--format text|json]
chameleon skill declare <id> --scope <id> --path <relative-source-tree> [--destination <relative-destination>] [--dry-run] [--format text|json]
chameleon skill install <source> --scope <scope> [--skill <path>...] [--all] [--ref <selector>] [--id <id>] [--destination <folder>] [--token-env <name>] [--dry-run] [--format text|json]
chameleon skill install --locked [<scope/id>] [--scope <scope>] [--dry-run] [--format text|json]
chameleon skill lock [--dry-run] [--format text|json]
chameleon skill check-updates [<scope/id>] [--scope <scope>|--all] [--format text|json]
chameleon skill update [<scope/id>] [--scope <scope>|--all] [--dry-run] [--format text|json]
chameleon skill import --path <directory> --scope <scope> [--id <id>] [--destination <folder>] [--dry-run] [--format text|json]
chameleon skill remove <scope/id> [--dry-run] [--format text|json]
chameleon skill recover-metadata <scope/id> --source <repo> [--ref <candidate-ref>] [--dry-run] [--format text|json]
chameleon skill move <scope/id> --scope <scope> [--path <relative-source>] [--destination <relative-destination>] [--dry-run] [--format text|json]
chameleon skill sync [--profile <profile>] [--dry-run] [--format text|json]
```

`skill install` accepts alias `add`. Scopes, profiles and `skill declare` manage contained intent
and existing local trees. `skill install` acquires GitHub skill trees with bounded HTTPS validation,
payload/mode preservation, immutable lock evidence and a derived receipt. `skill install --locked`
restores locked revisions without latest fallback; `skill check-updates` inspects selectors without
writes; `skill update` applies tracked branch tips. `skill import` copies one explicit external
directory; `skill remove`/`delete` unregister one skill and unchanged owned remote payload;
`skill recover-metadata` verifies a candidate before repairing lock evidence. `skill move` relocates
one registered tree, declaration and lock identity; `skill sync` stages a selected profile offline.
`skill list`/`inspect` query offline without payload bodies, secrets or profile needs. `skill
enable`/`disable` edit only intent, preserve payload/lock/receipt bytes, no-op exactly and never
relock drift. Contracts: [lock](dev/SKILLS_LOCK.md), [acquisition](dev/SKILLS_ACQUISITION.md) and
[organization](dev/SKILLS_ORGANIZATION.md).

### Shared mutation and root selection

Rule, agent, MCP, skill scope, profile, declaration and lock mutations share preflight,
confinement, final-symlink refusal, Markdown budgets, directory locking and fail-fast body-free
reporting. `--dry-run` creates no directories, locks, staging or files. `--root <dir>` selects an
explicit harness containing `chameleon.yaml` and never falls back. Without it Chameleon finds the
nearest manifest upward without scanning home or repositories. Mutation exits are `0` completion or
preview, `1` conflict, and `2` invocation, root selection or incomplete I/O with partial commit.

### Manifest and location defaults

The manifest discriminator is `api_version: chameleon.soulcodex.link/v1alpha`.
Location folders and colocated options live under `locations`:

| Location | Default folder | Colocated values |
| --- | --- | --- |
| `rules` | `rules` | `entries[].path` |
| `agents` | `agents` | `entries[].path` |
| `skills` | `skills` | `scopes`, `profiles`, `default_profile`, `entries` |
| `adapters` | `adapters` | `entries[].id`, `entries[].path` |
| `state` | `.chameleon` | `folder` only |

Skill scope, local source, destination, adapter settings and entry paths are
relative to their owning folder or scope. Category folders must be distinct and
non-overlapping. Present roots must be real directories. Unresolved or escaping
links report without outside reads.

`markdown.max_lines` defaults to `300`. A positive integer sets the source and
generated ceiling, while explicit `null` disables only those ceilings and keeps
schema, path, metadata, identity, ownership and lock checks. Overrides map exact
harness-relative paths to positive ceilings, validated even when global ceilings
are disabled and imposed only when global ceilings are enabled. Physical lines
count CRLF as one terminator and omit a phantom line for a final newline.

### Report and exit contracts

Diagnostics contain stable `code`, `severity`, harness-relative `path`, optional
`line`/`column`, `message` and `fix`, sorted deterministically and never echoing
raw YAML, unknown values, credential URLs, MCP literal/prefix or environment
values. Text outputs `Errors (N):` and `Warnings (N):`. JSON has top-level
`errors`/`warnings` arrays with snake_case `code`, `severity`, `path`,
`location`, `message`, `fix`. Warnings are separate. Draft, deprecated or
unknown concepts are non-active warnings, OKF advisories are not profile errors,
and missing, stale, duplicate, orphan or drifted lock entries are errors.

| Exit | Meaning |
| --- | --- |
| `0` | Validation completed with no errors. Warnings may be present. |
| `1` | Known manifest, resource, path, or policy findings, including a missing declared source. |
| `2` | Invalid invocation or root selection, cancellation, read failure, or incomplete output I/O. |

Invocation, root-selection, read and output errors write a concise `Error:` line
to stderr without partial report content.

### Schemas and editors

`schemas/chameleon.schema.json` is the canonical draft 2020-12 manifest schema.
`schemas/mcp-server.schema.json` references canonical `mcp_server`.
`schemas/skills-lock.schema.json` describes the generated lock. Shared
definitions are referenced relatively, embedded in the CLI and validated with
external schema loading disabled. Editor modelines and `$schema` comments are
hints only, never validation authority. Generated YAML uses a release-tag or
immutable-commit raw schema URL, never main or latest. Editors associate
`chameleon.yaml` with `schemas/chameleon.schema.json`, standalone MCP files with
`schemas/mcp-server.schema.json`, and `chameleon.skills.lock.json` with
`schemas/skills-lock.schema.json`. Chameleon verifies identical local schema
bytes at build time and never fetches schema URLs in generation or validation.

## Development commands

Pinned tool setup and quality gates live in
[local quality setup](dev/LOCAL_QUALITY_SETUP.md) and
[quality gates](dev/QUALITY.md). Contribution setup and recipes are in
[CONTRIBUTING](../CONTRIBUTING.md). Build with `just build`, test with
`just test` and run both lint gates with `just lint`. Process entrypoints live
in `cmd/`, domain policy and use cases under `internal/`, schemas under
`schemas/` and public-boundary suites under `test/`. The independent pnpm
documentation workspace under `website/` owns its recipes, preview and
deployment checks in
[documentation website](../website/docs/DOCUMENTATION_WEBSITE.md).
