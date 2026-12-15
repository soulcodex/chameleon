# Authoring Safety

## Filesystem guarantees and limits

Use standard os.Root-based separate source/native roots, which confine path
resolution without EvalSymlinks-then-open races. Current mutator support sets a
Go 1.25 minimum API floor, but pin a supported current Go patch in Slice 02.
Read regular files or contained relative symlinks. Mutations refuse final
symlinks/non-regular targets and replace ordinary files via an exclusive
same-directory temporary, file sync and Root.Rename. Preserve content outside
owned ranges and ordinary permission bits. Ownership, ACLs/xattrs and hard-link
identity are outside the replacement promise. Root confinement is not a mount,
device or adversarial same-user sandbox.

The supported commit context is local Darwin/Linux filesystems and a single
operator with no uncooperating concurrent editor. Check snapshots immediately
before replacement and stop on observed drift. Acquire a nonblocking advisory
directory lock on an existing opened root handle through maintained x/sys/unix
before reading the mutation snapshot. This creates no lock file. For two roots,
acquire in stable order and stop before content writes if either lock fails or
is unsupported. Hold handles through commit. Check/dry-run/doctor do not lock.
For absent init/apply roots, complete preflight first, create exclusively, then
lock before content writes. Failure may leave an empty newly created directory
and must report it. No lock-file fallback, cross-host/network-filesystem
guarantee or manual-editor exclusion. This serializes cooperating mutators on
supported local filesystems but cannot provide multi-file atomicity or prevent
arbitrary editor races. No cross-root atomicity is claimed. Tests must prove
these bounded promises, not broader filesystem isolation. A validation failure
changes no canonical harness, lock, installed payload or native content.
Explicit acquisition may write only private operation scratch before payload
validation. Other offline authoring/check/dry-run paths create no
validation-failure output. Source, native and staging roots must not overlap in
a way that permits native apply to overwrite canonical inputs.

## CLI and behavioral contracts

The following is the accepted M1 command surface, not a shipped CLI. All
mutators accept --dry-run. Offline authoring/sync dry-run creates no
directories, staging, receipts or locks. Explicit remote skill-install/update
dry-run may use bounded private acquisition scratch and network to validate
payloads, but never changes manifest, lock, canonical payloads or native output.
Reports distinguish those scratch/network effects, and do not claim remote
inspection is offline. Global --root selects the personal harness explicitly
when needed. Text is human-readable, JSON reports are stable and contain no
resolved secrets.

| Command | Owned behavior |
| --- | --- |
| `chameleon init [path] [--omit-router-file]` | Initialize a harness, preserve existing AGENTS, create minimal AGENTS if absent and record file/inline router mode. No native config activation |
| `chameleon rules add <name> [--path=<dotted-nesting>] [--format markdown]` | Create only <container>/<nesting>/<name>.md, register its container-relative path. Default anti-slop is rules/anti-slop.md, go --path=ddd is rules/ddd/go.md. Conflicts fail before mutation |
| `chameleon rules delete <name> [--path=<dotted-nesting>]` | Resolve within the same manifest container, remove exactly the owned registered rule and membership, update local routing. No outside/unrelated/native deletion |
| `chameleon rules sync [--path=<dotted-nesting>]` | Reconcile valid sources/membership only in the configured container or selected nested subtree. No outside/old-root scan, all-repo adoption or silent frontmatter conversion |
| `chameleon agent add <id>` | Create `<agents-container>/<id>.md` (default agents/<id>.md), id metadata and container-relative membership. Duplicate id anywhere in managed agent scope errors, even under another filename |
| `chameleon agent delete <id>` / `agent sync` | Remove/reconcile the registered agent source and membership safely. No five-role whitelist or inferred model/permissions |
| `chameleon mcp add <id> --file <definition.yaml>` / `mcp delete/list/enable/disable [id]` | Edit portable definitions and explicit enablement only. New servers are disabled by default. Never start, connect or authenticate a server |
| `chameleon skill install <source> --skill <path> --scope <scope> [--ref <ref>]` | Add/install selected remote skill bundles using Go-native HTTPS, record exact revisions/content in one lock. add is an alias, --all or TTY selection handles multi-skill sources |
| `chameleon skill install --locked [--scope <scope>]` | Restore exact locked payloads, never resolve latest as a fallback |
| `chameleon skill import --path=<directory> --scope <scope>` | Copy one explicitly selected existing skill tree into managed scope, preserve original and metadata. No native ownership adoption |
| `chameleon skill list/inspect/enable/disable/move/remove ...` | Inspect/manage selected scope/id, organization and enablement. delete aliases remove. Only unchanged owned downloaded files may be removed |
| `chameleon skill check-updates` / `skill update [<scope/id>] [--scope <scope>|--all]` | Explicitly inspect/apply newer declared-source revisions. Network is isolated to those commands, local edits block replacements |
| `chameleon skill scope add/delete/list` / `skill profile add/delete/list` | Declare generic scope roots and composition such as shared+work or shared+personal in chameleon.yaml |
| `chameleon skill sync [--profile <name>]` / `skill lock` | Offline verified organization/profile staging and controlled local-lock refresh. No implicit latest, remote relock, source metadata rewrite or native apply |
| `chameleon skill recover-metadata <scope/id> --source <repo> [--ref <ref>]` | Explicit candidate-source verification before recovering provenance, not a credentialed scan or guessed origin |
| `chameleon sync [--adapter opencode] [--profile <name>] [--omit-router-file] [--dry-run]` | Reconcile canonical routing and the locked selected skills profile and render a proposed native view into owned staging. No changes to installed OpenCode by default |
| `chameleon sync --adapter opencode --profile <name> --apply [--config-dir <path>]` | Explicitly apply a validated native plan to the selected current-user OpenCode config root. Warn that enabled MCP entries can cause OpenCode itself to start/connect |
| `chameleon check [--format text|json]` | Offline read-only aggregate validation. No repair, writes, subprocesses, network, credential-value lookup or OpenCode invocation |
| `chameleon doctor ...` | Alias of check using the same engine and semantics, not an independent diagnosis/repair implementation |
| `chameleon version` / `--version`, `help` | Product identity and discoverable command/flag contracts |

