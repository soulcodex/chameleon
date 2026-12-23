# Skills Lock and Integrity Contract

This page defines the stable product contract for skill scopes, profiles,
local declarations, the single resolution lock and offline integrity findings.
`chameleon.yaml` remains the sole authoring manifest. The repository root owns one
generated `chameleon.skills.lock.json` with `schema_version: 1`, not per-scope
lockfiles or a second authoring index.

## Location and path bases

`locations.skills.folder` is the sole skills container setting. Scope paths are
relative to that container. Local `source.path` and `destination` values are
relative to the selected scope root. A remote `source.skill_path` remains
relative to the upstream Git repository and is never prefixed with harness
locations. Lock source paths and destinations stay scope-relative.

Changing the configured container changes resolution only. It never moves or
imports source trees, derives defaults from another root, or re-locks content.
Local source payloads hash from the source tree. Remote installed payloads hash
from the destination tree under the selected scope.

## Lock records and declaration digest

Lock `entries` are sorted by `scope` then `id`. Each entry records `scope`, `id`,
`declaration_sha256`, `source`, `destination` and `content_sha256`. Local sources
record `type: local` and `path`. Git sources record `type: git`, sanitized HTTPS
`repository`, upstream `skill_path`, optional `requested_ref`, and immutable full
`resolved_commit`. Lock destinations normalize to the explicit destination or
the declaration ID.

The declaration digest hashes the exact UTF-8 bytes of one compact JSON object
with field order `scope`, `id`, `source`, `destination`, and no trailing
newline. Source fields are `type`, `path` for local sources or `type`,
`repository`, `skill_path`, `requested_ref` for Git sources. An absent
`requested_ref` is omitted. `enabled`, `token_env`, `resolved_commit`,
timestamps, absolute paths and machine data are excluded from declaration
identity. Destination is the explicit scope-relative value or the ID.

The declaration digest is the lowercase SHA-256 hex digest of those bytes.
Generated version 1 lock JSON uses compact deterministic field order, explicit
empty arrays and one final newline. A no-op lock refresh preserves existing lock
bytes exactly rather than reformatting them. Unknown fields, invalid or
duplicate JSON keys, malformed records, duplicate scope/id entries and
conflicting pins fail without overwriting the existing lock.

A missing lock may be generated for local-only declarations or an empty
harness. It is never generated when remote declarations need lost immutable
evidence.

## Payload content digest

Content identity uses one versioned framed encoding rather than ambiguous string
concatenation, archive metadata or filesystem traversal order. The digest input
is:

1. The UTF-8 prefix `chameleon.skill.content.v1` followed by one zero byte.
2. Sorted relative file records ordered by path bytes.
3. For each record, path byte length as uint64 big-endian, the UTF-8 path bytes
   with slash separators, one executable flag byte, content byte length as uint64
   big-endian, and the complete file bytes.
4. The executable flag is one when any `0111` permission bit is set, otherwise
   zero.

Only regular-file payload records contribute. Directory traversal order,
non-executable permission bits and modification times do not affect the digest.
Hidden resources, binary resources and executable intent are included. A
contained relative link to a regular file contributes the resolved bytes and
executable intent at the resource-relative path. Escaping links, directory
links, special files and unsafe resource paths fail before certification or
mutation. Resource names inside a payload tree are not limited to manifest ID or
relative-path grammar. Real category and scope roots remain non-symlink
directories.

## Metadata, resources and profiles

Skill metadata is portable `SKILL.md` frontmatter, not an OKF concept. Framing
and YAML core/duplicate handling are shared with other Markdown, while
unrelated OKF type and status rules are not applied. `skill declare` requires
`SKILL.md` at the tree root with meaningful string `name` and `description`
values. Unknown metadata, body bytes, resource bytes and modes remain exact
source bytes and are never rewritten or executed. Shared Markdown ceilings apply
to payload Markdown including hidden resources, with exact harness-relative
overrides and omitted/null semantics intact. The generic check resource view
retains its separate non-hidden skill Markdown selection.

Profile selection resolves one explicit or default declared profile and returns
only its enabled entries. Enabled entries that export the same ID collide and
fail before writes rather than silently selecting the last scope. Distinct
versions of the same ID in disjoint scopes or profiles remain valid. Deleting a
default profile fails until author intent is changed explicitly.

## Scope, profile, declaration and lock commands

Scopes are generic user-defined portable IDs under `locations.skills.scopes` with paths relative
to `locations.skills.folder`, not a fixed shared/work/personal whitelist. Scope add creates no
directory or scan, and scope delete removes only an unreferenced definition without its files.
Missing or duplicate definitions, unknown scope references, overlapping scope roots, referenced
scope deletion and default profile deletion conflict before writes. Profiles list explicit scopes
without ordering override, and duplicate or unknown scopes, existing IDs and default profile
deletion conflict. Profile deletion leaves payloads and lock untouched. Lists return sorted
ID/path or ID/scope JSON arrays including empty arrays. Scope and profile edits preserve unrelated
YAML values, comments, schema-hint presence, supported styles and modes while refusing affected
aliases or shared anchors.

