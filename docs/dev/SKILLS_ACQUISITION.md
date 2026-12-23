# Skill Acquisition and Restore Contract

This page defines the stable product contract for GitHub-first remote skill
install, `add` alias invocation, immutable locked restore, update inspection and
application, local import, removal and selected metadata recovery. Local
declaration and lock refresh remain offline and are documented in
[skills lock](SKILLS_LOCK.md).

## Commands and source identity

```bash
chameleon skill install <source> --scope <scope> [--skill <path>...] [--all] [--ref <selector>] [--id <id>] [--destination <folder>] [--token-env <name>] [--dry-run] [--format text|json]
chameleon skill add <source> --scope <scope> [same flags]
chameleon skill install --locked [<scope/id>] [--scope <scope>] [--dry-run] [--format text|json]
chameleon skill check-updates [<scope/id>] [--scope <scope>|--all] [--format text|json]
chameleon skill update [<scope/id>] [--scope <scope>|--all] [--dry-run] [--format text|json]
chameleon skill import --path <directory> --scope <scope> [--id <id>] [--destination <folder>] [--dry-run] [--format text|json]
chameleon skill remove <scope/id> [--dry-run] [--format text|json]
chameleon skill delete <scope/id> [same flags]
chameleon skill recover-metadata <scope/id> --source <repo> [--ref <candidate-ref>] [--dry-run] [--format text|json]
```

`source` accepts `owner/repo` shorthand and `https://github.com/owner/repo`
URLs, including a terminal `.git` suffix. Identity normalizes once to
`https://github.com/owner/repo.git`. Only exact `github.com` over HTTPS is
supported. Credentials, custom ports, query, fragment, control characters,
path traversal and other hosts fail explicitly before acquisition; there is no
GitHub Enterprise, custom endpoint, generic Git host, SSH, helper, `gh`, Node or
`npx` fallback. Existing local declaration, local relock and offline check/doctor
behavior remains available.

An omitted `--ref` resolves the repository's actual default branch and records
that full `refs/heads/<branch>` selector in the manifest and lock. Fully qualified
`refs/heads/...` and `refs/tags/...` selectors are unambiguous. A full lowercase
40- or 64-hex selector is an exact commit. Other bare selectors try a branch and
fall through to a tag only on a not-found response. Annotated tags dereference
within the bounded tag depth. Authentication, network, rate-limit and malformed
responses never fall through as missing refs.

## Discovery and selection

Discovery recognizes regular `SKILL.md` at the repository root (`.`) and nested
valid repository paths. A selected tree includes every regular or executable
descendant as a complete bundle: binary, hidden, license and nested resource
files are preserved with exact bytes and executable intent. Selected symbolic
links, gitlinks and unsupported file kinds conflict; unselected unrelated
repository links do not fail the operation.

`--skill` is repeatable and accepts exact discovered repository directory paths
including `.`; `--all` selects the complete candidate set. One discovered
candidate is selected automatically. With text output and a real terminal input,
ambiguous omitted selection lists numbered exact candidate paths and accepts one
number, comma or space separated numbers, `all` or `cancel`. Invalid, cancelled or
EOF input fails without writes. Non-TTY input, JSON reports, explicit selection
and single-candidate discovery never prompt or read stdin. The resolved immutable
snapshot is retained through selection without a second latest resolution.
`--id` and `--destination` apply only to one selected skill. The default ID is the
portable directory basename, or the repository basename for root `"."`; invalid or
colliding inferred IDs conflict with explicit `--id` guidance and are never
lossily normalized. Multiple selected skills require unambiguous scope/ID keys
and disjoint canonical destinations including case collisions.

`--dry-run` still resolves and validates remote content in private scratch when
needed, reports the proposed actions, and never creates directories, locks,
staging files, receipts or protected writes.

## Authentication and bounded transfer

`--token-env <name>` records a declaration environment variable name in the
manifest. The value is read only during an explicit network operation, passed to
the SDK API-token authentication for the fixed GitHub API origin, and never
written to manifest, lock, receipt, reports or errors. Omitting the option uses
anonymous public API access. A declared missing or empty environment value fails
explicitly instead of silently falling back. No `.env`, SSH material, keychain,
credential helper or stored OAuth state is read.

