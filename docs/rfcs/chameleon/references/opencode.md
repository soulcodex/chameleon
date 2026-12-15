# Opencode

## First adapter: OpenCode V2

Keep domain/application independent of native DTOs. The adapter uses current V2
docs and a tested exact OpenCode build recorded during implementation. Do not
infer native fields from the V1/V2 union schema, or claim every 2.x patch is
tested when the docs give no minimum floor.

| Portable surface | OpenCode view |
| --- | --- |
| AGENTS/router/guidance | Managed local instruction bootstrap and copied guidance subtree, registered as one owned local instructions entry. No remote URL fetch or eager rule glob |
| Agent id/description/body | Native agents/<id>.md using name for explicit id, description and Markdown body. Mode/model/permissions come only from adapter-local native policy or existing documented defaults, not portable prompt text |
| Selected scoped skills/resources | Managed native skills/<id>/SKILL.md for enabled locked entries in the selected profile, preserving resource layout. Duplicate selected IDs or unmanaged collisions fail |
| Stdio MCP | mcp.servers.<id>, type local, command array, optional environment/cwd and explicit disabled state |
| Streamable HTTP MCP | mcp.servers.<id>, type remote, absolute URL, native environment placeholders, declared auth and explicit disabled state |
| Native preferences | Preserve unrelated JSONC agents/providers/plugins/permissions/formatting and all unknown user values. Do not inject a new permission allow rule or default model |

The selected current-user global root defaults to the documented XDG/OpenCode
config location, with explicit --config-dir override. Do not scan projects or
system/MDM policy, and do not claim a selected-root check proves final runtime
precedence. If both opencode.json and opencode.jsonc exist, diagnose ambiguity
rather than guess which to edit. For a new root, create opencode.jsonc only on
explicit apply.

The exact native layout is `<config-dir>/chameleon/harness/AGENTS.md` with
ROUTER.md and declared rules at their source-relative paths under that copied
harness root, plus native agents/<id>.md and skills/<id>/ trees. Preserve the
canonical harness AGENTS user content in its copied instruction snapshot,
changing only the generated managed routing context as needed to resolve within
the installed copied root. Do not copy arbitrary neighboring config-repo files.
Register that copied AGENTS through one absolute local instructions entry in
the machine-native config. Existing ambient global AGENTS remains untouched.
Canonical source contains no machine-specific absolute paths. All copied
Markdown, including the resolved native managed section, must fit its effective
source budget when line-limit enforcement is enabled. Explicit max_lines null
also disables native-output line ceilings, not other export checks.

Use a clearly owned target namespace for copied guidance/bootstrap. Keep staged
output distinct from live target files so ordinary sync cannot indirectly
activate policy changes through an already-linked staging directory. Apply
registers only its owned instruction entry, agent/skill paths and complete MCP
objects. Existing native global AGENTS is not replaced wholesale. A
changed/unmanaged destination or JSONC key conflict errors before mutation. Do
not add a blanket force/adopt option.

Track only owned keys/files and prior digests in the selected state container
(default .chameleon/), with no separate receipt-root override. Recheck
bases before replacing and remove only previously owned stale outputs. A
directory move requires re-render/apply, not portable absolute paths in the
source manifest. Preserve JSONC comments/unknown fields through a maintained
edit primitive. Selected target collisions/shadowing are diagnostics, not
permission to traverse all projects/system policy or claim effective settings
across every higher-precedence OpenCode layer.

Do not emit V1 prompt/permission/disable, skills.paths, MCP enabled or scalar
timeout fields. OpenCode's current native forms are agents/system, permissions,
disabled, skills array and mcp.servers. Unknown or unsupported semantics require
a capability diagnostic, never silent loss or runtime coercion. Extra canonical
OKF provenance stays in the source even when native frontmatter cannot consume
it.

Check/doctor is implemented by Chameleon, not opencode config/mcp commands. It
may inspect selected local target files read-only, but never initializes
OpenCode, fetches HTTP instructions/Git references, probes an endpoint, starts a
command, logs in or reloads a service. Native adapter smoke evidence is a
separate explicitly authorized test in an isolated profile with all MCPs
disabled, not part of ordinary check.
