---
title: CLI commands
description: Look up Chameleon commands and understand which files or services they affect.
---

Use `chameleon help` or a command’s `--help` option to inspect its arguments.
Angle-bracket values in this reference are placeholders.

For commands that use an existing harness, global `--root <dir>` selects a
directory containing `chameleon.yaml`. Without it, Chameleon searches the current
directory and its ancestors for the nearest manifest. An invalid explicit root
is an error and never falls back to another harness.

`init` initializes the directory named by its positional path, or uses `--root` or
the current directory when no path is given. Do not combine a positional path
with an explicit `--root`. Init does not search ancestors for a different target.

All mutators accept `--dry-run`. Offline dry-run creates no staging, receipt, temporary or lock
files. Explicit remote acquisition dry-run may use private scratch and network,
while leaving protected source, payload, lock and adapter destination content unchanged.

## Harness and routing

| Command                                                                          | Effect                                                                          |
| -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| `chameleon init [path] [--omit-router-file] [--format text\|json]`               | Initialize a harness, preserve existing AGENTS and select file/inline routing   |
| `chameleon sync [--adapter <name>] [--profile <name>]`                           | Reconcile canonical routing and render the selected adapter output into staging |
| `chameleon sync --adapter <name> --profile <name> --apply [--config-dir <path>]` | Apply the selected adapter output                                               |
| `chameleon check [--format text\|json]`                                          | Offline read-only aggregate validation                                          |
| `chameleon doctor [--format text\|json]`                                         | Alias of the same check engine                                                  |
| `chameleon --version`, `chameleon help`                                          | Identity and discoverable help                                                  |

`sync` also accepts `--omit-router-file` and `--dry-run`. `--apply` changes the adapter destination.
See [ownership](/concepts/ownership/).

## Rules and agents

| Command                                                                    | Effect                                                              |
| -------------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `chameleon rules add <name> [--path=<dotted-nesting>] [--format markdown]` | Create/register a source within the configured rules container      |
| `chameleon rules delete <name> [--path=<dotted-nesting>]`                  | Delete the selected registered source and membership safely         |
| `chameleon rules sync [--path=<dotted-nesting>]`                           | Reconcile valid source membership in the selected container/subtree |
| `chameleon agent add <id>`                                                 | Create a draft prompt source with unique role ID                    |
| `chameleon agent delete <id>`                                              | Remove the registered agent source and membership                   |
| `chameleon agent sync`                                                     | Reconcile managed agent sources and memberships                     |

The exact rule examples are `rules add anti-slop` → `rules/anti-slop.md` and
`rules add go --path=ddd` → `rules/ddd/go.md` under the default container.

## MCP declarations

| Command                                           | Effect                                               |
| ------------------------------------------------- | ---------------------------------------------------- |
| `chameleon mcp add <id> --file <definition.yaml>` | Import one validated definition, disabled by default |
| `chameleon mcp delete/list/enable/disable`        | Manage portable declarations and explicit enablement |

The grouped form lists subcommand names, not a complete shell invocation.
Choose one subcommand and use its `--help` option to inspect its arguments.
These operations never start or connect a server.

## Skills

| Command                                                                                     | Effect                                                            |
| ------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| `chameleon skill install <source> --skill <path> --scope <scope> [--ref <ref>] [--id <id>]` | Acquire selected complete bundles. `add` aliases install          |
| `chameleon skill install --locked [--scope <scope>]`                                        | Restore exact locked payloads                                     |
| `chameleon skill import --path=<directory> --scope <scope>`                                 | Copy a selected local tree, preserving its original               |
| `chameleon skill list/inspect/enable/disable/move/remove`                                   | Inspect/manage selected scope/ID, organization and declared state |
| `chameleon skill check-updates`                                                             | Explicit network inspection of declared-source revisions          |
| `chameleon skill update [<scope/id>] [--scope <scope>\|--all]`                              | Explicitly apply newer declared-source revisions                  |
| `chameleon skill scope add/delete/list`                                                     | Manage generic scope declarations                                 |
| `chameleon skill profile add/delete/list`                                                   | Manage composed profiles                                          |
| `chameleon skill sync [--profile <name>]`                                                   | Offline verified organization/profile staging                     |
| `chameleon skill lock`                                                                      | Controlled verified local-lock refresh, preserving remote pins    |
| `chameleon skill recover-metadata <scope/id> --source <repo> [--ref <ref>]`                 | Verify a candidate source before recovering provenance            |

Grouped forms name families whose detailed argument grammar must be checked
with the command’s `--help` option. `delete` aliases skill removal. Multi-skill sources
support explicit selection, `--all` or TTY selection. All scopes share one
generated root `chameleon.skills.lock.json`. See [skills](/skills/).

## Failure reporting

Mutators preflight the complete plan before writes. An unexpected commit-time
I/O failure stops remaining actions and reports committed, failed and remaining
state. There is no automatic rollback. Check/doctor never repairs that state.
