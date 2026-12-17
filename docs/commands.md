# Command Reference

## Chameleon CLI

Chameleon manages a portable personal agent-harness repository from one
`chameleon.yaml` manifest.

### Help

```bash
chameleon --help
chameleon help
```

Help writes usage and available commands to stdout and exits `0`.

### Version

```bash
chameleon version
chameleon --version
```

Both forms print one line: `chameleon <version> (<source>)`. Local builds
inject the `VERSION` file value and source `dev`.

### Initialize a harness

```bash
chameleon init [path] [--root <dir>] [--omit-router-file] [--dry-run] [--format text|json]
```

`init` initializes one harness directory. The positional `path` selects the
target explicitly. Otherwise `--root <dir>` or the current directory selects
it. Supplying both a positional path and explicit `--root` is an invocation
error. `init` never searches ancestor directories or initializes a different
harness.

An existing `chameleon.yaml` always conflicts, including with `--dry-run`. An
existing lock, malformed managed AGENTS markers, unmanaged or edited
`ROUTER.md`, an edited inline routing table whose payload no longer matches its
recorded digest, non-regular targets, final symlinks, and over-budget proposed
Markdown also conflict before content writes. The target root must be a real
directory or absent beneath an existing real parent directory. Missing parents
are not created. Existing unrelated files are preserved.

A fresh harness receives:

- `chameleon.yaml` with `api_version`, `markdown.max_lines: 300`, the selected
  `router.mode`, nested `locations` defaults with empty entries, shared and
  default skill intent, and the current empty `mcp.servers: {}` shape.
- An empty `chameleon.skills.lock.json`.
- A minimal `AGENTS.md` when absent, or one owned routing section between
  `<!-- chameleon:router:start -->` and `<!-- chameleon:router:end -->`. Bytes
  outside that section and existing line endings are preserved.
- `ROUTER.md` in file mode, or the same table inside the owned AGENTS section
  when `--omit-router-file` selects inline mode. The owned section records the
  generated output digest for later safe refresh and mode switching.
- The selected state-folder ignore entry in `.gitignore` while preserving
  existing content.

Only needed directories are created. Init does not scan or adopt existing
rules, skills, or adapter settings, and it does not activate native tools.
`--dry-run` validates and previews the complete plan without creating
directories, locks, staging, or files.

Generated YAML starts with a version-pinned schema modeline. Release builds
derive a strict `vX.Y.Z` schema tag from `VERSION`. Build channel metadata is
explicit, so a development build with a semantic `VERSION` never emits a
release tag on its own. Explicit development builds inject an immutable full
commit through `CHAMELEON_SCHEMA_SOURCE_REF`, which `just build` verifies as a
local commit whose canonical `schemas/` suite bytes match the source being
built. A dev build without configured immutable schema identity refuses `init`
and `init --dry-run` before locks or writes. Help, version, `check`, and
`doctor` remain available without schema identity. No runtime Git or network
schema fetch is used.

Init reports `conflicts`, `proposed`, `committed`, `failed`, and `remaining`
actions with action kind and harness-relative path. It never prints file
bodies. JSON output uses snake_case keys including `dry_run`. Exit `0` is a
completed init or dry-run preview, exit `1` is a known preflight or ownership
conflict, and exit `2` is an invocation error, unconfigured or invalid schema
identity, or incomplete I/O including a partial commit. A partial or failed
commit renders its committed, failed, and remaining state before the concise
`Error:` line. Per-file replacement is not multi-file or crash atomicity.
Failed operations stop without rollback and do not restore stale preimages.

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
read `.env` or OAuth stores, or resolve credential values.

`--format` defaults to `text` and accepts `text` or `json`.

### Rule sources

```bash
chameleon rules add <name> [--path <dotted>] [--format markdown] [--dry-run]
chameleon rules delete <name> [--path <dotted>] [--dry-run]
chameleon rules sync [--path <dotted>] [--dry-run]
```

Rules resolve once through `locations.rules.folder`. The positional `name` is
the leaf stem and `--path` is directory-only lower-case dotted nesting:
`add anti-slop` writes `rules/anti-slop.md` and registers `anti-slop.md`; with
`folder: guidance`, `add go --path=ddd` writes `guidance/ddd/go.md` and
registers `ddd/go.md`. Invalid names, reserved/case-colliding paths, existing
targets or registrations, and non-Markdown `--format` values refuse before
writes. `--format markdown` is the add source format, not a report selector.

`add` creates a minimal draft OKF Guidance source with description and
applicability placeholders, registers relative membership, and refreshes
derived routing. Drafts are reported as inactive. `delete` requires exactly one
registered regular selected source and removes only that source, its membership
and stale routing; parent directories and unrelated files stay. Missing targets
refuse instead of repairing membership.

