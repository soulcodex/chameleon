# Command Reference

## Chameleon CLI

Chameleon manages a portable personal agent-harness repository from one `chameleon.yaml` manifest.

### Help and version

Help forms write usage to stdout and exit `0`. `version` and `--version` print
`chameleon <version> (<source>)`, reporting `dev` for both in an ordinary local build.

### Initialize a harness

```bash
chameleon init [path] [--root <dir>] [--omit-router-file] [--dry-run] [--format text|json]
```

`init` initializes one harness selected by positional `path`, explicit
`--root <dir>`, or the current directory; combining both root forms errors.
It never searches ancestors or initializes another harness. Existing
`chameleon.yaml`, lock, malformed markers, unmanaged or edited `ROUTER.md`,
edited inline routing payloads, non-regular targets, final symlinks and
over-budget proposed Markdown conflict before writes. Target root must be a real
directory or absent beneath a real parent; missing parents are not created and
unrelated files are preserved.

A fresh harness receives `chameleon.yaml` with `api_version`,
`markdown.max_lines: 300`, selected `router.mode`, nested `locations` defaults
with empty entries, shared/default skill intent, empty `mcp.servers: []`, and an
empty `chameleon.skills.lock.json`. Missing `AGENTS.md` gets a minimal heading
and one owned section between `<!-- chameleon:router:start -->` and
`<!-- chameleon:router:end -->` preserving outside bytes and line endings.
File mode writes `ROUTER.md`; `--omit-router-file` embeds the table with a
generated digest. The state `.gitignore` entry preserves existing content. Only
needed directories are created; init adopts no existing rules, skills or adapter
settings and activates no native tools. `--dry-run` validates and previews
without directories, locks, staging or files.

Generated YAML has a version-pinned schema modeline. Release builds derive a
strict `vX.Y.Z` tag from injected release version; dev builds require a full
commit via `CHAMELEON_SCHEMA_SOURCE_REF`. `just build` verifies canonical
`schemas/` bytes; help, version, `check` and `doctor` stay available. No runtime
Git or network schema fetch occurs. Init reports `conflicts`, `proposed`,
`committed`, `failed` and `remaining` with kind/path and never bodies; JSON
uses snake_case keys including `dry_run`. Exit `0` completes or previews, `1`
reports a known preflight/ownership conflict, and `2` reports invocation, schema
identity or incomplete-I/O failure including partial commit. Partial/failed
commits render committed/failed/remaining before a concise `Error:` line;
per-file replacement is not multi-file or crash atomicity, stops without
rollback and does not restore stale preimages.

### Offline validation

```bash
chameleon check [--root <dir>] [--config-dir <dir>] [--format text|json]
chameleon doctor [--root <dir>] [--config-dir <dir>] [--format text|json]
```

`check` and `doctor` share one offline read-only engine. They validate the
manifest, declared rules/agents, local and installed remote skills, present
`AGENTS.md`/`ROUTER.md`, readable adapter settings, MCP syntax/env presence and
the lock, and inspect the selected OpenCode configuration root (`--config-dir`,
or XDG/home default) read-only: recorded output, receipts, collisions and
ambiguity report without writing, starting processes or claiming policy.
`--format` defaults to `text`.

### Rule sources

```bash
chameleon rules add <name> [--path <dotted>] [--format markdown] [--dry-run]
chameleon rules delete <name> [--path <dotted>] [--dry-run]
chameleon rules sync [--path <dotted>] [--dry-run]
```

Rules resolve once through `locations.rules.folder`, default `rules`. `name` is
the leaf stem and `--path` is directory-only lower-case dotted nesting: `add
anti-slop` writes `rules/anti-slop.md` and registers `anti-slop.md`; `add go
--path=ddd` under `folder: guidance` writes `guidance/ddd/go.md` and registers
`ddd/go.md`. Invalid names, reserved/case-colliding paths, existing targets or
registrations and non-Markdown `--format` values refuse before writes;
`--format markdown` is the add source format, not a report selector.

`add` creates a minimal draft OKF Guidance source with description/applicability
placeholders, membership and refreshed routing, reporting drafts inactive.
`delete` removes only one registered regular selected source, membership and
stale routing, keeping parent directories and unrelated files; missing targets
refuse. `sync` scans the configured container or selected `--path` subtree,
registers valid Guidance, prunes selected missing membership after a valid
proposed view, and preserves unselected membership/bytes. Invalid or plain
selected Markdown blocks reconciliation without partial writes. Active complete
metadata reaches the router without bodies; draft, deprecated and unknown
statuses stay inactive. Membership edits may normalize presentation while
preserving values, schema hints, comments, styles and read-only aliases;
affected aliases or referenced anchors refuse before writes and no-op sync does
not reserialize.

