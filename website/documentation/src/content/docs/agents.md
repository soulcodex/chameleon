---
title: Agents
description: Manage portable role identities and prompt bodies separately from model and permission settings in the agent tool.
---

An agent source contains a role identity, description and prompt body. Model,
mode and permission choices belong to adapter settings or the agent tool’s
own defaults. A filename does not grant capabilities.

## Define a role

```sh
chameleon agent add architect
```

The default source is `agents/architect.md`. Membership is relative to
`locations.agents.folder`. IDs are not restricted to a fixed set of roles.

Define the role in its Markdown source:

```md
---
type: Agent
id: architect
description: Review module ownership and dependency direction.
status: stable
---

Identify the module that owns the requested behavior. Explain the affected
callers and suggest the smallest coherent change before widening scope.
```

`type: Agent` identifies an OKF concept type. The literal `id` is a Chameleon
extension, not OKF concept identity. An OKF concept's identity derives from its
relative bundle path. Renaming a source container does not rename the role ID.

## Keep IDs unique

Duplicate IDs anywhere in the managed agent scope are errors, even when the
files have different names. Check reports duplicates before export. A newly
scaffolded draft must gain meaningful content before it is treated as active.

## Reconcile or remove sources

```sh
chameleon agent sync
chameleon agent delete architect
```

These commands reconcile or remove registered source membership safely. They
do not infer a model, permission policy or complete role prompt from the name.

## Export through an adapter

An adapter maps the ID, description and prompt to the selected tool's agent
configuration. Model, mode and permission settings remain separate from the
portable prompt. Additional provenance stays in the source when the destination
has no matching field. Unsupported semantics produce a capability diagnostic
rather than silently disappearing.

Review the selected [adapter's guide](/reference/adapters/) before applying the configuration.
