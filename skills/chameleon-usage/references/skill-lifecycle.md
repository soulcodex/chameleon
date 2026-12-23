# Skill lifecycle reference

Read this reference for GitHub install, locked restore, update inspection,
updates, toggling, relocation, removal, metadata repair, skill staging, and
explicit adapter apply. Follow the main skill boundaries and authority loop.
Commands use literal example values. Replace them with approved values. Never
put secret values in commands, files, or reports.

## Install from GitHub

Remote acquisition supports only exact `github.com` over HTTPS. A source is
`owner/repo` or `https://github.com/owner/repo`, with an optional `.git`
suffix. Other hosts, credentials in URLs, custom ports, SSH, `gh`, Node, helper
commands, and `npx` fail. They have no fallback. Preview a fresh install.
Ask authority for the network preview. Read the proposed selection. Ask
separate authority before the canonical write.

```text
chameleon --root my-harness skill install acme/skills --scope shared --skill skills/example-review --ref refs/heads/main --dry-run
chameleon --root my-harness skill install acme/skills --scope shared --skill skills/example-review --ref refs/heads/main
chameleon --root my-harness skill inspect shared/example-review --format text
chameleon --root my-harness check --format text
```

`install` accepts the alias `add`. Remote dry-run can resolve content and use
private scratch. It writes no directories, lock, staging, receipts, or
protected files.

Explain these choices before install:

- An omitted `--ref` resolves the actual default branch. Chameleon records
  the full `refs/heads/<branch>` selector.
- A full lowercase 40- or 64-hex commit pins exact content. A tag pins exact
  content after bounded annotated-tag dereference. Use `refs/heads/...` or
  `refs/tags/...` when the selector kind matters.
- A bare selector tries a branch first. It tries a tag only after a not-found
  response. Authentication, network, rate-limit, and malformed responses never
  fall through.
- Discovery accepts regular `SKILL.md` at repository root `.` and nested valid
  paths. `--skill <path>` is repeatable and selects exact discovered directory
  paths. `--all` selects every candidate.
- One candidate selects automatically. With several candidates, use explicit
  `--skill` paths. Text input on a real terminal can prompt for numbers,
  `all`, or `cancel`. JSON and non-terminal input never prompt.
- The default ID is the selected directory basename, or the repository
  basename for root `.`. `--id` and `--destination` apply only to one selected
  skill. Invalid or colliding IDs conflict and are never lossily normalized.
- A fresh install requires a declared scope and an absent canonical payload.
  It never adopts existing files, even when bytes match. It preserves existing
  empty parent directories.

A selected tree includes every regular or executable descendant as one
bundle. Hidden, binary, license, and nested resource files keep exact bytes
and executable intent. File modes are planned as `0644` or `0755` without
special bits. Selected symbolic links, gitlinks, and unsupported file kinds
conflict.

The manifest records the canonical repository URL, resolved selector,
`skill_path` including `.`, and an optional environment variable name. The
version 1 lock extends only with selected entries. Existing unselected local
and remote evidence remains. Local edits are never silently relocked by
install.

For private access, pass `--token-env <name>`. Ask only for the name of an
environment variable that the person prepared outside this chat. Never ask
for, test, or print its value. Chameleon reads the value only during an
explicit network operation and sends it to the fixed GitHub API origin. It
never writes the value to the manifest, lock, receipt, reports, or errors. It
reads no `.env`, SSH material, keychain, credential helper, or stored OAuth
state. A declared missing or empty variable fails explicitly. Install never
activates native policy. Verify with `check`, `skill list`, and
`skill inspect`. A skip of remote skills is valid.

## Restore locked remote payloads

`skill install --locked` reproduces declared remote payloads from exact
immutable lock evidence. Use it on another machine or after a payload is
missing. It rejects source, ref, selection, id, destination, and token-env
overrides. With no filter it selects every declared remote entry. A key or
scope filter narrows the selection.

```text
chameleon --root my-harness skill install --locked --dry-run
chameleon --root my-harness skill install --locked
chameleon --root my-harness skill install --locked shared/example-review
chameleon --root my-harness check --format text
```

It requests the recorded immutable commit, upstream skill path, and content
digest. It verifies returned commit identity and restored payload identity.
It never falls back to a newer branch, tag, or latest revision when the locked
object is missing or wrong.

A complete exact payload is a no-op. It never adopts or creates ownership.
A wholly missing payload can restore and records ownership only after real
writes. Partial missing files require a valid same-target ownership receipt
that matches the declaration, lock entry, target, and full file set. Every
existing file must equal the validated locked snapshot. Changed bytes,
changed executable intent, or extra files fail with no force override.

