---
title: Skills, scopes and profiles
description: Manage complete skill bundles with explicit acquisition, reproducible locking and separate adapter activation.
---

Install, import and organize complete skill bundles in your harness. Scopes
own their content, profiles choose which skills an adapter receives, and one
lockfile records revisions and integrity. Remote acquisition uses HTTPS.

## Scopes own payloads, profiles select a view

Scopes are generic names, not a fixed work/personal whitelist. A typical
manifest fragment composes shared skills with context-specific skills:

```yaml
locations:
  skills:
    folder: skills
    default_profile: personal
    scopes:
      shared: { path: shared }
      work: { path: work }
      personal: { path: personal }
    profiles:
      work: { scopes: [shared, work] }
      personal: { scopes: [shared, personal] }
    entries: []
```

Scope paths are relative to the skills container. A scope/ID pair identifies a
declaration and lock entry. The selected profile must not produce duplicate
output skill IDs. Collisions are errors rather than silent precedence rules.

## Install or import deliberately

Install a remote bundle or import a local directory:

```sh
chameleon skill install <source> --skill <path> --scope <scope>
chameleon skill import --path=<directory> --scope <scope>
```

Angle-bracket values are placeholders. `<source>` accepts `owner/repo` shorthand
or an HTTPS Git URL. `--skill` selects a path relative to the upstream repository.
Without `--ref`, the declaration tracks the repository's default branch.
Installation preserves the complete bundle's resources and provenance.

The destination defaults to `<scope-root>/<id>`. A valid discovered directory
name can supply the ID. With one selected skill, use `--id` to choose an explicit
ID instead. This does not rename the upstream source.

Local import copies one explicitly selected tree and retains its original. It
does not adopt unmanaged adapter destination files or scan neighboring directories.

Private acquisition uses an explicit `token_env` name. Do not put credentials
in URLs or rely on SSH, `.env`, a credential helper or stored OAuth sessions.
Downloaded scripts and Git hooks are never executed by skill acquisition.

## One generated lock

`chameleon.yaml` owns intent. Root `chameleon.skills.lock.json` records the
resolved revisions, destinations, declaration/content digests and sanitized
provenance for every scope. Keep it in version control. Do not hand-author it
or create per-scope locks.

```sh
chameleon skill install --locked
```

Locked restoration requires the recorded revision and content. It fails instead
of falling back to the latest branch tip. A digest proves integrity, not that a
skill's instructions or scripts are safe to execute.

## Offline organization and explicit updates

`skill list` and `skill inspect` expose installed state offline. Enable/disable
changes declared inclusion while retaining payload and lock. Ordinary
`skill sync` and global `sync` are offline and lock-preserving.

```sh
chameleon skill sync --profile personal
chameleon skill check-updates
chameleon skill update --scope work
```

Update inspection and update are explicit network operations. Commit/exact-tag
selectors stay pinned unless changed explicitly. Local edits block replacement.
`skill lock` can refresh verified local declarations, not invent missing remote
provenance or bless edited remote bytes.

## Removal and activation

Removal deletes membership/lock and only unchanged owned downloaded payload.
Original imported/local sources and unrelated files remain. A commit-time I/O
failure reports partial state and stops. It does not automatically roll back.

Installing or updating a skill does not activate it in an agent tool. Only an
explicit adapter apply changes the configuration that tool consumes. Review the
selected [adapter's guide](/reference/adapters/) before applying changes.
