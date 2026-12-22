# OpenCode configuration staging and apply

Chameleon's offline `sync` renders one isolated OpenCode V2 view into
`<state>/staging/opencode`, adding the configured state folder once. It never
reads or changes installed OpenCode configuration and starts no OpenCode process.
Settings come only from the manifest `locations.adapters.entries` entry with id
`opencode`, relative to `locations.adapters.folder`; absence means no policy
defaults. The accepted compatibility target is exact OpenCode 2.6.4 in
disposable Docker, not a universal 2.x or minimum-version guarantee.

## Input and selection

Sync loads one confined snapshot of the manifest, declared rules/agents,
adapter settings, root routing documents, lock and declared skill payloads.
Read-only contained source links may be read; escaping/unknown paths, case
collisions, malformed ownership and non-regular mutation targets refuse before
writes. Every rule/agent/MCP/settings preflight and selected skill check runs
before the single ordered plan commits.

`--profile` selects a declared enabled profile through the existing selection
policy. A wholly empty unconfigured skills model with no profile yields an empty
skill view instead of requiring init/lock; configured profiles require a valid
single lock and current selected entries under `EvidenceIndex`, with no relock,
latest lookup, metadata repair or lock write. Unselected valid profiles do not
need staging or refresh. Selected payloads include every regular resource byte
and executable intent; draft/deprecated content does not export.

Routing uses the existing pure planner. `--omit-router-file` persists inline
mode through the bounded manifest YAML editor; without it the manifest mode is
honored. Canonical AGENTS is preserved, and its OpenCode copy preserves every
byte outside managed routing markers while defining the concrete copied harness
root inside them. File mode includes `chameleon/harness/ROUTER.md`; inline mode
embeds its table and omits that file. Only declared active guidance is copied
under its source-relative rule container, keeping relative links within the
copied harness.

## Manifest integration policy

Top-level `integration.mode` selects explicit apply output: `symlink` or
`copy`. Omitted `integration` or omitted `mode` means `symlink`. Fresh init
scaffolds emit `integration: {mode: symlink}` explicitly. Unknown strings,
`null` and wrong types violate the strict schema before any write or target
inspection. No command flag selects integration mode and there is no unknown
mode fallback.

In `symlink` mode apply keeps the selected root, shared `agents`, `skills` and
`chameleon` parents, all payload parent directories and `opencode.json(c)` real.
Only managed leaves are symbolic links: `agents/<id>.md`,
`skills/<id>/<resource>` and `chameleon/harness/<resource>`. Every leaf stores
the cleaned absolute backing-file path under the configured state folder:
`<state>/native/opencode/applied/<pair-identity>/<native-relative-path>`. The
pair identity is the same cleaned source/target digest used by the receipt.
Backing files preserve 0644/0755 payload modes. Link permissions are not payload
evidence. Links are never directory links and backing trees are never shared
between target identities.

Only explicit apply creates or advances backing bytes. Ordinary sync continues
to stage real regular files under `<state>/staging/opencode`. Canonical edits
and staging never change applied links or backing files. Apply updates stable
pair-specific backing paths in place. There are no generations, garbage
collection or duplicate backing files in copy mode. A source or target root
move changes identity. Old receipts, links and backing trees are not discovered
or adopted.

In `copy` mode native payload files are real regular files with existing copy
behavior, and a fresh copy apply creates no backing payload. Verified
symlink-to-copy transition replaces native links with regular files first, then
removes only unchanged receipt-owned backing files and retains known empty
backing directories as owned for safe reuse. Copy-to-symlink reuses only those
owned empty directories. No directory removal or recursive cleanup is added.
Users retain the state folder while links are active. Supported link platforms
are existing Linux and macOS. No Windows or Darwin runtime guarantee is added.

## Rendered layout

```text
<state>/staging/opencode/
  opencode.jsonc
  agents/<id>.md
  skills/<id>/...
  chameleon/harness/AGENTS.md
  chameleon/harness/ROUTER.md       # file mode only
  chameleon/harness/<rule-path>     # active declared guidance
  .chameleon-staging.json           # private content-free receipt
```

`opencode.jsonc` has one absolute local instruction entry for
`chameleon/harness/AGENTS.md` and a complete ordered `mcp.servers` object. No
model, permission allow, enabled flag, `skills.paths`, prompt/permission/disable
legacy fields or scalar timeout is invented. Local MCP entries emit
`type: local`, argv `command`, resolved absolute canonical `cwd` when declared,
`environment` values and explicit `disabled`; remote entries emit
`type: remote`, `url`, `headers`, explicit `disabled` and `oauth:false` only for
explicit headers/none auth. Declared literals preserve exact strings, including
quotes, backslashes and marker-like `{env:...}`/`{file:...}` text. Because
OpenCode 2.6.4 expands env/file tokens before JSON parsing, generated config
escapes literal token opening braces as JSON Unicode escapes while only declared
EnvRef `{env:NAME}` markers remain expandable. EnvRef prefixes and generated
`$schema`, commands, URLs, `cwd` and instruction paths stay literal. Sync never
reads environment values or files. Header conflicts, unsupported transports or
unknown owned shapes refuse.

