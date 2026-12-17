# Skills Lock and Integrity Contract

This page defines the stable Slice 08 contract for skill scopes, profiles,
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

## Local refresh and remote preservation

`skill lock` refreshes validated local payload resolutions and changed local
source intent. Before writing, it proves every remote declaration has a matching
lock entry, immutable full revision, consistent exact commit selector when the
selector is a full commit ID, and unchanged installed content digest. Valid
remote entry values are preserved exactly. Local relock never derives a revision
from frontmatter, rewrites changed remote content, or prunes an orphan remote
lock entry. Offline validation does not authenticate branch or tag history and
makes no such claim.

`check` and `doctor` share one read-only offline snapshot and report missing,
stale, duplicate, orphan and drifted lock entries plus full skill payload
metadata, resource and Markdown policy findings. They never write, lock, look up
credential values, launch processes, fetch URLs or execute payload resources.
Fatal I/O remains distinct from known content-free findings.

## Receipts boundary

Install receipts are ignored ownership metadata under `locations.state.folder`.
They are never resolution intent, a second lock or offline check authority. This
contract defines only that boundary. Receipt creation, adoption, move and
removal belong to the real acquisition and lifecycle consumer that owns them.