Each operation creates one private nonnil HTTP client and transport with explicit
`Proxy:nil`, `Jar:nil`, strict reject-all redirects, verified TLS/system roots,
bounded headers, headers timeout and per-request timeout. Environment proxies,
redirects, cross-origin forwarding, rate-limit sleeps and retries are never used.
SDK and HTTP failures map to fixed secret-free categories such as not-found,
unauthorized, rate-limited, redirect, transport, malformed and limits; raw SDK
errors, server bodies and credential-bearing URLs never surface.

Initial named ceilings are:

| Boundary | Ceiling |
| --- | --- |
| Response headers | 16 KiB |
| Successful JSON/API response | 8 MiB |
| One raw blob | 10 MiB |
| Selected payload per operation | 25 MiB, 1000 regular files |
| Total transferred response bytes | 64 MiB per operation |
| Repository tree | 10000 entries, 32 path segments |
| Tag dereference | 16 objects |
| Requests | 1024 per operation, no retry |
| Request and whole operation | 30 seconds and 5 minutes |

A truncated repository tree is rejected. Blobs are fetched by immutable Git blob
identity through the raw media type and verified while streaming for exact
expected size and Git blob digest. Partial bytes remain untrusted operation
scratch and are never committed. Repository and blob metadata are validated
before selection, and the complete selected payload is validated for paths, case
collisions, metadata, Markdown budgets and framed content digest in private
operation scratch outside canonical and native roots. Scratch uses opaque names
and only that operation's recorded scratch is removed.

## Fresh install, lock and ownership

Fresh `skill install` requires a declared scope and an absent canonical payload.
Duplicate scope/id membership or any unknown existing file conflicts, even when
bytes happen to match; existing real empty parent directories are preserved.
Payload files are planned with explicit regular `0644` or executable `0755` mode
and no special bits.

The manifest Git declaration records canonical repository, full resolved
selector, `token_env` when declared, and the selected repository `skill_path`
including `.`. The existing version 1 lock is extended only for selected entries
after every existing unselected declaration, lock and payload state is validated.
Prior local and remote lock entries are preserved; local edits are never silently
relocked by install.

Ownership is recorded in one derived `skills-owned.json` under the resolved
`locations.state.folder`, validated against `schemas/skills-owned.schema.json`.
Each entry binds schema version 1, normalized selected harness root, scope/id,
exact resolved canonical target, declaration and content digests, and sorted
owned relative file paths. It contains no file content, secrets, cached updates
or alternate source intent and is not resolution or offline check authority.

## Locked restore

`skill install --locked` rejects source, ref, selection, id, destination and
token-env overrides. With no filter it selects every declared remote entry;
`<scope/id>` or `--scope <scope>` narrows the selection. Every selected
declaration must match its locked immutable source, declaration digest,
destination and commit. Missing selected payload is expected, while unrelated
invalid, stale, missing, orphan or drifted declaration/lock/payload evidence
remains a conflict.

Locked restore requests the recorded immutable commit, upstream skill path and
content digest. It verifies returned commit identity and the restored payload's
declaration/content identity and never falls back to a newer branch, tag or
latest revision when the locked object or identity is missing or wrong.

An existing complete exact payload is a no-op and never adopts or creates
ownership. A wholly missing payload may be restored and records current ownership
only after real writes. Partial missing files require a valid same-target
ownership receipt matching the selected declaration, lock entry, target and full
file set, and every existing file must equal the validated locked snapshot.
Changed bytes or executable intent, or extra files, fail with no force override. Manifest and
lock remain unchanged by locked restore; matching prior receipt entries are
preserved.

## Check updates and apply updates

`skill check-updates` performs explicit network metadata inspection and reports
each selected declaration source, current and candidate revision, and `local`,
`pinned`, `current`, `available` or `blocked` status. It writes no manifest,
lock, payload, receipt, native or cache state. Local and imported entries report
`local`. Exact commit and tag pins report `pinned` and never advance implicitly.
Tracked branch selectors resolve candidate metadata only, without fetching new
payloads or claiming unvalidated instructions are safe.

