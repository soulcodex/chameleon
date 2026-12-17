# Command Reference

## Chameleon CLI

Chameleon manages a portable personal agent-harness repository from one
`chameleon.yaml` manifest.

### Help and version

`chameleon --help` and `chameleon help` write usage to stdout and exit `0`.
`chameleon version` and `chameleon --version` print `chameleon <version> (<source>)`
with local `VERSION` and source `dev`.

### Initialize a harness

```bash
chameleon init [path] [--root <dir>] [--omit-router-file] [--dry-run] [--format text|json]
```

`init` initializes one harness directory selected by positional `path`, explicit
`--root <dir>`, or the current directory. Supplying both positional path and
explicit `--root` is an invocation error. `init` never searches ancestor
directories or initializes another harness.

An existing `chameleon.yaml` always conflicts, including with `--dry-run`. So do
an existing lock, malformed managed AGENTS markers, unmanaged or edited
`ROUTER.md`, an edited inline routing payload not matching its digest,
non-regular targets, final symlinks and over-budget proposed Markdown. The
target root must be a real directory or absent beneath a real parent. Missing
parents are not created and unrelated files are preserved.

A fresh harness receives:

- `chameleon.yaml` with `api_version`, `markdown.max_lines: 300`, the selected
  `router.mode`, nested `locations` defaults with empty entries, shared and
  default skill intent, and the current empty `mcp.servers: {}` shape, plus an
  empty `chameleon.skills.lock.json`.
- A minimal `AGENTS.md` when absent, or one owned routing section between
  `<!-- chameleon:router:start -->` and `<!-- chameleon:router:end -->`,
  preserving outside bytes and line endings. `ROUTER.md` is written in file mode,
  or embedded there for `--omit-router-file`, with a generated output digest for
  safe refresh and mode switching.
- The selected state-folder ignore entry in `.gitignore` while preserving existing content.

Only needed directories are created. Init does not scan or adopt existing rules,
skills, or adapter settings and does not activate native tools. `--dry-run`
validates and previews the plan without directories, locks, staging, or files.

Generated YAML starts with a version-pinned schema modeline. Release builds
derive a strict `vX.Y.Z` tag from `VERSION`, while explicit development builds
inject a full commit through `CHAMELEON_SCHEMA_SOURCE_REF` and `just build`
verifies its canonical `schemas/` suite bytes. Build channel metadata is
explicit, so a semantic `VERSION` alone never emits a release tag. A dev build
without immutable schema identity refuses `init` and `init --dry-run` before
locks or writes, while help, version, `check`, and `doctor` remain available.
No runtime Git or network schema fetch is used.

Init reports `conflicts`, `proposed`, `committed`, `failed`, and `remaining`
actions with kind and path and never prints bodies. JSON output uses snake_case
keys including `dry_run`. Exit `0` is completed init or preview, `1` a known
preflight or ownership conflict, and `2` invocation, schema identity or
incomplete-I/O failure including partial commit. A partial or failed commit
renders committed, failed, and remaining state before the concise `Error:`
line. Per-file replacement is not multi-file or crash atomicity. Failed
operations stop without rollback and do not restore stale preimages.

### Offline validation

```bash
chameleon check [--root <dir>] [--format text|json]
chameleon doctor [--root <dir>] [--format text|json]
```

`check` and `doctor` run the same offline read-only validation engine. They
read the manifest, declared rule and agent sources, declared local skill
Markdown resources, present harness `AGENTS.md` and `ROUTER.md`, readable
adapter settings, and a present `chameleon.skills.lock.json`. They do not write
files, create staging or receipts, launch processes, open network connections,
read `.env` or OAuth stores, or resolve credential values. `--format` defaults
to `text` and accepts `text` or `json`.

### Rule sources

```bash
chameleon rules add <name> [--path <dotted>] [--format markdown] [--dry-run]
chameleon rules delete <name> [--path <dotted>] [--dry-run]
chameleon rules sync [--path <dotted>] [--dry-run]
```

Rules resolve once through `locations.rules.folder`, default `rules`. Positional
`name` is the leaf stem and `--path` is directory-only lower-case dotted
nesting: `add anti-slop` writes `rules/anti-slop.md` and registers
`anti-slop.md`, and `add go --path=ddd` under `folder: guidance` writes
`guidance/ddd/go.md` and registers `ddd/go.md`. Invalid names, reserved or
case-colliding paths, existing targets or registrations, and non-Markdown
`--format` values refuse before writes. `--format markdown` is the add source
format, not a report selector.

`add` creates a minimal draft OKF Guidance source with description and
applicability placeholders, registers relative membership, refreshes derived
routing and reports drafts inactive. `delete` requires one registered regular
selected source and removes only that source, its membership and stale routing
while retaining parent directories and unrelated files. Missing targets refuse
instead of repairing membership.