### Agent sources

```bash
chameleon agent add <id> [--dry-run]
chameleon agent delete <id> [--dry-run]
chameleon agent sync [--dry-run]
```

Agents resolve once through `locations.agents.folder`, default `agents`.
Literal frontmatter `id` is canonical portable lower-case identity without
normalization. `add` derives `<configured-container>/<id>.md`, rejects
`index.md`, `log.md`, invalid/case-colliding targets, and registers relative
membership. `delete` resolves one registered regular source by frontmatter id,
not guessed filename. `sync` scans the category, registers valid canonical
Agent paths even when filenames differ and prunes missing membership in the
proposed view before profile validation.

`add` creates only a minimal editable `type: Agent` draft with `id`, draft
status and placeholder description/body, without model, permission, system role
or role-list fields. Existing sources keep unknown metadata, body bytes and
modes. `add` refuses registered duplicate ids or discovered alternate filenames
with the same id and adopts no unrelated files. Sync refuses malformed, plain,
missing/invalid-id, duplicate or incomplete active sources without partial
writes. Stable/default-active sources require non-whitespace description/body;
draft, deprecated and unknown statuses stay inactive with warnings. Agent edits
change only `locations.agents.entries` through the shared raw-node validator,
preserving unrelated values/comments/schema hints and refusing aliases/anchors.
No-op sync does not reserialize; agents are not router entries, so mutations
leave `AGENTS.md` and `ROUTER.md` byte-unchanged.

### MCP declarations

```bash
chameleon mcp add <id> --file <relative.yaml> [--dry-run]
chameleon mcp delete <id> [--dry-run]
chameleon mcp enable <id> [--dry-run]
chameleon mcp disable <id> [--dry-run]
chameleon mcp list [id] [--format text|json]
```

`mcp.servers` is an ordered manifest array of server objects with one explicit unique portable `id`
each and default `[]`; legacy ID-keyed maps, missing or duplicate IDs, mixed fields and unknown
properties refuse without conversion. Commands target declarations by id after reordering and
preserve authored order and untouched objects.

`mcp add` reads one explicit harness-relative YAML server object through the
confined root and refuses absolute paths, traversal, escaping links, external
hints and URL fetching. The imported file is not rewritten; a supplied `id`
must match the explicit command id. New declarations persist `enabled: false`
regardless of imported enablement. Canonical `mcp_server` keeps optional `id`
for standalone wrappers and requires it in manifest items, with disjoint
`stdio` (`command`, optional contained `cwd`, `environment`) and
`streamable-http` (`url`, nonsecret `headers`, `auth`) shapes.

Environment values/nonsecret headers are structured environment references with
optional `prefix` or explicit nonsecret literals; credential-bearing
`auth.headers` require structured env refs only. Remote auth keeps absent,
`oauth`, explicit `none` and `headers` intents distinct. Supplied stdio `cwd`
must resolve to a contained directory or `.`, checked read-only without
expansion or creation. No command expands shell variables, starts/connects
servers, reads `.env`/OAuth state or resolves values. `check`/`doctor` validate
MCP syntax and environment-name presence only: enabled missing names error,
disabled missing names and non-loopback plain HTTP warn without DNS/probing,
and values never appear in reports. `enable`/`disable` validate the complete
proposed view; disabling or deleting repairs an enabled missing-reference
target while enabling an absent reference conflicts. Unknown toggles conflict;
same-effective toggles and absent-id deletes are byte-exact no-ops without lock
or writes. `delete` removes only that declaration; `list` prints only id,
transport and enabled in authored order. MCP edits reuse raw YAML nodes, preserve
unrelated values/comments/schema-hint presence/styles/modes, and refuse affected
aliases, shared ancestors, selected values and anchors.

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
and local trees. `skill install` acquires GitHub skill trees with bounded HTTPS validation,
payload/mode preservation, immutable lock evidence and a derived receipt; `--locked` restores locked
revisions without latest fallback; `check-updates` inspects selectors without writes; `update`
applies tracked branch tips. `skill import` copies one external directory; `remove`/`delete`
unregister one skill and unchanged owned remote payload; `recover-metadata` verifies a candidate
before repairing lock evidence; `move` relocates one registered tree, declaration and lock identity;
`skill sync` stages a selected profile offline. `list`/`inspect` query offline without payload
bodies, secrets or profile needs; `enable`/`disable` edit only intent, preserve payload/lock/receipt
bytes, no-op exactly and never relock drift. Contracts: [lock](dev/SKILLS_LOCK.md),
[acquisition](dev/SKILLS_ACQUISITION.md) and [organization](dev/SKILLS_ORGANIZATION.md).

