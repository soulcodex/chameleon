# Skill Acquisition and Restore Contract

This page defines the stable product contract for GitHub-first remote skill
install, `add` alias invocation, and immutable locked restore. Local declaration
and lock refresh remain offline and are documented in
[skills lock](SKILLS_LOCK.md).

## Commands and source identity

```bash
chameleon skill install <source> --scope <scope> [--skill <path>...] [--all] [--ref <selector>] [--id <id>] [--destination <folder>] [--token-env <name>] [--dry-run] [--format text|json]
chameleon skill add <source> --scope <scope> [same flags]
chameleon skill install --locked [<scope/id>] [--scope <scope>] [--dry-run] [--format text|json]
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
candidate is selected automatically. Ambiguous omitted selection returns the
candidate paths in a conflict without reading stdin. `--id` and `--destination`
apply only to one selected skill. The default ID is the portable directory
basename, or the repository basename for root `"."`; invalid or colliding inferred
IDs conflict with explicit `--id` guidance and are never lossily normalized.
Multiple selected skills require unambiguous scope/ID keys and disjoint canonical
destinations including case collisions.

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

## Plan order, ownership and failures

One ordered plan lists missing real parent directories, payload file creates,
manifest replacement when changed, lock replacement when changed, and the
ownership receipt last. Preflight includes every target and the receipt.
Commit reuses the root exclusive lock and preimage snapshots. On the first I/O
error or cancellation it stops and reports committed, failed and remaining
actions without rollback, guessed cleanup or resume. A partial failure may
require explicit manual reconciliation, and matching remnants are not
automatically adopted. Deliverables never implicitly activate native files.
