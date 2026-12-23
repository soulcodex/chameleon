---
name: chameleon-usage
description: >-
  Guide a person through creating, checking, and maintaining a personal agent
  harness with the Chameleon CLI. Use for harness setup, rules, agents, MCP
  declarations, skills, scopes, profiles, the skills lock, offline validation,
  staging, and explicit adapter apply. Do not use to implement Chameleon,
  change its contracts, edit generated state by hand, or run Git, release,
  cloud, or account operations.
license: Apache-2.0
compatibility: >-
  Requires a Chameleon CLI built from repository source with
  chameleon.soulcodex.link/v1alpha manifest support, schema version 1 skills
  lock, check and doctor --config-dir, and explicit sync --apply. No release,
  installer, or package manager availability is implied.
metadata:
  resources: "references/setup.md, references/skill-lifecycle.md, references/diagnostics.md"
---

# Chameleon setup companion

Help one person create, check, or maintain a personal harness with the
Chameleon CLI. Keep each step small. Inspect state first. Explain one choice
and its default. Preview the effect when supported. Ask for authority. Run
only the approved step. Validate the result before you continue.

## Scope and boundaries

- Do not implement Chameleon, change its contracts, rewrite plans, or run Git,
  release, cloud, or account operations.
- Use only the `skill` commands below for remote skill acquisition.
- Ask before a command writes, fetches, updates, or deletes. A preview is not
  permission to apply.
- Ask for authority before a remote `--dry-run`. It can use the network and
  private scratch.
- Never request, print, store, or resolve secret values. Use environment
  variable names only.
- Do not read `.env`, OAuth stores, SSH material, keychains, or unrelated home
  files.
- Never execute code from a skill payload.
- Do not hand-edit generated routing, `chameleon.skills.lock.json`,
  `skills-owned.json`, or native adapter output.
- Chameleon manages files and declarations. Explicit `sync --apply` reconciles
  one selected adapter configuration root. With the OpenCode adapter, it can
  trigger an OpenCode reload and enabled MCP startup. Chameleon does not launch
  native tools, models, or MCP processes.
- Use only flags and reports from the installed CLI. Check `chameleon --help`
  and `chameleon version` first.
- An invocation of this skill grants no extra authority.

## Authority loop

Before a step, tell the person what changes and where. Name the choice, its
default, and the skip option. State what stays untouched or inactive. Give the
preview and apply commands.

Use `--dry-run` before non-trivial changes when the command supports it. Read
`Conflicts` and `Proposed` in the preview. Stop when the preview is unclear or
reports a conflict. Ask authority for one effect only. Run one command.
Validate with `check` or a list command. Report what is ready before the next
step.

If the person declines, skip an optional step or stop unchanged. A skipped
optional piece is valid. Angle-bracket tokens in command syntax mark required
values. Replace them with approved values. References state when commands use
literal example values.

## Start from verified state

1. Run `chameleon --help` and `chameleon version`. `--version` prints the same
   identity.
   - The format is `chameleon <version> (<source>)`.
   - A local build prints `dev` for both values. Do not guess a release, tag,
     or schema.
   - If the CLI is missing, ask about an approved existing source checkout.
     Do not clone or fetch source.
   - In that checkout, `scripts/setup.sh --install` prepares pinned tools
     under `.tools/`.
   - `just build` builds `bin/chameleon`. Use `.tools/bin/just build` when
     `.tools/bin` is not on `PATH`.
   - Help and version success does not prove `init` can write a fresh harness.
   - A dev build can run `init` only when `CHAMELEON_SCHEMA_SOURCE_REF` names
     a full lowercase local commit. The commit schemas must match `schemas/`.
   - Ask the person to supply a verified build or commit. Do not invent one.
   - Release identity is injected at build time. No `VERSION` file exists.
   - Do not claim installer, Homebrew, or published release availability.
2. Select the harness root with the person.
   - Management commands accept `--root <harness>`.
   - Chameleon never bypasses an invalid explicit root.
   - Without `--root`, it finds the nearest `chameleon.yaml` upward from the
     current directory.
   - `init` accepts `[path]`, `--root <dir>`, or the current directory.
   - Do not combine a positional path with `--root`.
   - `init` never searches parent directories.
3. Read-only discovery needs no write authority. Run `check` when
   `chameleon.yaml` exists.
   - Add `mcp list`, `scope list`, `skill-profile list`, or `skill list` when
     useful. Use `--format json` where supported.
4. Read the report.
   - Exit `0` means no errors. Warnings can remain.
   - Exit `1` means validation findings or a conflict.
   - Exit `2` means invocation, root, read, or incomplete I/O failure.
5. When `chameleon.yaml` exists, do not run `init`. Resume from the next
   unfinished step.
6. On return, verify state again. Do not trust an assumed result.
7. Ask what the person wants when the goal is unclear. Propose the smallest
   next step. Offer to skip optional MCP, remote skills, extra scopes, or
   profiles.

## Short setup path

Follow these steps in order. Use the references for longer examples. Do not
load every reference to start.

