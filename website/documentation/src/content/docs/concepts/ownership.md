---
title: Understand ownership
description: Distinguish your canonical sources, generated staging and an adapter's destination.
---

Chameleon separates three places with different owners and effects. Keeping
them distinct lets you review changes before an agent tool consumes them.

| Place               | Purpose                                                            | When it changes                                     |
| ------------------- | ------------------------------------------------------------------ | --------------------------------------------------- |
| Your harness        | Canonical manifest, rules, agent prompts and skill intent/payloads | Your edits or an explicit source-management command |
| Derived staging     | Proposed adapter output and ownership records                      | A validated sync operation                          |
| Adapter destination | Installed configuration for the selected agent tool                | Explicit `sync --apply`                             |

## Canonical sources

`chameleon.yaml` is the authoring manifest. Resource paths use the reference bases
defined in the [manifest reference](/reference/manifest/#locations-and-path-bases).
Markdown owns guidance and prompt bodies. Skill
declarations describe intent. `chameleon.skills.lock.json` records resolved
integrity and provenance. The generated lock is not a second editable manifest.

The default containers are `rules`, `agents`, `skills`, `adapters` and
`.chameleon`. A [location edit](/reference/manifest/#locations-and-path-bases)
changes resolution. It does not move files, scan an old folder or transfer adapter
ownership receipts.

## Staging is a proposal

Sync derives routing and the selected locked skill profile into owned staging.
It keeps staging separate from installed adapter files, so editing or updating a
skill cannot activate it through a live staging symlink.

Offline checking and ordinary sync do not resolve a newer remote revision.
Acquisition, update and adapter apply are explicit operations with separate effects.

## Apply changes the adapter destination

Apply changes only the files and configuration keys owned by the selected adapter. It preserves
unrelated settings and refuses unmanaged collisions or observed drift.

The configured agent tool consumes the applied configuration. An enabled MCP declaration can
therefore cause a process launch or connection after apply. Chameleon does not
supervise those processes, test OAuth sessions or promise final runtime
precedence across the tool's configuration layers. Each
[adapter guide](/reference/adapters/) explains its destination and preserved settings.

## Failure and preservation

Mutators validate the complete proposed plan before content writes. Validation
failure preserves canonical harness, lock, payload and adapter destination content. Explicit
remote acquisition may use private scratch and network during that validation.

Commit-time I/O failure is different: Chameleon stops at the first failure and
reports committed, failed and remaining actions. It does not claim a
multi-file transaction or automatically roll changes back. Re-read the actual
state before reconciling a partial operation.
