# Diagnostics and recovery reference

Read this reference for check errors or warnings, mutation conflicts, exit
`2`, lock drift, or resumed setup. Follow the boundaries and authority loop
in the main skill.

Never expose secrets, force overwrites, edit generated state, or retry blindly.

## Offline validation and reports

`check` and `doctor` share one offline read-only engine. Both accept
`--root <harness>`, `--config-dir <dir>`, and `--format text|json`. No other
adapter or profile flags apply to them.

The engine validates the manifest, configured locations, declared rule and
agent sources, and local or installed remote skills. It checks present routing
files, readable adapter settings, and MCP syntax and environment-name presence.
It also validates metadata, duplicate role IDs, active agent requirements,
Markdown ceilings, and lock structure or drift. For the OpenCode adapter, it
inspects the selected OpenCode configuration root read-only. It reports
recorded output, receipts, collisions, and ambiguity without writes, process
starts, or policy claims.

Validation never writes, stages, launches processes, opens network
connections, reads `.env` or OAuth stores, or resolves credential values. It
is not a network or MCP health probe. Use only explicit remote commands with
authority for remote checks.

Text validation shows `Errors (N)` and `Warnings (N)`. JSON uses `errors` and
`warnings`. Findings include a stable `code`, `severity`, `path`, message, and
fix, with `location` when present. Conflict reports include `code`, `path`,
message, and fix. Mutation reports include `Dry run`, `Conflicts`, optional
`Warnings`, `Proposed`, `Committed`, `Failed`, and `Remaining`. Update reports
add a `Skills` item list with source, current, candidate, and status.

Exit `0` means no errors. Warnings can remain. Exit `1` means validation
findings or a domain conflict. Exit `2` means invalid invocation, root
selection, schema identity, read failure, output failure, or incomplete I/O,
including a partial commit. Invocation and read errors write a concise
`Error:` line to stderr with no partial report.

## Fixing validation findings

Read errors before warnings. Draft, deprecated, and unknown concepts are
inactive warnings. A skipped optional piece is valid, not a failure. Missing
declared sources and lock drift are errors.

Fix the authored cause and rerun only the affected command. Never hide a
finding by disabling Markdown ceilings, deleting unrelated files, or editing
generated routing, lock, ownership, or native output files.

Start with the finding code, path, and fix.

- A missing declared rule or agent source needs the source restored at its
  registered path. With explicit authority, you can instead reconcile
  membership with `rules sync` or `agent sync` where that matches intent.
  Selected invalid or plain Markdown blocks a selected rule reconcile.
  Unselected membership remains.
- An active rule finding needs `type: Guidance`, a meaningful description and
  body, meaningful `x-chameleon-when` entries, and explicit
  `x-chameleon-unless` entries or `[]`. You can set `status: draft` until the
  authored rule is complete.
- An active agent finding needs a meaningful description and nonempty body.
  Keep one literal portable lower-case `id`. You can set `status: draft` until
  the authored agent is complete.
- A Markdown ceiling finding (`markdown.over_line_limit`) means the file
  exceeds its effective line limit. Reduce the authored file or edit the
  authored manifest ceiling deliberately. Do not disable a ceiling to hide a
  finding.
- An enabled MCP environment finding (`mcp.environment_missing`) is an error.
  Restore the named environment presence or disable or delete the declaration
  with authority. A disabled missing name is a warning. Plain non-loopback HTTP
  warns without network testing. Chameleon never reads the value into reports.
- A stale local skill lock finding (`lock.content_drift`) means authored local
  bytes changed after lock. Inspect the authored change first. If the edit is
  intended, preview then apply `skill lock` with new authority. This offline
  refresh preserves matching remote pins. Never hand-edit the lock.
- Remote drift, edited or extra payload files, missing or foreign ownership,
  or a changed remote declaration is not a local relock reason. `skill lock`
  refuses changed remote evidence and never blesses remote bytes. Stop and
  preserve the payload. Do not force update, force remove, or edit the lock.
- A missing selected payload finding directs `skill install --locked` with
  authority. That command restores exact locked content and never falls back
  to latest.
- Use `skill recover-metadata` only for diagnosed missing or drifted lock
  evidence on an existing declared remote skill, with a person-provided
  candidate repository and ref. It never guesses source identity.
- An applied OpenCode finding under the logical `native/opencode/` path means
  recorded owned output, receipt, collision, or shared config state needs
  attention. Inspect it and stop. Do not edit owned target values or receipts
  by hand. Preview a fresh `sync --apply --dry-run` with authority. Fix the
  authored cause, then apply with separate renewed authority. Never adopt
  unmanaged collisions or force replacement.

## Safe conflict stops

Exit `1` mutation conflicts are preflight refusals. Read the code, path, and
fix. Choose another portable ID, path, or destination. Remove an offending
reference only with explicit authority. Never force an overwrite or adopt
unknown content.

For example, `init.manifest_exists` or `init.lock_exists` means init must not
continue. Stop initialization. Run `check` and resume from that existing
harness. Do not delete either file to force a fresh start. Ask for another
directory when it is the wrong harness.

`init.router_unmanaged`, `init.router_modified`, and `init.markers_malformed`
mean generated routing ownership is unclear or edited. Stop. Do not run init
over it and do not edit routing markers to bypass the conflict.

`rule.target_exists`, `agent.target_exists`, `mcp.duplicate_id`, and
`mcp.id_mismatch` mean add will not adopt or overwrite that target. Pick
another ID or path, or remove the conflicting item explicitly with authority.
For `mcp.id_mismatch`, remove the `id` from the imported file or make it match
the command ID.

Sync and apply collisions or changed recorded output also refuse before
writes. Keep the existing files. Do not delete staging, target output, or
receipts to bypass a conflict.

## Incomplete I/O and remote failures

Exit `2` or an incomplete report can follow a partial commit. Mutation reports
list committed, failed, and remaining actions. Update reports list the
committed prefix. Stop and report those actions.

Do not roll back, invent a journal, or retry blindly. Run read-only inspection
only when safe. Preserve intended edits. Get new authority before another
write. Matching remnants are not automatically adopted. A partial commit is
not multi-file or crash atomicity, and failed replacement does not restore
stale preimages.

On authentication, rate-limit, network, validation, or limit failure, report
only the protected error category. Never expose credentials, raw server
bodies, or secret values. Never try another host, transport, Git helper,
proxy, or fallback. Keep valid files and do not retry automatically. Let the
person choose whether to fix access or skip that optional piece.

## Resume and finish

On return, never assume the last command finished or failed. Run
`chameleon version` and locate the root. Run `check`. Use `mcp list`,
`scope list`, `skill-profile list`, `skill list`, or `skill inspect` when they
help confirm state.

Inspect the actual manifest, lock, and authored sources. Keep existing edits.
Identify only the next unfinished accepted step. Leave skipped pieces absent.
Do not reinitialize, overwrite authored content, or refresh local locks by
accident. Add only the missing desired piece, then validate it.

At completion, state what the harness contains. Name skipped optional pieces.
List any warning or unresolved conflict. Give the safest next action. Claim no
native activation, credential validity, or remote availability beyond what
commands reported.