Unrelated invalid, stale, missing, orphan, or drifted evidence also blocks
restore. Manifest and lock remain unchanged. Matching prior receipt entries
remain. This command can contact GitHub and use private scratch. Ask authority
for a dry-run network preview. Ask separate authority for the real restore.
Verify with `check`.

## Inspect and apply updates

`chameleon --root my-harness skill check-updates --scope shared --format json`
performs explicit network metadata inspection only. It writes no manifest,
lock, payload, receipt, native, or cache state. It reports source, current
revision, candidate revision, and status. Status is `local`, `pinned`,
`current`, `available`, or `blocked`. Commit and tag pins are `pinned` and
never advance. Tracked branches resolve candidate metadata only. No payload is
fetched and no candidate is declared safe before validation.

`skill update` applies tracked branch tips. Preview first. The preview can use
the network and private scratch. Ask authority for that preview and separate
authority for the write.

```text
chameleon --root my-harness skill update --scope shared --dry-run --format text
chameleon --root my-harness skill update --scope shared --format text
```

Update preserves authored selector intent. It refuses drift, invalid
declarations or locks, missing or edited current payloads, unknown files, and
missing or foreign ownership before replacing a revision. It validates every
selected candidate payload with bounded operation scratch and full metadata,
Markdown, path, case, mode, and digest policy. All selected targets pass
preflight before the first protected write.

Unselected lock and receipt records remain. Original bytes and executable
intent are preserved, including mode-only replacements. Stale owned files are
removed without recursive directory pruning. A conflict on one selected entry
prevents writes for the whole selection. There is no `--force`, implicit merge,
latest fallback, or rollback. A commit-time I/O failure reports the committed
prefix and stops. Verify with `check`.

## Enable and disable a skill

Enable or disable edits only the selected declaration's `enabled` intent. It
preserves installed payload bytes and modes, lock bytes, and ownership receipt
bytes and modes. Preview the toggle with
`chameleon --root my-harness skill enable shared/example-review --dry-run`
or the same form with `disable`. A same effective state is a byte-exact no-op,
including omitted `enabled` when the default matches. Preview writes nothing.
A real toggle never relocks drift and never claims readiness. It refuses
missing declarations and affected YAML aliases. Later staging or apply
observes the changed intent without changing payload or lock. Disabled skills
are omitted from the selected profile output. Local and imported source trees
remain in place.

## Move a declared skill

`skill move` relocates one declared skill tree, declaration identity, and lock
identity. Preview and ask authority before the write.

```text
chameleon --root my-harness skill move shared/example-review --scope work --destination reviews/example-review --dry-run
chameleon --root my-harness skill move shared/example-review --scope work --destination reviews/example-review
```

`--scope` names the declared target scope. Local declarations can change
`--path` relative to the target scope. Remote declarations refuse `--path`
because their upstream `skill_path` stays unchanged. Preflight requires an
absent target and refuses overlap or collision. Only the selected declaration
and lock identity change. For remote entries, ownership updates last after
exact proof. A same effective move is a byte-exact no-op. Preflight refusal
preserves existing files. Commit failure stops without rollback. Verify with
`check`.

## Remove a declared skill

`skill remove` unregisters one declaration and its lock record. `delete` is an
alias. Preview with
`chameleon --root my-harness skill remove shared/example-review --dry-run`
and ask explicit authority first. Local and imported source trees stay in
place. Remote payload files are removed only when the manifest, lock,
ownership receipt, root, target, and complete installed content all match.
Edited, missing, extra, unowned, foreign-receipt, unknown, or relocated
targets refuse and remain untouched. Only regular owned files are removed.
Empty directories remain. There is no recursive pruning and no force override.
Verify with `check`.

## Repair diagnosed lock metadata

Use `skill recover-metadata` only when `check` diagnoses missing or drifted
lock evidence for an existing declared remote skill. The person must identify
the declared repository and a candidate ref whose payload matches installed
files. Never guess a repository or ref.

```text
chameleon --root my-harness skill recover-metadata shared/example-review --source acme/skills --ref refs/heads/main --dry-run
chameleon --root my-harness skill recover-metadata shared/example-review --source acme/skills --ref refs/heads/main
```

It validates the complete candidate payload and exact installed bytes and
executable modes. It writes only selected derived provenance or missing lock
evidence. It does not change payload, frontmatter, manifest, or ownership.
It does not convert local declarations or adopt lost ownership. A valid
selected pin is preserved as a no-op. Malformed, unknown-version, or
duplicate-key locks refuse. Source, selector, payload, or existing-lock
conflict refuses before writes. Dry-run verifies in private scratch and writes
nothing. Verify with `check`. Prefer normal install, locked restore, or update
when those describe the state.

## Stage skills and adapter output