Agent files emit explicit OpenCode `name`, canonical `description`, exact
canonical body and only declared policy from adapter settings:
`agents.<canonical-id>` with `mode` (`primary`, `subagent`, `all`), `model`
(string or expanded `providerID`/`model`/`variant`) and ordered `permissions`
(`action`, `resource`, `effect` in `allow`, `ask`, `deny`). Top-level `$schema`
is accepted and emitted into a newly created config when present. Duplicate owned
keys, unknown/legacy fields, invalid types/enums, malformed JSONC or policy for
an undeclared canonical agent id refuse with fixed value-free diagnostics;
settings input bytes/comments are preserved because the file is never rewritten.

## Explicit apply and shared configuration

`sync --apply` reconciles one selected current-user OpenCode configuration root.
A relative explicit `--config-dir` resolves against the invocation directory
and is cleaned to an absolute identity. Otherwise a nonempty relative or
absolute `XDG_CONFIG_HOME` resolves against the invocation directory plus
`opencode`; empty or unset `XDG_CONFIG_HOME` uses the standard current-user home
plus `.config/opencode` on Linux and macOS. Chameleon does not use
`os.UserConfigDir` on macOS, expand arbitrary tilde syntax, inherit
`OPENCODE_CONFIG*` overrides or invent a fallback when home is unavailable.
`--config-dir` without `--apply` is invalid invocation. Missing target parents
and root are created exclusively in a finite preflighted chain; source, target
and staging overlap is refused.

Apply re-renders canonical guidance, agents and selected locked skill resources
for the actual selected root. It preserves an existing target global `AGENTS.md`
and all unrelated target files and settings. A new target creates
`opencode.jsonc`; if both `opencode.json` and `opencode.jsonc` exist, ambiguity
refuses before writes. An existing shared config keeps its mode, unknown
preferences, raw JSON numbers, comments, unrelated instruction entries,
unrelated MCP siblings and `$schema` annotation. Apply edits only one owned
absolute instruction entry and complete owned `mcp.servers.<id>` objects.
Ownership digests cover exact owned value spans excluding adjacent container
trivia, not the whole shared file. Unowned edits and comments remain clean;
changed owned values/spans, missing entries or duplicate owned identities refuse,
including equivalent human edits. A complete owned server object's interior is
owned, not a merge point for user policy.

Apply chooses layout only from manifest `integration.mode`. For symlink mode
it validates every receipt-owned native link by target-root `Lstat`/`Readlink`
only, without following it, then reads each expected backing file through a
separately confined source-root reader after checking real source parents and
regular final type. Changed or missing backing bytes/modes, retargeted, missing
or broken links, parent links, unknown links/files/empty directories, backing
directory drift and case conflicts refuse the whole plan before effects.
Unknown links in managed native trees remain errors. Apply never resolves
arbitrary link destinations or writes through a native link.

Ordered apply preparations include source routing/manifest edits and needed
private state/backing directory and file writes, then native directories,
entries and shared config edits, then verified obsolete backing-file removals,
then the final ownership receipt last. Application only combines opaque source
preparation, target and final actions. State and receipt ancestor creations are
deduplicated. Explicit source preparations can already advance existing linked
output before a later target action fails. Failure stops remaining actions and
reports exact committed, failed and remaining actions without rollback,
journal, automatic adoption or a force flag.

Additional preserved `skills` sources are never fetched or visited outside the
selected root. Confined absolute local skill sources are inspected for known ID
collisions; relative, tilde, external and URL sources remain unvisited and a
fixed warning reports that they may shadow copied skills when managed skills
exist. Known selected-root agent/skill/MCP ID collisions and file case conflicts
refuse. Agent discovery uses explicit frontmatter name else relative-path ID
across `agent`/`agents` recursively (including hidden paths) and flat
`mode`/`modes`. Skill discovery uses direct-root Markdown basenames and nested
`SKILL.md` leaf-directory IDs through depth six, stopping at `SKILL.md`, with
hidden and ignored directories excluded. Config `agents`/`agent`/`mode` keys
and legacy root `mcp.<id>` keys collide with matching IDs. Existing
`mcp.servers` shaped as a direct legacy `type: local`/`remote` server or an
enabled-only object without `type` is refused rather than migrated; unrelated
unique siblings are preserved.

## Ownership receipts and failures