Rule --path parsing maps safe lower-case dotted segments only to nested
directories inside the manifest-selected container. The separate positional name
supplies the leaf and .md is appended once. Reject empty/dot/traversal segments,
separators/absolute paths, unsupported formats, reserved control names and
case-colliding outputs before writes. The shared resolver adds the configured
container once, not a separately editable rules/ prefix. Agent/MCP IDs retain
their documented lower-case portable syntax, not native lossy normalization.

Source/manifest mutations use one bounded write plan: parse and validate every
proposed file/budget/conflict before the first content write, then commit owned
changes in deterministic order. The owner selected
**fail fast with no automatic rollback**. On the first I/O failure/cancellation,
stop further changes and report committed, failed and remaining actions without
file contents or secret values. Single-file replacement is not a
multi-file/crash-atomic transaction. A partial manifest/source/router/native
state requires explicit re-read and reconciliation, never guessed resumption,
rollback or blind cleanup. Check reports current inconsistencies, and sync may
recompute only an otherwise valid selected scope. A crash before native receipt
completion may require manual ownership reconciliation. Do not persist a
transaction journal/private-config preimages or invent an automatic recovery
framework. Check/doctor and offline dry-run create no staging, temporary,
receipt or lock files. Explicit remote acquisition dry-run has only the
documented private scratch/network allowance, never protected-content writes.
Preserve unrelated text/files/settings and reject observed changed bases before
replacement. External editors must not modify the affected files while a
mutation is committing, because portable APIs cannot guarantee compare-and-swap
protection against an uncooperating writer. Sync removes stale missing-file
membership only when reconciling its declared resource scope, never by deleting
other source files. Ordinary broken Markdown knowledge links stay advisories.
Directly edited source/frontmatter is authoritative for its fields, not
overwritten from a stale manifest copy.

### Lazy router and AGENTS bootstrap

Canonical filename is **ROUTER.md**. The earlier ROUTE.md spelling is treated as
a typo, not a second output or compatibility alias. File mode writes a compact
table of rule path/description, when to load and when not to load, with stable
relative paths. It does not inline rule bodies, agent prompts or skill content.

Add exactly one section between recognizable Chameleon markers in current
AGENTS. Its file-mode text instructs an agent to read ROUTER.md, resolve paths
from the harness root and load only applicable guidance. Preserve every byte
outside the owned section where possible. If AGENTS is absent, create a minimal
heading and this reference. If it is empty, do not introduce a full opinionated
system prompt.

--omit-router-file persists router.mode inline and inserts the table in the
owned AGENTS section, not a reference to a nonexistent file. Switching modes
updates the owned section without duplication. Remove a former ROUTER file only
when ownership/content proves it is Chameleon's unchanged output. Unmanaged
files, duplicate/malformed markers and concurrent modifications produce a
conflict before writes. No global instruction that eagerly imports
rules/**/*.md.