1. **Initialize an absent harness.** Preview `chameleon init <path> --dry-run`.
   Explain the router choice, Markdown ceiling, locations, and state folder.
   Ask authority for the apply. Validate with `chameleon --root <harness> check`.
   - Default router mode is `file`. It writes `ROUTER.md` and one owned section
     in `AGENTS.md`. `--omit-router-file` embeds routing in `AGENTS.md`.
   - Default `markdown.max_lines` is `300`. Edit the authored manifest for a
     positive override or `null`. `null` disables only line ceilings.
     `markdown.overrides` sets exact harness-relative ceilings.
   - Default locations are `rules`, `agents`, `skills`, `adapters`, and
     `.chameleon`. Init adds scope `shared`, profile `default`, and an empty
     version 1 skills lock.
   - Init adds the state folder to `.gitignore` when needed. It adopts no
     existing rules, skills, or adapter settings.
   - Keep the generated schema modeline pinned. Preserve user bytes and modes
     when you edit the authored manifest.
   - Before you change the folder of a nonempty configured container, stop.
     Ask for a separate migration decision. A folder change never moves or
     adopts old files, receipts, or lock entries.
2. **Add rule guidance when wanted.** Optional.
   - Preview and apply `rules add <name> [--path <dotted>]`.
   - Edit the authored draft to active guidance. Preview and apply
     `rules sync [--path <dotted>]`.
   - `--path` is directory-only dotted nesting. The name is the leaf stem.
   - Active rules need a meaningful description, body, `x-chameleon-when`,
     and `x-chameleon-unless`. Routing lists metadata and no rule bodies.
   - Skip rules when none are wanted.
3. **Add agent roles when wanted.** Optional.
   - Preview and apply `agent add <id>`. Edit the authored draft to active
     role instructions. Preview and apply `agent sync`.
   - Use a unique, literal, portable lower-case `id`. Agents are not routing
     entries.
   - Skip agents when none are wanted.
4. **Declare MCP servers when wanted.** Optional.
   - Prepare one harness-relative YAML server object. Preview and apply
     `mcp add <id> --file <relative.yaml>`.
   - New declarations are always disabled. Use environment names only. Never
     ask for a value or probe a server.
   - Explain that `sync --apply` reconciles one selected adapter configuration
     root. With the OpenCode adapter, OpenCode can then reload and start or
     connect enabled MCPs.
   - Skip MCP when none are wanted.
5. **Organize scopes and profiles when needed.** Optional.
   - Init declares scope `shared` and profile `default`.
   - Preview and apply `scope add` or `skill-profile add`. Verify with the list
     commands.
   - Profiles compose scopes without precedence. Duplicate exported skill IDs
     collide. Profiles do not activate native tools.
   - Skip extra scopes and profiles until needed.
6. **Add skills to a scope when wanted.** Optional.
   - Use `skill declare` for a tree already under the scope root.
   - Use `skill import` to copy one explicit external directory.
   - Use `skill install` for an exact GitHub skill tree.
   - Keep one generated `chameleon.skills.lock.json`. Use `skill lock` only
     for explicit local refreshes.
   - `skill lock` never blesses remote drift. Never hand-edit the lock or the
     ownership receipt.
   - Skip remote skills when none are wanted.
7. **Validate, stage, and optionally apply.**
   - Run `chameleon --root <harness> check --format text`. `doctor` is its
     alias.
   - Offline validation is not a network or MCP health probe. It never writes,
     stages, starts processes, or resolves secrets.
   - Run ordinary `sync` or `skill sync` to stage offline output. Staging does
     not activate native policy or advance remote content.
   - Treat `sync --apply` as a separate consent boundary for one selected
     adapter configuration root. Preview it. Explain the reload and
     enabled-MCP effect.
   - Real apply writes linked or copied payload according to manifest
     `integration.mode` (default `symlink`) and only explicit apply advances
     applied bytes. For OpenCode, real apply prints a notice that OpenCode may
     reload settings and start or connect enabled MCPs.
   - Use `--config-dir` only with `sync --apply` or read-only `check`/`doctor`.
     Ordinary `sync` rejects it.
   - `check` validates acknowledged apply output and backing ownership. It
     does not prove a fresh export or final effective policy.
   - Do not claim wholesale replacement, automatic rollback, or adoption of
     unknown links, receipts, or backing trees.
8. **Resume or stop safely.**
   - On resume, inspect the manifest, lock, lists, and `check`. Keep edits.
     Continue only the next unfinished accepted step. Keep skipped pieces
     absent.
   - On conflict or partial commit, inspect and report. Stop. Ask for renewed
     authority before another write.
   - Never force overwrite, adopt unknown ownership, delete files to restart,
     edit generated state, execute payload code, or retry blindly.
   - Never claim automatic rollback. A failed commit can leave partial results.

## Reference routing

Read only the reference that matches the current task.

| Task trigger | Reference |
| --- | --- |
| Detailed init, rules, agents, MCP, scope, profile, or local skill examples | [Setup examples](references/setup.md) |
| Remote install, locked restore, update, removal, move, toggle, repair, or stage and apply details | [Skill lifecycle](references/skill-lifecycle.md) |
| Validation findings, conflicts, lock drift, partial commits, or resume recovery | [Diagnostics](references/diagnostics.md) |

## Finish

Before you hand off, state what the harness contains. Name skipped optional
pieces. List any warning or unresolved conflict. Give the safest next action.
Claim no native activation, credential validity, or remote availability beyond
reported facts.
