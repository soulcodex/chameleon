---
title: Check, doctor and diagnostics
description: Interpret offline validation without treating it as repair, connectivity or runtime assurance.
---

`chameleon check` validates your harness offline without changing files.
`doctor` is an alias of the same engine, not a separate repair implementation.

```sh
chameleon check
chameleon check --format json
chameleon doctor
```

## What is checked

- Manifest structure, known schema/reference closure and configured locations.
- Declared membership, path confinement and required resources.
- Markdown budgets, frontmatter, active routing and duplicate role IDs.
- MCP transport/auth/environment-reference structure.
- Skill scopes/profiles, declaration/lock consistency and installed integrity.
- Selected owned adapter output drift and required router reachability.

## Exit status

| Status | Meaning                                         |
| ------ | ----------------------------------------------- |
| `0`    | No errors                                       |
| `1`    | Policy or resource validation findings          |
| `2`    | Invalid invocation or incomplete I/O validation |

Warnings are reported separately. JSON diagnostics carry stable code, severity,
relative resource path/location, message and actionable fix, with deterministic
ordering.

## What a successful check does not prove

Checking does not fetch a schema or skill, inspect the latest upstream revision,
start a process, invoke an agent tool, connect an MCP, repair files or look up resolved
credential values. Environment-name presence does not prove runtime availability
in a different process. Integrity is not a safety certification, agent compliance
guarantee or proof of least privilege.

Use explicit `skill check-updates` for network update inspection. Review the
selected [adapter's guide](/reference/adapters/) before applying its output.

## Resolve findings at their owner

Correct source/manifest mismatches in canonical files. Resolve duplicate IDs and
selected-profile collisions before export. Reconcile local payload edits before
an update. Preserve unknown adapter destination content when ownership is unclear.

For commit-time partial failures, re-read actual state before deciding how to
reconcile. Check reports current inconsistencies without claiming to have fixed
them. See [troubleshooting](/troubleshooting/).
