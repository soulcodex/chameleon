# OpenCode native staging

Chameleon's offline `sync` command renders one isolated OpenCode V2 view into
`<state>/staging/opencode`, adding the configured state folder once. It never
reads or changes an installed OpenCode config and starts no native process.
Settings come only from the manifest `locations.adapters.entries` entry with id
`opencode`, relative to `locations.adapters.folder`; absence means no policy
defaults. The accepted native compatibility target is exact OpenCode 2.6.4 in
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
honored. Resulting canonical AGENTS outside managed markers is preserved and
copied in full to `chameleon/harness/AGENTS.md`; file mode includes
`chameleon/harness/ROUTER.md`, inline mode omits it. Only declared active
guidance is copied under its source-relative rule container.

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

`opencode.jsonc` has one absolute local instruction entry under the staging root
for `chameleon/harness/AGENTS.md` and a complete ordered `mcp.servers` object.
No model, permission allow, enabled flag, `skills.paths`, prompt/permission/
disable legacy fields or scalar timeout is invented. Local MCP entries emit
`type: local`, argv `command`, resolved absolute canonical `cwd` when declared,
`environment` values and explicit `disabled`; remote entries emit
`type: remote`, `url`, `headers`, explicit `disabled` and `oauth:false` only for
explicit headers/none auth. EnvRefs render as literal optional prefix plus
`{env:NAME}` and never read values. Header conflicts, unsupported transports or
unknown native shapes refuse.

Agent files emit explicit native `name`, canonical `description`, exact
canonical body and only declared native policy from adapter settings:
`agents.<canonical-id>` with `mode` (`primary`, `subagent`, `all`), `model`
(string or expanded `providerID`/`model`/`variant`) and ordered `permissions`
(`action`, `resource`, `effect` in `allow`, `ask`, `deny`). Top-level `$schema`
is accepted and emitted into the generated config when present. Duplicate owned
keys, unknown/legacy fields, invalid types/enums, malformed JSONC or policy for
an undeclared canonical agent id refuse with fixed value-free diagnostics;
settings input bytes/comments are preserved because the file is never rewritten.

## Markdown and staging ownership

Final native Markdown (AGENTS, router, copied rules, generated agents, skill
Markdown) is checked against each originating canonical source's effective
`markdown.max_lines`/exact override. Explicit `max_lines: null` disables only
line ceilings; schema, native metadata/capability, containment, ownership and
lock checks remain active. Skill `SKILL.md` metadata is validated before export.

The sole `TreeSnapshot` preimage validates existing stage components as real
directories and files. `.chameleon-staging.json` records only schema version,
selected profile, owned paths with SHA-256 digests and owned directories; it
holds no full config, preimage, body or secret values. Missing/invalid receipts,
unknown files, unknown empty child dirs and content/mode drift refuse while
preserving existing content. Only previously owned unchanged stale files are
removed; known empty directories remain and stay owned. A changed state folder
does not scan or adopt old state. Repeat sync preserves exact bytes/modes.
Routing, manifest mode edits, missing stage directories, stage writes/removals
and the receipt-last action commit through one preflight and fail-fast report
without rollback or a transaction framework.
