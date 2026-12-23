# Setup examples

Use this reference for init, rules, agents, MCP declarations, scopes, profiles,
and local skills. Follow the main skill boundaries and authority loop. Commands
use literal example values. Replace them with approved values. Never put secret
values in commands, files, or reports.

## 1. Initialize and author the manifest

Preview init. Ask authority before the apply.

```text
chameleon init my-harness --dry-run
chameleon init my-harness
chameleon --root my-harness check --format text
```

`init` accepts a positional path, `--root <dir>`, or the current directory. Do
not combine a positional path and `--root`. It never searches parent
directories. It never adopts existing rules, skills, or adapter settings.

Default router mode is `file`. It writes `ROUTER.md` and one owned section in
`AGENTS.md` between managed markers. It preserves bytes outside those markers
and existing line endings. Missing `AGENTS.md` gets a minimal heading and the
owned section. `--omit-router-file` embeds routing in `AGENTS.md` and writes no
`ROUTER.md`. Default integration mode is `symlink`. `copy` is the explicit
alternative.

A fresh manifest has these fields and defaults. Keep its generated
`yaml-language-server` modeline pinned to the immutable schema source.

```yaml
api_version: chameleon.soulcodex.link/v1alpha
markdown: {max_lines: 300}
router: {mode: file}
integration: {mode: symlink}
locations:
  rules: {folder: rules, entries: []}
  agents: {folder: agents, entries: []}
  skills:
    folder: skills
    default_profile: default
    scopes: {shared: {path: shared}}
    profiles: {default: {scopes: [shared]}}
    entries: []
  adapters: {folder: adapters, entries: []}
  state: {folder: .chameleon}
mcp: {servers: []}
```

Init creates an empty version 1 `chameleon.skills.lock.json`. It adds the state
folder to `.gitignore` when needed and preserves existing content. Only needed
directories are created. No native tool is activated.

Edit the authored manifest for a deliberate ceiling change. A positive integer
sets the global limit. `null` disables only Markdown line ceilings. Schema,
path, metadata, identity, ownership, and lock checks remain active.

```yaml
markdown:
  max_lines: null
  overrides:
    guidance/prose/style.md: 40
```

`overrides` maps exact harness-relative paths to positive ceilings. Each
override is validated even when the global ceiling is disabled. It is imposed
only when global ceilings are enabled. Do not disable a ceiling to hide a
finding. `init --dry-run` previews without directories, locks, staging, or
files.

Changing `folder` changes resolution only. It moves no files, imports no old
sources, and adopts no old receipts or lock entries. Stop for a separate
migration decision before changing a nonempty configured container.

## 2. Add rules when wanted

Rules are optional authored Markdown `Guidance` sources. Preview add. Apply
with authority. Edit the draft. Reconcile it.

```text
chameleon --root my-harness rules add go --path writing --format markdown --dry-run
chameleon --root my-harness rules add go --path writing --format markdown
```

This writes `rules/writing/go.md` and registers `writing/go.md`. `--path` is
directory-only lower-case dotted nesting. `team.writing` maps to
`rules/team/writing/go.md`. The positional name is the leaf stem.
`--format markdown` is the add source format only, not a report selector.

Edit the authored file to complete the active rule.

```markdown
---
type: Guidance
status: stable
description: Keep technical prose short and direct.
x-chameleon-when:
  - Editing documentation or code comments
x-chameleon-unless: []
---
Use short sentences and active voice.
```

Draft, deprecated, and unknown statuses stay inactive with warnings. Active
rules also need `type: Guidance`, a meaningful description and body, and
meaningful `x-chameleon-when` entries. Preview and apply reconciliation after
edits. Use `--path` for one subtree, or omit it for the configured container.

```text
chameleon --root my-harness rules sync --path writing --dry-run
chameleon --root my-harness rules sync --path writing
```

Sync registers valid selected `Guidance` sources and prunes missing membership
after a valid proposed view. It refreshes routing without rule bodies. Invalid
or plain selected Markdown blocks the reconcile without partial writes.
Unselected membership and bytes remain. A no-op sync does not reserialize.

```text
chameleon --root my-harness rules delete go --path writing --dry-run
chameleon --root my-harness rules delete go --path writing
```

The delete removes one registered rule with authority. Parent directories and
unrelated files remain. Skip rules when none are wanted. A skip is valid.

## 3. Add agents when wanted

Agents are optional canonical Markdown files. They are not routing entries.
Agent mutations leave `AGENTS.md` and `ROUTER.md` byte-unchanged.

```text
chameleon --root my-harness agent add reviewer --dry-run
chameleon --root my-harness agent add reviewer
```

This writes `agents/reviewer.md` under `locations.agents.folder` and registers
it. Use one unique, literal, portable lower-case `id`. IDs start with a letter
and use lower-case letters or digits in groups separated by `-` or `_`. The
ids `index` and `log` are rejected. Edit the draft to complete the active role.

```markdown
---
type: Agent
id: reviewer
status: stable
description: Review planned changes for correctness and safety.
---
Review the requested change. Report concrete findings with file paths.
```

`add` creates a minimal draft. Active stable agents need a meaningful
description and nonempty body. Draft, deprecated, and unknown statuses warn and
stay inactive. Preview and apply sync after edits.

```text
chameleon --root my-harness agent sync --dry-run
chameleon --root my-harness agent sync
```

Sync scans the configured agent container. It registers valid canonical paths
by frontmatter `id`, even when the filename differs. It prunes missing
membership before profile validation. Invalid, duplicate, or incomplete active
sources refuse without partial writes. It adopts no unrelated files. Delete
resolves one registered source by frontmatter `id`.