`skill sync` stages one selected declared profile offline. It mutates no
manifest, lock, or source tree and opens no network connection. The selected
profile comes from `--profile` or the authored default. Examples below use
declared profile `work` from the optional setup profile step. Use `default` or
the person's actual selected profile when extra profiles were skipped.

```text
chameleon --root my-harness skill sync --profile work --dry-run --format text
chameleon --root my-harness skill sync --profile work --format text
```

Output lands under `<state>/skill-profiles/<profile>/skills/<id>/...` with a
derived `skills-owned.json` receipt in that profile directory. Every selected
entry must have current validated lock evidence and complete payload. Missing,
unlocked, drifted, stale, or invalid entries conflict without writes. A
missing payload finding directs `skill install --locked`. Hidden, binary,
nested, and executable resources are staged. Contained relative file links
materialize as resolved regular bytes. Repeat sync is a byte-exact no-op.

Ordinary `sync` stages the selected profile into the selected adapter view
without reading installed tool configuration. It defaults to adapter `opencode`;
an unknown adapter refuses. The OpenCode adapter stages under
`<state>/staging/opencode` without reading installed OpenCode configuration.

```text
chameleon --root my-harness sync --profile work --dry-run --format text
chameleon --root my-harness sync --profile work --format text
```

Ordinary sync validates selected locked payloads, reconciles rule routing, and stages
a fresh adapter view. The view copies active rules, renders active agents, and copies
selected enabled skills. Routing contains active rule metadata only. Draft and
deprecated content does not export. Missing, unlocked, drifted, stale, or invalid
selected state conflicts without writes. Sync never acquires or advances remote
content. Repeating an unchanged sync is a byte-exact no-op.

## Explicit adapter apply

`sync --apply` is a separate consent boundary that reconciles one selected
adapter configuration root. Preview it before asking authority. For the OpenCode
adapter, explain that real apply changes OpenCode configuration and can trigger
OpenCode reload or enabled MCP startup.

```text
chameleon --root my-harness sync --apply --profile work --config-dir ./target --dry-run --format text
chameleon --root my-harness sync --apply --profile work --config-dir ./target --format text
```

For the OpenCode adapter, an explicit `--config-dir <dir>` resolves relative to
the invocation directory and is cleaned to an absolute identity. Without it, a
nonempty `XDG_CONFIG_HOME` resolves against the invocation directory plus
`opencode`. When `XDG_CONFIG_HOME` is empty or unset, the root is the standard
current-user home plus `.config/opencode` on Linux and macOS. Chameleon does not
expand arbitrary tilde syntax. It ignores `OPENCODE_CONFIG*` overrides. It invents
no fallback when home is unavailable. `--config-dir` without `--apply` is invalid.
An empty explicit path is invalid. Ordinary sync rejects `--config-dir`. Use
`--config-dir` only with `sync --apply` or read-only `check`/`doctor`.

Apply preserves existing target global `AGENTS.md` and unrelated target files and
settings. Manifest `integration.mode` selects layout: default `symlink` links
only managed native leaves to state-owned backing files under
`<state>/native/opencode/applied/<pair-identity>/`. Explicit `copy` writes regular
files. Ordinary sync never advances applied links or backing bytes. For OpenCode,
a new target creates `opencode.jsonc`. If both `opencode.json` and `opencode.jsonc`
exist, ambiguity refuses before writes. An existing shared config keeps its mode,
comments, raw numbers, unrelated instruction entries, unrelated MCP siblings, and
`$schema` annotation. Apply edits only one owned absolute instruction entry and
complete owned MCP server objects.

Unowned edits and comments remain clean. Changed owned values or spans, missing
entries, duplicate owned identities, link or backing drift, and unmanaged collisions
refuse before writes. Apply removes only unchanged previously owned stale files or
MCP objects during explicit apply, including deleted sources or profile switches.
Verified mode switches preserve unrelated bytes and retain known empty backing
directories as owned. Shared parents and the selected root are not wholly owned.
For OpenCode, apply stores one private schema 2 receipt per cleaned source and target
pair under `<state>/native/opencode/<identity>.json`. Schema 1 copy receipts stay
read-only under `check` and migrate on real apply. A changed state folder or source
identity does not scan or adopt old receipts or backing trees.

For OpenCode, real apply prints this notice on stderr:
`Warning: OpenCode may reload changed settings and start or connect enabled MCP servers.`
Dry-run writes nothing. Explicit apply performs no automatic rollback or adoption.
A first I/O failure or cancellation stops and reports exact committed, failed, and
remaining actions. Source preparations may already advance existing linked bytes
before a later target failure.

`check --config-dir <root>` inspects last acknowledged receipt-owned output. It
does not require fresh export or prove final effective policy because other
OpenCode layers can take precedence. It never invokes OpenCode, a server, a
model, or a network endpoint.
