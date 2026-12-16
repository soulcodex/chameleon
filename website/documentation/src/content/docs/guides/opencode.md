---
title: OpenCode adapter
description: Configure OpenCode from your harness, with isolated staging and explicit application.
sidebar:
  label: OpenCode
---

The OpenCode adapter derives OpenCode configuration from your portable
harness. Stage the output, review it and apply it explicitly.

## Stage before applying

```sh
chameleon sync --adapter opencode --profile default
```

Ordinary sync updates canonical routing and stages the selected locked profile.
It leaves the installed OpenCode configuration untouched. Staging and live
output are separate so a later source update cannot activate itself indirectly.

## Apply explicitly

```sh
chameleon sync --adapter opencode --profile default --apply
```

The selected current-user config root defaults to the documented XDG/OpenCode
location. `--config-dir <path>` explicitly chooses a different target root.
Chameleon does not scan projects or system/MDM policy.

**Enabled MCP entries may cause OpenCode to start processes or connect to
servers.** Apply changes the OpenCode configuration, even though offline checking
never starts or connects anything.

## What belongs to Chameleon

| OpenCode destination  | Owned representation                                                             |
| --------------------- | -------------------------------------------------------------------------------- |
| Instruction bootstrap | `<config-dir>/chameleon/harness/AGENTS.md` and declared routing/guidance subtree |
| Registration          | One absolute local instructions entry pointing to that copied AGENTS             |
| Agents                | `agents/<id>.md` derived from declared role sources                              |
| Skills                | Enabled locked `skills/<id>/` bundles in the selected profile                    |
| MCPs                  | Complete owned entries under OpenCode’s `mcp.servers`                            |

Canonical sources contain no machine-specific absolute paths. OpenCode’s existing
AGENTS file and unrelated provider, plugin, model and permission settings are
preserved, including unknown JSONC values and comments. OpenCode settings remain
separate from portable prompt text.

The adapter maps an agent's ID, description and prompt to `agents/<id>.md`.
Model, mode and permission choices come from adapter settings or OpenCode's
defaults. They are not inferred from the portable prompt.

## MCP authentication and environment references

The adapter maps `stdio` definitions to local MCP entries and `streamable-http`
definitions to remote MCP entries. Command arguments remain an array, and
environment references remain expressions rather than resolved credential values.
For example, `{ env: EXAMPLE_TOKEN, prefix: 'Bearer ' }` becomes
`Bearer {env:EXAMPLE_TOKEN}`.

Authentication maps as follows:

| Portable declaration                     | OpenCode configuration                                          |
| ---------------------------------------- | --------------------------------------------------------------- |
| Authentication omitted, or `mode: oauth` | Preserve OpenCode's OAuth defaults                              |
| `mode: headers`                          | Emit the declared environment references and set `oauth: false` |
| `mode: none`                             | Set `oauth: false` without authentication headers               |

OAuth is disabled only when the declaration explicitly selects that behavior.
Chameleon does not load `.env` or stored OAuth sessions, and a variable present
during validation may be absent in OpenCode's process.

Define the portable server configuration in the [MCP guide](/guides/mcp/).
Enabling a declaration alone does not start or connect a server. After apply,
OpenCode controls the server's execution and connections.

## Resolve conflicts before retrying

Unmanaged destinations, changed owned content and conflicting JSONC keys block
apply. If both `opencode.json` and `opencode.jsonc` exist, Chameleon diagnoses
ambiguity instead of guessing. There is no blanket force/adopt option.

Receipts under the selected state container track only owned keys/files and
prior digests. Moving that container does not transfer ownership. Missing
receipts do not authorize overwriting or deleting unknown adapter destination files.

After a commit-time I/O failure, inspect the reported committed/failed/remaining
actions and re-read actual state. Chameleon does not roll back running MCPs or
OAuth sessions, supervise OpenCode, or prove final runtime precedence.

See [adapter capabilities](/reference/adapters/) and
[troubleshooting](/troubleshooting/) for the export boundary.
