---
title: Troubleshooting
description: Find the owner of a validation, resource, skill or adapter conflict before changing files.
---

Start with the exact command, selected harness root and reported relative
resource. Preserve unrelated source and adapter configuration.

## Markdown exceeds its budget

Reduce the source at its responsibility boundary or choose an explicit policy
limit in `chameleon.yaml`. Counts include frontmatter and blank lines. Exact-path
overrides must be positive. `max_lines: null` disables Markdown ceilings only,
not ownership or structural validation. Generated/adapter output also needs to fit.

## A declared source is missing

Check its owning `locations.<concept>.folder` and relative membership.
Changing a container does not move files or trigger fallback to an old folder.
Relocate sources explicitly, then reconcile the selected scope. A root-level
rule is not automatically adopted into the managed rules container.

## Duplicate IDs or profile collisions

Agent IDs must be unique across the managed agent scope, regardless of filename.
Skills use scope/ID identity in source, but a composed adapter profile cannot
produce duplicate output IDs. Rename or select the intended sources explicitly.
There is no silent precedence rule between shared and work scopes.

## Missing environment references

Keep credential values out of the manifest. Required names are errors for
enabled MCPs and warnings for disabled ones. A variable available during check
may still be absent in the agent tool's process. Chameleon does not load
`.env`, inspect OAuth sessions or probe the endpoint to infer a fix.

## Skill lock, payload or local-edit conflict

Use the single generated root lock. A missing locked payload calls for explicit
locked restoration, not an implicit latest install. Edited remote payloads block
update. Do not use relocking to bless unknown provenance or overwrite local edits.
See [skills and reproducibility](/skills/#one-generated-lock).

## Adapter apply conflict or drift

An unmanaged target, changed owned file or conflicting configuration key blocks
apply. Inspect ownership and the selected destination. Missing receipts do not
permit takeover. Moving the state folder does not transfer receipts. Preserve
unknown settings while reconciling, and consult the selected
[adapter's guide](/reference/adapters/) for its file and configuration conflicts.

## Unsupported transport or adapter capability

Use a declaration supported by the selected adapter.
Do not rename SSE to Streamable HTTP or remove unknown semantics merely to make
export succeed. See [adapter capabilities](/reference/adapters/).

## An operation stopped after some writes

Read the committed, failed and remaining actions. Stop concurrent editing and
inspect current source, staging and the adapter destination. Chameleon fails fast without
automatic rollback. It does not resume a guessed transaction or roll back MCP
processes/OAuth state. Re-run checks before a deliberate reconciliation.