`sync` scans only the configured container or selected `--path` subtree. It
registers valid selected Guidance sources, prunes selected missing membership
after a valid proposed view, and preserves unselected memberships and source
bytes. Invalid or plain selected Markdown blocks reconciliation without partial
writes. Active complete metadata reaches the router without bodies; draft,
deprecated and unknown statuses remain inactive. Manifest membership edits may
normalize YAML presentation while preserving semantic values, schema hints,
unrelated comments, supported styles and read-only aliases; affected aliases or
referenced anchors refuse before writes. No-op sync does not reserialize.

Rule mutations reuse bounded preflight, directory locking, snapshot checking and
fail-fast reporting. Reports list `conflicts`, `proposed`, `committed`, `failed`
and `remaining` actions without bodies; `--dry-run` creates no directories,
locks, staging or files. `--root` selects an explicit or nearest harness. Exit
`0` is success or preview, `1` a known conflict, and `2` invalid invocation,
root selection or incomplete I/O including a partial commit. `check` and
`doctor` remain offline and read-only.

Root selection:

- `--root <dir>` selects an explicit harness directory containing
  `chameleon.yaml`. A missing or invalid explicit root exits `2` and never
  falls back to another harness.
- Without `--root`, Chameleon searches the current directory and its ancestors
  for the nearest `chameleon.yaml`. It does not scan home or repositories.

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

Diagnostics contain a stable `code`, `severity`, harness-relative `path`,
optional `line`/`column` location, `message`, and actionable `fix`. Diagnostics
are sorted deterministically and never echo raw YAML snippets, unknown scalar
values, credential-bearing URLs, MCP literal values, or environment values.

Text output renders separate `Errors (N):` and `Warnings (N):` sections. JSON
output has top-level `errors` and `warnings` arrays. Every diagnostic object
uses these snake_case keys:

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

Warnings are separate from errors. Draft, deprecated, or unknown-status concepts
are reported as non-active warnings. Optional OKF advisories do not become
Chameleon profile errors. A missing lock in an otherwise valid manifest is not
an error in offline structural validation.

| Exit | Meaning |
| --- | --- |
| `0` | Validation completed with no errors. Warnings may be present. |
| `1` | Known manifest, resource, path, or policy findings, including a missing declared source. |
| `2` | Invalid invocation or root selection, cancellation, read failure, or incomplete output I/O. |

Invocation, root-selection, read, and output errors write a concise `Error:`
line to stderr without partial report content.

### Schemas and editors

`schemas/chameleon.schema.json` is the canonical draft 2020-12 manifest schema.
`schemas/mcp-server.schema.json` is a thin reference to the manifest's canonical
`mcp_server` definition. `schemas/skills-lock.schema.json` describes the
generated lock structure, and shared definitions are referenced relatively
inside the suite. The suite is embedded in the CLI and validated with external
schema loading disabled.

Editor modelines and `$schema` comments are editor hints only. They never select
CLI validation authority. Generated YAML uses a release-tag or explicit
immutable-commit raw schema URL, never a moving main or latest alias. Editors
can associate `chameleon.yaml` with `schemas/chameleon.schema.json`, standalone
MCP declarations with `schemas/mcp-server.schema.json`, and
`chameleon.skills.lock.json` with `schemas/skills-lock.schema.json`.

The canonical schema suite is embedded in the CLI. Local source verification of
an immutable commit does not publish the prospective raw GitHub URL. Chameleon
verifies identical local schema bytes at build time and does not fetch schema
URLs during generation or validation.

## Development commands

Run `scripts/setup.sh --install` once to prepare pinned tools under `.tools/`.
See [local quality setup](dev/LOCAL_QUALITY_SETUP.md) and
[quality gates](dev/QUALITY.md).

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
cmd/chameleon/main.go            process lifecycle only
cmd/di/di.go                     manual composition root
schemas/                         canonical embedded draft 2020-12 schema suite
internal/domain/                 typed paths, policies, metadata and findings
internal/application/change/     bounded mutation plans and partial results
internal/application/check/      shared offline check use case and report
internal/application/initialize/ safe init and lazy-routing updates
internal/application/rule/       rule source, membership and routing planning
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
`website/`. These repository development recipes do not install or release the
Chameleon CLI:

| Recipe | Purpose |
| --- | --- |
| `just docs-install` | Install the pinned workspace using its frozen lockfile |
| `just docs-dev` | Develop at `http://127.0.0.1:4351/` |
| `just docs-build` | Build documentation for local review |
| `just docs-check` | Run source lint, types and Astro checks |
| `just docs-preview` | Serve built documentation/search at `http://127.0.0.1:4352/` |

Run the build before the built preview. A working local preview is required
before pushing website work. Website-specific HTML/link checks and local Worker
packaging are documented in the repository file
`website/docs/DOCUMENTATION_WEBSITE.md`.