`skill update` uses the same selection plus `--dry-run` for tracked branch tips.
It preserves authored selector intent and refuses drift, invalid declarations or
locks, missing or edited current payload, unknown files and missing or foreign
ownership before replacing a revision. Every selected candidate payload is fully
validated with bounded operation scratch, metadata, Markdown, case, mode and
digest policy through one acquisition session and cumulative selected payload
budget. All selected targets are preflighted before the first protected write.

Updates preserve lock and receipt records for unselected entries and leave local
source content unchanged. New payloads apply original bytes and executable intent
including mode-only replacements, and stale owned files are removed without
recursive directory pruning. No `--force`, implicit merge, latest fallback or
rollback exists. A conflict on one selected entry prevents writes for the whole
selection. Commit-time I/O failures report the committed prefix and stop.

## Local import

```bash
chameleon skill import --path <directory> --scope <scope> [--id <id>] [--destination <folder>] [--dry-run] [--format text|json]
```

Import opens only the explicitly selected existing directory as a read-only root.
It performs no neighboring or home discovery, execution or source metadata rewrite.
The documented byte, file-count and path-depth ceilings apply to imported trees.
The complete tree is bounded and validated for resource paths, contained file
links, directory links, special files, case collisions, portable metadata and
Markdown limits. Original bytes and executable intent are copied into the
canonical local scope path while the original directory remains unchanged. A
contained regular link contributes its resolved bytes and executable intent to the
copied local payload.

The default ID is the exact basename of the explicit path, or one explicit `--id`.
Invalid, duplicate, destination-colliding or filesystem target collisions refuse
before writes. Remote provenance-looking frontmatter remains inert payload data.
Import registers a local declaration and selected version 1 lock entry, creating
a previously absent lock only from the verified local tree. Offline import,
dry-run, removal and their validation never create remote scratch, read
credentials or perform network requests.

## Remove and delete

```bash
chameleon skill remove <scope/id> [--dry-run] [--format text|json]
chameleon skill delete <scope/id> [same flags]
```

Removal unregisters exactly the selected declaration and its lock record. Local
and imported source trees remain in place. Remote payload files are removed only
when current manifest, lock, ownership receipt, root, target and complete installed
content all match the declaration. Edited, missing, extra, unowned, foreign
receipt, unknown or relocated targets refuse before writes and remain untouched.
Only regular owned files are removed and empty directories remain, with no
recursive pruning or force and adoption escape hatch. Local removal performs no
network or scratch effects. Commit-time failures report the committed prefix
without rollback.

## Metadata recovery

```bash
chameleon skill recover-metadata <scope/id> --source <repo> [--ref <candidate-ref>] [--dry-run] [--format text|json]
```

Recovery targets one existing declared remote entry, one explicit same-repository
candidate and an optional candidate ref. It validates the complete candidate
payload and requires exact installed bytes and executable modes before writing
only selected derived provenance or missing lock evidence. Payload, frontmatter,
manifest intent and ownership remain unchanged. Local-to-remote conversion, guessed
origin, lost-receipt adoption and ownership manufacture are not implied.

When the lock is absent, incremental recovery creates a version 1 lock containing
only independently verified selected evidence. Later explicit recoveries add
other selected entries without inventing or re-locking unselected entries, which
remain missing until separately proven and diagnosed by offline check. Existing
schema-valid unselected lock records are preserved. An existing valid selected pin
is preserved as a no-op and is never silently advanced. Malformed, unknown-version
or duplicate-key locks refuse. Candidate source or payload mismatch, declared
exact-selector mismatch and conflicting existing selected pins fail before any
write. Dry-run still verifies in private scratch and writes nothing.

## Plan order, ownership and failures

One ordered plan lists missing real parent directories, payload file creates,
replaces and owned stale removals, manifest replacement when changed, lock
replacement when changed, and the ownership receipt last. Preflight includes every
target and the receipt. Commit reuses the root exclusive lock and preimage
snapshots. On the first I/O error or cancellation it stops and reports committed,
failed and remaining actions without rollback, guessed cleanup or resume. A
partial failure may require explicit manual reconciliation, and matching remnants
are not automatically adopted. Deliverables never implicitly activate native
files.