Applicability lives in rule metadata and is human-authored context, not
executable expressions. Unless/skip criteria are explicit and shown beside when
criteria. Active rules need meaningful applicability and description.
Draft/deprecated rules are not silently advertised as active. Check validates
structural reachability and routing metadata, not whether an LLM actually obeyed
the guidance.

### MCP registry and environment references

Model placement and protocol separately. M1 manages stdio client-launched
commands and remote Streamable HTTP endpoints. A local network service can still
be a Streamable HTTP endpoint. The alias http is normalized only through a
documented explicit binding, not guessed from a URL. Legacy HTTP+SSE can be
represented as unsupported, but OpenCode export fails explicitly rather than
silently coercing it to remote or using protocol legacy as a transport selector.

Commands use argv arrays and an optional owned cwd, not shell interpolation.
EnvRef is a portable structured value, for example
`{ env: MCP_TOKEN, prefix: "Bearer " }` for a credential-bearing header. The
adapter emits the literal native expression `Bearer {env:MCP_TOKEN}`. Do not
persist expanded values in canonical files, outputs, receipts, reports or logs.
Nonsecret literal values such as LOG_LEVEL may be supported explicitly. Reject
literal credentials in known secret fields, URL userinfo and configured
credential positions, while not pretending this is a complete secret scanner.

Check validates declaration/transport/auth/env-reference syntax, required
variable names and duplicates. For enabled entries, missing required environment
names are errors in the current validation context. For disabled entries they
are reported without requiring secrets for every machine or CI. Never print
values. Presence in Chameleon's environment does not prove availability in a
separate OpenCode process. No automatic .env loading or reading stored OAuth
credentials.

New MCPs stay disabled. Remote OAuth defaults are preserved unless the user
explicitly selects header/API-key authentication. No blanket oauth:false.
Changing registry enablement does not call OpenCode or start anything. --apply
is an explicit native configuration effect whose consumer may
reload/start/connect automatically. Chameleon does not promise to supervise,
deduplicate or share MCP processes in M1. Docker/Compose/Testcontainers and
connection health belong to a later decision, not a hidden side effect.

## Check/doctor report and selected acceptance scenarios

Exit 0 means no errors, 1 means policy/resource validation findings and 2 means
invalid invocation or incomplete I/O validation. Warnings are separate. JSON
uses stable diagnostic code, severity, relative resource path/location, message
and actionable fix, never secret values. Sort deterministically. Do not write
“fixed” output or mutate on check. --dry-run on a mutator is also read-only.

Required distinct scenarios, assigned to slices and tested at the smallest
proving layer:

- Valid empty/new personal config repo, existing AGENTS, and explicit root
  discovery. Manifest init and router creation preserve unrelated source.
- Markdown defaults to 300 when omitted, exact-limit/one-over and physical
  count including frontmatter. Explicit max_lines null allows oversized source
  and generated Markdown, while other invalid manifest/resource inputs still
  fail with no writes. Re-enabling restores override/default enforcement.
- Default/custom rule container, leaf plus dotted nesting, single-prefix
  membership and reserved/traversal/case/within-harness symlink escape errors,
  duplicate rule paths and duplicate agent ids across filenames.
- File router, inline router, repeated sync, mode changes, missing AGENTS and
  malformed/unmanaged markers. No duplicate section or eager full-guidance
  injection.
- External file edits reflected by resource sync, stale membership
  reconciliation, missing declared files, unknown preserved OKF keys and draft
  versus active metadata. No full-OKF attestation claim.
- Local/remote MCP definitions, EnvRef literal output, missing active
  environment names, literal-secret rejection, disabled default and unsupported
  SSE diagnostics. Check starts no subprocess and sends no network request.
- M1 skill acquisition/inspection/removal, generic scope/profile isolation,
  latest versus locked revision, one lock across all scopes, local-edit
  conflicts, complete resource integrity, unsafe payload denial and no
  Node/external helper. Offline sync/check never fetch, remote dry-run touches
  scratch only, native activation remains explicit.
- OpenCode V2 translation, unrelated JSONC preservation, selected-target
  conflict/drift and native apply partial-failure reporting. No silent overwrite
  or startup during a check.
- Actual binary operation without Node/Bash/jq/yq/Go on PATH for Chameleon-owned
  operations. No Agentic legacy acceptance requirement.