### Offline adapter staging and apply

```bash
chameleon sync [--adapter <id>] [--profile <profile>] [--omit-router-file] [--dry-run] [--apply] [--config-dir <dir>] [--format text|json]
```

`sync` defaults to `opencode` and refuses unknown adapters. Sync validates selected locked
payloads, routes rules and stages regular files under the state folder without reading installed
configuration. `--apply` reconciles one adapter configuration root and honors `integration.mode`
(`symlink` default or `copy`). `--config-dir` requires `--apply`. Dry-run writes nothing.

OpenCode output: `<state>/staging/opencode`. Apply root: `--config-dir`, `XDG_CONFIG_HOME/opencode`,
`$HOME/.config/opencode`. `symlink` links managed leaves to state-owned backing files under
`<state>/native/opencode/applied/<pair-identity>/`. `copy` writes regular files. Preserves unrelated
JSONC/mode, refuses collisions/link or backing drift, removes only unchanged stale output, commits
schema 2 receipt last. Real apply prints reload/MCP notice. See [OpenCode guide](dev/OPENCODE.md).

### Shared mutation and root selection

Rule, agent, MCP, skill, scope, profile, declaration and lock mutations share preflight,
confinement, final-symlink refusal, Markdown budgets, directory locking and fail-fast body-free
reporting. `--dry-run` creates no directories, locks, staging or files. `--root <dir>` selects an
explicit harness containing `chameleon.yaml` without fallback; otherwise Chameleon finds the nearest
manifest upward without scanning home/repositories. Exits: `0` completion/preview, `1` conflict,
`2` invocation, root selection or incomplete I/O with partial commit.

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
non-overlapping; present roots must be real directories and unresolved or
escaping links report without outside reads. `markdown.max_lines` defaults to
`300`: positive integers set source/generated ceilings, explicit `null` disables
only those ceilings while keeping schema, path, metadata, identity, ownership
and lock checks. Overrides map exact harness-relative paths to positive ceilings,
validated even when disabled and imposed only when global ceilings are enabled;
physical lines count CRLF as one terminator with no phantom final-newline line.

### Report and exit contracts

Diagnostics contain stable `code`, `severity`, harness-relative `path`, optional
`line`/`column`, `message` and `fix`, sorted deterministically and never echoing
raw YAML, unknown values, credential URLs, MCP literal/prefix or environment
values. Text outputs `Errors (N):` and `Warnings (N):`; JSON has snake_case
`errors`/`warnings` arrays with `code`, `severity`, `path`, `location`,
`message`, `fix`. Warnings are separate; drafts/deprecated/unknown concepts are
inactive warnings, OKF advisories are not profile errors, and missing, stale,
duplicate, orphan or drifted lock entries are errors.

| Exit | Meaning |
| --- | --- |
| `0` | Validation completed with no errors; warnings may be present. |
| `1` | Known manifest, resource, path or policy findings including missing sources. |
| `2` | Invalid invocation/root selection, cancellation, read failure or incomplete output I/O. |

Invocation, root-selection, read and output errors write a concise `Error:` line
to stderr without partial report content.

### Schemas and editors

`schemas/chameleon.schema.json` is the canonical draft 2020-12 manifest schema;
`schemas/mcp-server.schema.json` references canonical `mcp_server`;
`schemas/skills-lock.schema.json` describes the generated lock. Shared
definitions are referenced relatively, embedded in the CLI and validated with
external schema loading disabled. Modelines and `$schema` comments are hints
only. Generated YAML uses a release-tag or immutable-commit raw schema URL,
never main/latest. Editors associate `chameleon.yaml` with
`schemas/chameleon.schema.json`, standalone MCP files with
`schemas/mcp-server.schema.json`, and `chameleon.skills.lock.json` with
`schemas/skills-lock.schema.json`; build verifies identical schema bytes and
never fetches URLs in generation or validation.

## Development commands

Pinned tool setup and quality gates live in
[local quality setup](dev/LOCAL_QUALITY_SETUP.md) and
[quality gates](dev/QUALITY.md); contribution setup and recipes are in
[CONTRIBUTING](../CONTRIBUTING.md). Build with `just build`, test with
`just test` and run both lint gates with `just lint`. Process entrypoints live
in `cmd/`, domain policy and use cases under `internal/`, schemas under
`schemas/` and public-boundary suites under `test/`. The independent pnpm
documentation workspace under `website/` owns its recipes, preview and
deployment checks in [documentation website](../website/docs/DOCUMENTATION_WEBSITE.md).
