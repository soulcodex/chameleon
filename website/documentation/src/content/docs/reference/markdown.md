---
title: Markdown and OKF
description: Understand physical line budgets, rule metadata and the boundary between OKF and Chameleon extensions.
---

Markdown owns guidance and prompt bodies. Chameleon preserves unowned content
and validates the complete proposed source and generated Markdown before writes.

## Physical line budgets

The default ceiling is 300 physical lines. Frontmatter, blank lines and fences
count. CRLF counts as one terminator, and a final newline does not add a phantom
line. No automatic truncation, splitting or force bypass is part of the contract.

Manifest `markdown.max_lines: null` disables only source/generated Markdown
ceilings. Other structural and ownership validation still runs. Positive
exact-path limits in `markdown.overrides` take effect when the global ceiling is enabled.

Generated AGENTS, ROUTER and final generated Markdown must fit their effective
budgets when enforcement is enabled. Unrelated Markdown outside the managed
resource set is not silently adopted.

## Open Knowledge Format

Chameleon uses Open Knowledge Format v0.3. An OKF concept requires
`type`. Its identity derives from its relative bundle path.
Chameleon uses YAML 1.2 core semantics and diagnoses duplicate keys.

| Source          | Metadata                                                                    |
| --------------- | --------------------------------------------------------------------------- |
| Rule            | `type: Guidance`, description and explicit applicability for active routing |
| Agent           | `type: Agent`, role `id`, description and prompt body                       |
| Skill           | Its portable SKILL metadata and resources, not necessarily an OKF concept   |
| AGENTS / ROUTER | May remain plain Markdown                                                   |

Agent `id` is a Chameleon extension, not OKF concept identity.
`x-chameleon-when` and `x-chameleon-unless` are namespaced Chameleon routing
extensions. An id-only frontmatter block is not automatically an OKF concept.

## Draft, stable and deprecated

New scaffolds may be valid drafts. They are registered without being
advertised as active guidance. Authors supply meaningful descriptions,
applicability and content. Deprecated material is not silently exported as active.

Unknown metadata and unchanged body content are preserved. Chameleon does not
infer a model, privilege policy or full agent prompt from a filename.

## Advisories and errors

An ordinary broken knowledge link or missing optional OKF metadata can be an
advisory. A missing declared resource, duplicate agent ID or broken required
router target is a Chameleon validation error. Do not confuse Chameleon's
stronger resource profile with an OKF requirement or full OKF attestation.
