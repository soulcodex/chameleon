---
title: Manifest reference
description: Author intent in one chameleon.yaml with colocated locations, memberships and options.
---

`chameleon.yaml` is the sole authoring manifest. The API identity is
`chameleon.soulcodex.link/v1alpha`. It is independent of CLI SemVer, lock schema
version and OKF version, and does not provision a hostname or select a remote validator.

## Minimal organizing shape

The manifest groups resource locations, membership and options together.
Generated YAML includes a version-pinned schema modeline.

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/v0.1.0/schemas/chameleon.schema.json
api_version: chameleon.soulcodex.link/v1alpha
markdown:
  max_lines: 300
router:
  mode: file
locations:
  rules:
    folder: rules
    entries: []
  agents:
    folder: agents
    entries: []
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: { path: shared }
    profiles:
      default: { scopes: [shared] }
    entries: []
  adapters:
    folder: adapters
    entries: []
  state:
    folder: .chameleon
mcp:
  servers: {}
```

Empty unused categories are valid. Init does not register missing source files
or invent an adapter settings path. Chameleon-owned serialized field names use
`snake_case`. Adapter and standard fields retain their owner’s spelling.

## Locations and path bases

| Value                                              | Relative to         |
| -------------------------------------------------- | ------------------- |
| `locations.rules.entries[].path`                   | Rules container     |
| `locations.agents.entries[].path`                  | Agents container    |
| `locations.skills.scopes.<scope>.path`             | Skills container    |
| Declared local skill `source.path` and destination | Selected scope root |
| `locations.adapters.entries[].path`                | Adapters container  |
| Derived staging and receipts                       | State container     |
| Remote `source.skill_path`                         | Upstream repository |
| Markdown override keys and generated router links  | Harness root        |

A folder is one lower-case portable component, optionally beginning with a dot.
It cannot be empty, absolute, a separator path or a reserved control filename.
Configured categories must be distinct and nonoverlapping.

Changing a folder changes resolution only. It never implicitly moves files,
falls back to an old folder or transfers adapter ownership. Adapter
destinations follow the selected adapter’s configuration contract.

## Markdown policy

Omitted `markdown.max_lines` defaults to 300 physical lines. A positive integer
selects another ceiling. Explicit `null` disables source/generated Markdown
ceilings, while schema, path, metadata, ID, ownership and export checks remain.

Set exact harness-relative limits under `markdown.overrides`. This fragment
allows 500 lines in `rules/anti-slop.md` and keeps the default limit at 300:

```yaml
markdown:
  max_lines: 300
  overrides:
    rules/anti-slop.md: 500
```

Exact-path overrides are positive integers. They have no effect while the
global ceiling is disabled, then apply again when it is re-enabled. Zero,
negative, boolean and string limits are invalid. See
[Markdown and OKF](/reference/markdown/).

## Editor schema versus CLI validation

Chameleon embeds its schemas in the binary. Generated files reference
version-pinned raw GitHub URLs for editor support.

Editors may fetch a modeline independently. CLI validation uses known embedded
schemas with network loading disabled. A user modeline never chooses CLI
validation authority. Standalone MCP files and manifest fragments have different
schema entrypoints/envelopes.