Apply stores one ignored private receipt per cleaned absolute source/target pair
under the configured state folder in `native/opencode/<identity>.json`. The
identity is a length-framed SHA-256 of source and target paths. The strict JSON
schema 2 receipt stores only schema version, integration mode, identity digest,
selected config filename, selected profile, owned native payload files with
modes and SHA-256 digests, owned native directories, backing-owned directory
paths with modes, instruction identity and digest, agent/skill IDs and owned MCP
key paths with prior digests. It stores no absolute source/target paths, raw
link targets, resource bodies, config values, secrets or another skill lock.
Exact native link targets are derived from trusted source root, state folder,
pair identity and native-relative path.

Genuine schema 1 receipts are verified copy-only inputs: check and doctor
validate them read-only, and a real apply migrates them to schema 2 after
verifying old native ownership. Unknown versions/fields and inconsistent
mode/ownership combinations refuse. Malformed, mismatched or unsupported
receipts refuse without writing. A changed state folder or source identity has
no receipt at its new key, does not scan old receipts and cannot adopt matching
existing output or backing trees.

Before first apply, absent receipts and absent or unrelated selected output are
clean. Existing intended owned slots without authority are unmanaged collisions,
including unmanaged links. Apply validates all recorded owned native files,
links, directories, backing files and backing directories, and config spans
before changing them. It removes only unchanged previously owned stale native
entries or MCP objects during explicit apply, including deleted sources or
profile switches. Shared `agents`/`skills`/`chameleon` parents and the selected
root are not wholly owned even when created by apply. Fully managed guidance and
skill payload trees and known owned directories remain protected. Empty owned
native directories and retained empty backing directories may remain owned. The
shared config file is retained rather than deleted. Unmanaged or changed output
blocks the entire plan before writes.

Ordered source routing/manifest edits, needed private state and backing
preparations, target directory, link, file and config writes, verified obsolete
backing-file removals, and the final source-state receipt commit through one
ordered cross-root plan. Roots use stable nonblocking directory locks and
all-action preimage checks before content writes, then per-action rechecks.
The first I/O failure or cancellation stops remaining actions and reports
root-scoped committed, failed and remaining entries without rollback, journals
or persisted preimages. Real apply prints a fixed stderr notice that OpenCode
may reload changed settings and start/connect enabled MCPs before calling
apply. JSON stdout remains the stable mutation report. Dry-run previews the
fresh desired export and writes no target, source or receipt output.

## Selected-root check and doctor

`check` and `doctor` share one read-only engine and accept `--config-dir` for an
applied custom root; they add no adapter/profile flags. They inspect the last
acknowledged receipt-owned output and backing ownership rather than requiring
freshness after canonical edits or pending manifest integration changes. Apply
dry-run previews the current desired export. Missing or modified owned
files/links/directories/backing bytes/modes, unexpected backing entries,
malformed or mismatched receipts, selected-root path type/link/case conflicts,
config ambiguity, unsupported owned structure and unmanaged collisions are
errors. Warnings alone exit 0. Checks never follow native links to read backing
data, create directories, receipts, locks or staging files and never invoke
OpenCode, a server, model or network endpoint. They do not claim final effective
policy because other OpenCode configuration layers may take precedence.

Diagnostic paths use the stable logical `native/opencode/<selected-root-relative
file-or-key>` prefix, never an absolute home path. Messages and fixes are fixed
and value-free; config bodies, parser values, environment values and unrelated
metadata never appear. Existing portable checks remain.

## Markdown and staging ownership

Final rendered Markdown (AGENTS with its copied-root context, router, copied
rules, generated agents, skill Markdown) is checked against each originating
canonical source's effective `markdown.max_lines`/exact override. Explicit
`max_lines: null` disables only line ceilings; schema, metadata/capability,
containment, ownership and lock checks remain active. Skill `SKILL.md` metadata
is validated before export.

The sole `TreeSnapshot` preimage validates existing stage components as real
directories and files. `.chameleon-staging.json` records only schema version,
selected profile, stage root mode, receipt mode, owned file paths with SHA-256
digests and ordinary modes, and owned directory paths with ordinary modes. It
holds no full config, preimage, body or secret values. Semantically identical
valid receipts are no-ops regardless of whitespace or member order, preserving
existing receipt bytes and mode. Missing or invalid receipts, unknown files,
unknown empty child dirs and content or ordinary-mode drift of owned output
refuse before any routing, manifest or stage write while preserving existing
content. Only previously owned unchanged stale files are removed; known empty
directories remain and stay owned. A changed state folder does not scan or adopt
old state. Repeat sync preserves exact bytes/modes. Routing, manifest mode edits,
missing stage directories, stage writes/removals and the receipt-last action
commit through one preflight and fail-fast report without rollback or a
transaction framework. Owned file, directory and stage-root ordinary-mode
evidence is limited to this stage owner's output, not ACLs, xattrs, special bits
or a broader OS permission guarantee.
