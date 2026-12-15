# Slice 09: Install and update skills through Go-native HTTPS acquisition

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 08, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Install/select/remove/inspect skills and explicitly discover/apply latest
updates, preserving resources and exact source revisions in the single lock.
No external skills/npx/Node/git/gh bridge is a Chameleon dependency.

## Affected surfaces and ordered work

1. Add application skill acquisition/update/import handlers and driven adapters
   for HTTPS source resolution, in-process Git, payload inspection and
   credential references. Prefer net/http plus standard archive primitives when
   sufficient, maintained go-git for Git clone/ref operations. Verify
   versions/licenses and exact supported HTTPS formats before implementation, no
   copied organizer code.
2. Implement skill install (add alias) from owner/repo shorthand or HTTPS Git
   URL with selected skill path(s), --ref and --scope. Default source ref tracks
   the repository default branch. Multiple discovered skills support selection
   in a TTY, explicit --skill/--all in automation. No missing-selection hang.
   Install records source identity, resolved commit and full-bundle digest.
3. Private HTTPS uses an explicitly declared token_env, read only during network
   acquisition. Redact values and credential-bearing URLs. No system Git helper,
   gh, SSH, keychain or .env fallback. Never forward credentials to a different
   origin on redirect. TLS verification stays enabled. No Git hooks/submodules
   or package/skill scripts execute. Unsafe required payloads are explicit
   errors.
4. Fetch/extract into bounded private operation scratch, validate the entire
   selected payload/manifest/lock plan before canonical or native mutation.
   Validate traversal, links/special files, duplicate/case paths and declared
   Markdown/resource limits. Preserve ordinary payload bytes/modes. Source
   URLs/commits/checksums are provenance, not a claim that instructions are
   safe.
5. skill check-updates performs explicit network inspection and reports
   candidate revisions without changing manifest, lock, installed content or
   native config. skill update applies selected/all newer revisions for their
   declared branch or selector. Exact commit/tag pins remain pinned unless
   explicitly changed. Local edits fail fast, no --force, automatic patch
   rebasing or lost safety edits.
6. skill install --locked restores exactly locked revisions/hashes, never latest
   fallback. skill remove (delete alias) unregisters and removes unchanged owned
   downloaded payloads only. Local/imported original source directories stay.
   skill import --path accepts one explicitly selected directory, copies it to
   the declared scope, preserves original and never adopts native ownership.
7. Metadata recovery is explicit: compare against a user-supplied source/ref,
   establish exact payload identity and write derived provenance/lock only after
   proof. Existing metadata.skill-organizer is preserved as data, not authority
   to fetch a repository, certify trust or overwrite content.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Complete acquisition | Controlled HTTPS/Git fixture installs selected nested SKILL.md and every resource, recording exact revision/digest in the one lock |
| Latest versus locked | Upstream branch advances, check-updates reports without protected writes, update advances the lock, --locked restores the previous selected lock without silently resolving latest |
| Private auth | Explicit env token works in controlled transport, values never reach files/reports and cross-origin redirect cannot receive it |
| Invalid remote payload | Traversal/link/special-file/case/oversize payload fails in scratch with canonical/lock/native trees unchanged |
| Existing edits and I/O failure | Modified remote installation blocks before replacement. Injected commit failure stops remaining actions and reports the committed prefix, no rollback |
| Portable invocation | Built CLI performs acquisition without Node/npx/skills/git/gh or executing fetched scripts |
| Import/recovery/remove | Import leaves original intact, verified metadata recovery rejects a mismatch, removal deletes only unchanged owned downloaded files |

## Checks, risks and recovery

Use local fake servers/repos and controlled credentials, no real skill download
or personal configuration mutation during tests. Native Go lint/build/vet and
focused transport/extraction/use-case integrations own distinct evidence. Use
named bounded transfer/unpack/time limits at the network adapter, selected from
actual payload needs and documented before code. Download scratch may be written
before payload validation and cleaned only for the current operation. Protected
content never changes on validation failure. No installed/native activation is
implicit in install/update. All actual network/private-source use is explicit.

## Required quality, authority and handoff

Delivery follows the [local rollup workflow](MIGRATION_WORKFLOW.md): this
slice's source uses its own branch/worktree from the current validated rollup
tip, then integrates only the exact checked/reviewed commit with ff-only. No
per-slice main PR/merge. Live external effects remain separately authorized.

Apply
[the RFC quality gate](references/engineering.md#mandatory-engineering-quality-and-rollout-gates)
for touched code/tests: pinned native lint, Go target 300/hard cap 330, inward
imports, SRP/SoC and named meaningful values. Admit only distinct valuable tests
at the smallest proving layer. Record the bounded refactor decision and
preservation evidence, or no-change/defer. Do not defer these gates to final
acceptance. Static-only slices mark irrelevant code/tests/refactors not
applicable.

Only the current eligible slice under recorded owner continuation may run after
the Accepted RFC is integrated into the local rollup. Delegate production work
to worker in its own verified worktree, keep coordination checkout untouched and
preserve user work. Architect owns plans/reviews. Use neutral concurrent
design/security review of the exact diff. Supply verified contract deltas to the
[docs owner](DOCS_WEBSITE_HANDOFF.md), including required same-change reference
edits, without taking website scope. Record exact head, scenario/lint/refactor
evidence, verdict and remaining gates in the scratchpad. Stop on unknown
ownership, leaked values, unsupported format, changed base or wider
contracts/authority. Continuation permits only the next eligible local slice
after all gates pass. External-write, history-rewrite, install, release and
account gates remain.
