# Skill Organization and Offline Staging Contract

This page defines explicit managed skill relocation and offline selected-profile
staging. `chameleon.yaml` remains the sole authoring manifest, the root
`chameleon.skills.lock.json` remains the single resolution lock and
`skills-owned.json` remains a derived ownership receipt. See
[skills lock](SKILLS_LOCK.md) and [skill acquisition](SKILLS_ACQUISITION.md) for
unchanged resolution, integrity, install, update, import, removal and recovery.

## Explicit skill relocation

```bash
chameleon skill move <scope/id> --scope <scope> [--path <relative-source>] [--destination <relative-destination>] [--dry-run] [--format text|json]
```

`skill move` addresses one currently declared scope/id under the selected root.
`--scope` names the declared target scope and `--destination` optionally changes
the scope-relative destination routing. `--path` optionally changes the local
source folder relative to the target scope; it is refused for remote
declarations, whose upstream `source.skill_path` stays unchanged. Invalid keys,
IDs, scopes, paths or destinations fail as invocation errors before writes.

Relocation is a real root-confined directory rename using `os.Root.Rename`, not
copy-delete, recursive deletion or rollback. Preflight captures the complete
expected source tree preimage including entry kinds, regular bytes, all modes
and raw symlink targets, requires the target path to be absent and refuses
overlapping source/target paths or collisions with any other declared source or
destination path. Existing manifest, lock, scan, alias-refusal, current-tree and
remote ownership preflight semantics apply before planning.

Local declarations relocate only their registered in-harness source tree;
external originals previously copied by `skill import` are never touched.
Remote declarations relocate only their installed tree under the selected
scope destination and preserve upstream provenance, lock pin evidence, payload
bytes and modes. Local symlinks are permitted only when their raw relative
target resolves inside the moved tree and is not a directory.

Only the selected declaration's effective fields and its matching lock identity
change. Unselected manifest entries, lock records and unrelated trees remain
preserved. For remote declarations, the canonical ownership receipt updates
last and only after proving the previous receipt and installed tree match
current ownership exactly. When nothing changes effectively, `skill move` is a
byte-exact no-op preserving manifest, lock, receipt and tree bytes and modes.
`--dry-run` validates and previews without writes. Commit failures stop
fail-fast without rollback; partial state is reported as usual.

## Offline profile staging

```bash
chameleon skill sync [--profile <profile>] [--dry-run] [--format text|json]
```

`skill sync` resolves one explicit or authored default declared profile through
the existing profile selector and stages only its enabled, declared entries
under the configured state folder:

```text
<state.folder>/skill-profiles/<profile>/skills/<id>/<resource-path>
<state.folder>/skill-profiles/<profile>/skills-owned.json
```

Staging is offline and canonical: it never mutates manifest, lock or source
trees, writes receipts into canonical scope targets, opens network connections,
resolves credentials or executes payload processes. Selection collisions,
unknown scopes or profiles, invalid IDs and missing default profiles use the
existing profile and declaration diagnostics.

Every selected entry must be current with matching validated lock evidence and
complete scanner payload data. Missing, unlocked, drifted, stale or invalid
entries conflict without writes; a missing payload finding directs users to
`skill install --locked` rather than silently acquiring content. All hidden,
binary, nested and executable regular resources are staged, with contained
relative links materialized as resolved regular payload bytes. Scanner payload
Markdown policy applies without inventing acquisition ceilings for local
sources.

Staging preflight validates the context-specific receipt path, root, version 1
strict shape, entry targets and protected payload digests. Unknown or foreign
receipt data, missing targets, extra files, edited payloads, non-regular or
special entries, unsafe links, malformed or case-colliding stage paths and
drifted receipts refuse before writes while proving the existing tree remains
unchanged. A present receipt without matching ownership cannot be overwritten
speculatively. A missing receipt with an existing managed `skills` view or
selected leaf refuses even when it contains only empty real directories; an
empty profile container alone with wholly absent skills output remains allowed
to establish ownership only after actual planned writes.

Newly created staging directories under the state folder use private `0700`
modes; a newly created configured state container uses the default `0755` mode.
Newly staged files use `0644`, or `0755` when executable intent is set, and
existing user roots are never chmodded. Disabled or stale owned staged files
outside the selected profile set are removed non-recursively while leaving
directories in place. The receipt is always committed last and encodes the
sorted selected ownership set with its context targets and digests.

Repeating `skill sync` for an unchanged desired stage is a byte-exact no-op
preserving existing payload, directory and receipt bytes and modes, including
formatted receipt presentation. One profile stage never modifies another
profile stage. `--dry-run` produces the same deterministic plan without writes;
success, conflict, invocation and incomplete-I/O reporting follow the shared
mutation report and exit contracts in [command reference](../commands.md).