`sync` scans only the configured container or selected `--path` subtree. It
registers valid selected Guidance sources, prunes selected missing membership
after a valid proposed view, and preserves unselected memberships and source
bytes. Invalid or plain selected Markdown blocks reconciliation without partial
writes. Active complete metadata reaches the router without bodies, while draft,
deprecated and unknown statuses remain inactive. Membership edits may normalize
YAML presentation while preserving values, schema hints, comments, supported
styles and read-only aliases. Affected aliases or referenced anchors refuse
before writes, and no-op sync does not reserialize.

### Agent sources

```bash
chameleon agent add <id> [--dry-run]
chameleon agent delete <id> [--dry-run]
chameleon agent sync [--dry-run]
```

Agents resolve once through `locations.agents.folder`, default `agents`. The
literal frontmatter `id` is canonical and must match
`^[a-z][a-z0-9]*([-_][a-z0-9]+)*$` without normalization. `add` derives
`<configured-container>/<id>.md`, rejects `index.md`, `log.md`, invalid or
case-colliding targets, and registers the container-relative leaf path.
`delete` resolves one registered regular existing source by frontmatter id
rather than guessed filename. `sync` scans the whole configured category,
registers valid canonical Agent paths even when filenames differ from ids, and
prunes missing membership in the proposed view before profile validation.

`add` creates only a minimal editable `type: Agent` draft with `id`, draft
status and placeholder description and body, without model, permission, system
role or role-list fields. Existing sources keep unknown metadata, body bytes and
modes. `add` refuses registered duplicate ids or a discovered alternate filename
with the same id and adopts no unrelated files. Sync refuses malformed, plain,
missing-id, invalid-id, duplicate or incomplete active sources without partial
writes. Stable/default-active Agent sources require non-whitespace description
and body. Draft, deprecated and unknown statuses remain inactive with warnings.

Agent mutations use the shared contracts below and edit only
`locations.agents.entries` through the same raw-node validator, preserving
unrelated manifest values, comments, schema hints and aliases. Affected aliases
or referenced anchors refuse before writes, and no-op sync does not reserialize.
Agents are not router entries, so agent mutations leave `AGENTS.md` and
`ROUTER.md` byte-unchanged. `check` and `doctor` remain declared-scope read-only.

### Shared mutation and root selection

Rule and agent mutations reuse bounded preflight, category confinement,
final-symlink refusal, Markdown budgets, directory locking, snapshot checking
and fail-fast reporting without bodies. `--dry-run` creates no directories,
locks, staging or files. `--root <dir>` selects an explicit harness containing
`chameleon.yaml` and never falls back when missing or invalid. Without `--root`,
Chameleon finds the nearest `chameleon.yaml` in the current directory and
ancestors without scanning home or repositories. Mutation exits are `0`
completion or preview, `1` conflict, and `2` invocation, root selection or
incomplete I/O including partial commit.

### Manifest and location defaults

The manifest discriminator is `api_version: chameleon.soulcodex.link/v1alpha`.
Location folders and their colocated options live under `locations`:

| Location | Default folder | Colocated values |
| --- | --- | --- |
| `rules` | `rules` | `entries[].path` |
| `agents` | `agents` | `entries[].path` |
| `skills` | `skills` | `scopes`, `profiles`, `default_profile`, `entries` |
| `adapters` | `adapters` | `entries[].id`, `entries[].path` |
| `state` | `.chameleon` | `folder` only |

Skill scope paths, local skill source paths, destinations, adapter settings
paths, and entry paths are relative to their owning folder or scope. Configured
category folders must be distinct and non-overlapping. Present category and
scope roots must be real directories, and unresolved or escaping links are
reported without reading outside the confined root.

`markdown.max_lines` defaults to `300` when omitted. A positive integer sets
the source and generated Markdown line ceiling. Explicit `null` disables those
ceilings only: schema, path, metadata, identity, ownership, and lock-structure
validation still apply. `markdown.overrides` maps exact harness-relative paths
to positive integer ceilings. Override values are validated even while the
global ceiling is disabled and impose a ceiling only when global Markdown
ceilings are enabled. Physical lines count CRLF as one terminator and do not
add a phantom line for a final newline.

### Report and exit contracts

Diagnostics contain stable `code`, `severity`, harness-relative `path`, optional
`line`/`column`, `message`, and actionable `fix`, sorted deterministically and
never echoing raw YAML snippets, unknown scalar values, credential-bearing URLs,
MCP literal values, or environment values.

Text output renders `Errors (N):` and `Warnings (N):` sections. JSON has
top-level `errors` and `warnings` arrays with these snake_case diagnostic keys:

```json
{
  "code": "rule.profile_type",
  "severity": "error",
  "path": "rules/example.md",
  "location": "line 1, column 1",
  "message": "Chameleon rule profile requires frontmatter type Guidance for declared rule sources.",
  "fix": "Add or update frontmatter with type Guidance, or remove the entry from locations.rules.entries."
}
```

Warnings are separate from errors. Draft, deprecated or unknown-status concepts
are non-active warnings, optional OKF advisories are not profile errors, and a
missing lock is not an offline structural validation error.

| Exit | Meaning |
| --- | --- |
| `0` | Validation completed with no errors. Warnings may be present. |
| `1` | Known manifest, resource, path, or policy findings, including a missing declared source. |
| `2` | Invalid invocation or root selection, cancellation, read failure, or incomplete output I/O. |

Invocation, root-selection, read, and output errors write a concise `Error:`
line to stderr without partial report content.

### Schemas and editors

`schemas/chameleon.schema.json` is the canonical draft 2020-12 manifest schema.
`schemas/mcp-server.schema.json` references its canonical `mcp_server`
definition, and `schemas/skills-lock.schema.json` describes the generated lock
structure. Shared definitions are referenced relatively inside the suite,
embedded in the CLI and validated with external schema loading disabled.

Editor modelines and `$schema` comments are hints only and never select CLI
validation authority. Generated YAML uses a release-tag or explicit
immutable-commit raw schema URL, never a moving main or latest alias. Editors
associate `chameleon.yaml` with `schemas/chameleon.schema.json`, standalone MCP
declarations with `schemas/mcp-server.schema.json`, and
`chameleon.skills.lock.json` with `schemas/skills-lock.schema.json`. Chameleon
verifies identical local schema bytes at build time and never fetches schema
URLs during generation or validation.

## Development commands

Run `scripts/setup.sh --install` once to prepare pinned tools under `.tools/`.
See [local quality setup](dev/LOCAL_QUALITY_SETUP.md) and [quality gates](dev/QUALITY.md).

```bash
scripts/setup.sh --check     # offline read-only pinned-tool check
scripts/setup.sh --install   # prepare pinned tools under .tools/
just setup                   # run setup script from a prepared checkout
just build                   # build bin/chameleon with VERSION/dev metadata
CHAMELEON_SCHEMA_SOURCE_REF=<full-commit> just build  # verified dev schema source
just test                    # run Go tests
just lint                    # run lint-go and lint-markdown
just lint-go                 # gofmt, go vet, golangci-lint verify and run
just lint-markdown           # rumdl check and format plus 300-line cap
just fmt-markdown            # format Chameleon Markdown with pinned rumdl
```

### Repository layout

```text
cmd/chameleon/, cmd/di/          process lifecycle and manual composition root
schemas/                         canonical embedded draft 2020-12 schema suite
internal/domain/                 typed paths, policies, metadata and findings
internal/application/change/     bounded mutation plans and partial results
internal/application/check/      shared offline check use case and report
internal/application/initialize/ safe init and lazy-routing updates
internal/application/rule/       rule source, membership and routing planning
internal/application/agent/      canonical agent source and membership planning
internal/application/source/     shared confined source snapshots and reconciliation
internal/adapters/cli/cobra/     Cobra input and exit mapping
internal/adapters/filesystem/    confined os.Root reads, locks and commits
internal/adapters/router/        lazy-routing tables and owned AGENTS sections
internal/adapters/yaml/          maintained YAML core parsing and projection
internal/adapters/markdown/      OKF frontmatter framing and metadata
internal/adapters/manifest/      manifest validation, decoding and scaffolds
internal/adapters/schema/        embedded schema compilation and validation
internal/adapters/output/        text and JSON report rendering
internal/pkg/buildversion/       injected product and schema source identity
test/                            public-boundary integration and CLI journeys
scripts/setup.sh                 local developer tool bootstrap
docs/dev/                        setup and quality documentation
```

## Documentation website development

The Chameleon documentation application is an independent pnpm workspace under
`website/`. These recipes do not install or release the Chameleon CLI:

| Recipe | Purpose |
| --- | --- |
| `just docs-install` | Install the pinned workspace using its frozen lockfile |
| `just docs-dev` | Develop at `http://127.0.0.1:4351/` |
| `just docs-build` | Build documentation for local review |
| `just docs-check` | Run source lint, types and Astro checks |
| `just docs-preview` | Serve built documentation/search at `http://127.0.0.1:4352/` |

Run the build before the built preview. A working local preview is required
before pushing website work. Website HTML/link checks and local Worker
packaging are documented in `website/docs/DOCUMENTATION_WEBSITE.md`.