```text
chameleon --root my-harness agent delete reviewer --dry-run
chameleon --root my-harness agent delete reviewer
```

Remove one agent with authority. Skip agents when none are wanted. A skip is
complete and valid.

## 4. Declare MCP servers when wanted

MCP declarations are optional. Chameleon never starts, connects to,
authenticates, or probes a server. It never requests, expands, or resolves a
secret value. New declarations are stored `enabled: false`, even when the
imported file sets `enabled: true`. The imported file is not rewritten. Create
one harness-relative YAML server object.

```yaml
transport: stdio
command: ["example-mcp", "--stdio"]
cwd: .
environment:
  LOG_LEVEL:
    literal: info
  API_BASE_URL:
    env: EXAMPLE_API_BASE_URL
```

`stdio` needs a nonempty command argument list. The first element names the
executable. Values are not shell-expanded. `cwd` is `.` or a contained existing
harness-relative directory. `environment` and top-level `headers` use
structured environment references or explicit nonsecret literals.

For `streamable-http`, set `url` and optional `headers`. Set `auth` to absent,
`mode: oauth`, `mode: none`, or `mode: headers`. Credential-bearing
`auth.headers` use structured environment references only, such as
`Authorization: {env: EXAMPLE_MCP_TOKEN, prefix: "Bearer "}`. Never put a
literal credential in a header or environment field. Remote URLs are absolute
HTTP or HTTPS URLs without userinfo. Never ask for a value. Ask only for a
declared environment variable name. Preview add and apply with authority.

```text
chameleon --root my-harness mcp add example-stdio --file imports/example-stdio.yaml --dry-run
chameleon --root my-harness mcp add example-stdio --file imports/example-stdio.yaml
chameleon --root my-harness mcp list --format text
```

`mcp add` reads one explicit harness-relative YAML file. It refuses absolute
paths, traversal, escaping links, external hints, and URL fetching. A supplied
`id` must match the command id. `mcp list [id]` shows only id, transport, and
enabled state in authored order.

`check` validates MCP syntax and environment-name presence only. It does not
probe network or server health. An enabled declaration with a missing name is
an error. A disabled declaration with a missing name is a warning. Plain
non-loopback HTTP warns without network testing.

Preview and apply `mcp enable`, `mcp disable`, or `mcp delete` for
`example-stdio` with authority. Enabling a missing environment reference
conflicts. Disabling or deleting an enabled declaration repairs that state.
Same-state toggles and absent-id deletes are byte-exact no-ops. Enablement is
authored intent. With the OpenCode adapter, a real apply or reload can start
or connect enabled MCP servers. Skip MCP when none are wanted. A skip is valid.

## 5. Organize scopes and profiles when needed

Scopes and profiles are optional. Init declares scope `shared` at `shared`,
profile `default` with `[shared]`, and `default_profile: default`. IDs are
generic portable lower-case values. Scope and profile changes use these forms.

```text
chameleon --root my-harness scope add work --path work --dry-run
chameleon --root my-harness scope add work --path work
chameleon --root my-harness skill-profile add work --scopes shared,work --dry-run
chameleon --root my-harness skill-profile add work --scopes shared,work
```

`scope add` creates no directory and scans nothing. The path is relative to
`locations.skills.folder`. Duplicate, unknown, or overlapping roots conflict.
`scope delete` removes only an unreferenced definition and leaves files.

Profiles compose declared scopes without precedence. Duplicate, unknown, or
repeated scopes conflict. Two enabled entries that export the same skill ID
into one selected profile collide before writes. Deleting the default profile
refuses. To choose another default, declare the profile, edit
`locations.skills.default_profile` in the authored manifest, and run `check`.
Profiles do not activate native tools. A skip is valid.

## 6. Add local skills and refresh the lock

Every skill tree needs one regular root `SKILL.md` with a YAML mapping. The
mapping needs meaningful string `name` and `description`. Unknown metadata,
bytes, and modes are preserved. Shared Markdown ceilings apply. Chameleon never
executes payload resources.

Use `skill declare` for an existing tree inside a declared scope root.
`--path` is relative to that scope root. `--destination` is optional.

```text
chameleon --root my-harness skill declare local-note --scope shared --path local-note --dry-run
chameleon --root my-harness skill declare local-note --scope shared --path local-note
```

Use `skill import` to copy one explicit external directory offline. The
original stays unchanged. The path accepts the invocation directory as its
base. The default ID is the directory basename. Pass `--id` when the basename
is not portable or another ID is wanted.

```text
chameleon --root my-harness skill import --path ./examples/my-skill --scope work --id local-note --dry-run
chameleon --root my-harness skill import --path ./examples/my-skill --scope work --id local-note
```

Query declared skills offline with `skill list` or `skill inspect`. These
commands write nothing. After an intended edit to a declared local source,
refresh the lock explicitly. Preview first. Apply only with authority.

```text
chameleon --root my-harness skill lock --dry-run --format text
chameleon --root my-harness skill lock --format text
```

`skill lock` is offline. It generates a missing lock for local-only or empty
harnesses. It refreshes validated local payload resolutions and changed local
source intent. It preserves matching remote pins unchanged. It refuses changed
remote declarations, selectors, or installed digests. It also refuses missing
remote evidence, orphan remote entries, and invalid or duplicate lock bytes
without overwriting them. It is not a remote update command.

Never hand-edit `chameleon.skills.lock.json` or `skills-owned.json`. For
GitHub install, locked restore, update, removal, move, and repair, read
[skill lifecycle](skill-lifecycle.md).