`skill declare` registers one existing local tree under its selected scope through confined scope
roots. It requires root `SKILL.md` with meaningful string `name` and `description` using portable
skill metadata rules rather than OKF concept rules, preserves payload bytes and modes and never
rewrites or executes resources. Escaping links, directory links, special files, unsafe names,
invalid metadata, duplicate scope/id declarations and over-budget payload Markdown conflict before
planning. Declare plans manifest then lock in one preflight and commits fail-fast without rollback.

`skill lock` generates missing locks for local-only or empty harnesses and refreshes validated
local bytes or source intent. It preserves matching remote pins unchanged and refuses missing
remote evidence, changed remote declarations, selectors or installed digests, orphan remote
entries and invalid or duplicate lock bytes without overwriting them.

## Offline query and enabled state

```bash
chameleon skill list [--scope <scope>] [--format text|json]
chameleon skill inspect <scope/id> [--format text|json]
chameleon skill enable <scope/id> [--dry-run] [--format text|json]
chameleon skill disable <scope/id> [--dry-run] [--format text|json]
```

`skill list` and `skill inspect` are offline read-only queries over the confined manifest,
lock and payload scans. They never write, lock, fetch, resolve credentials, inspect environment
values or require a skill profile. `skill list` returns deterministic `scope`/`id` ordered entries
with enabled state, declared source, destination, resolved payload path, lock presence/validity,
lock evidence provenance, drift and the existing snapshot findings. `--scope` filters entries and
an undeclared scope is a conflict. `skill inspect` adds the selected entry's resolved
source/installed path, complete lock evidence, sorted resource paths with executable intent and
current per-entry findings. Outputs contain no payload bodies, source metadata values or
credential references; list returns JSON `entries` and inspect returns one `entry` with
`resources` and `errors`/`warnings` findings, retaining the existing exit policy.

Entry conditions reuse lock and scan diagnostics: `current` has matching lock evidence and
validated payload digest, `missing` has an absent resolved payload path, `unlocked` lacks usable
lock or selected lock entry evidence, `drifted` has locked content differing from the scanned
payload digest, `stale` has declaration or pin mismatch, and `invalid` has unusable lock or
payload evidence. Query never repairs these conditions.

`skill enable` and `disable` edit only the selected declaration's `enabled` YAML scalar while
preserving installed payload bytes and modes, lock bytes and ownership receipt bytes and modes.
The same effective state is a byte-exact no-op, including omitting `enabled` where the default
matches. `--dry-run` proposes the manifest replacement without writes. Toggle never silently
relocks drift, never claims readiness and refuses missing declarations or affected YAML aliases;
explicit later execution may observe the changed enabled intent without changing payload or lock.

## Local refresh and remote preservation

`skill lock` refreshes validated local payload resolutions and changed local
source intent. Before writing, it proves every remote declaration has a matching
lock entry, immutable full revision, consistent exact commit selector when the
selector is a full commit ID, and unchanged installed content digest. Valid
remote entry values are preserved exactly. Local relock never derives a revision
from frontmatter, rewrites changed remote content, or prunes an orphan remote
lock entry. Offline validation does not authenticate branch or tag history and
makes no such claim.

Explicit managed relocation and offline selected-profile staging are defined in
[skill organization](SKILLS_ORGANIZATION.md).

`check` and `doctor` share one read-only offline snapshot and report missing,
stale, duplicate, orphan and drifted lock entries plus full skill payload
metadata, resource and Markdown policy findings. They never write, lock, look up
credential values, launch processes, fetch URLs or execute payload resources.
Fatal I/O remains distinct from known content-free findings.

## Ownership receipt

One derived `skills-owned.json` lives under the resolved `locations.state.folder`,
default `.chameleon/skills-owned.json`. It records schema version 1, the
normalized selected harness root, and for each owned scope/id entry the exact
resolved canonical harness target, declaration and content digests, and sorted
owned payload-relative regular file paths. It contains no secret, file content,
cached update or alternate source intent. It is never resolution intent, a second
lock or offline check authority.

Receipt shape and version are validated against
`schemas/skills-owned.schema.json`, with regular file snapshots and selected
root/target binding. Configuration changes never cause old container or state
roots to be scanned. A receipt never grants ownership of another target:
replacement or deletion requires matching current manifest, lock and receipt plus
unchanged complete payload; unknown extra files or local edits block remote
replacement or deletion. A missing or foreign receipt preserves existing files
even when content matches a lock. Creating a wholly absent payload is allowed and
records current ownership only after real planned writes. Existing real empty
parent directories are preserved and removal is never recursive. Local and
imported source trees remain outside downloaded-payload ownership. See
[skill acquisition](SKILLS_ACQUISITION.md) for the install, update, import,
remove, recovery and locked-restore lifecycle that consumes this receipt.
