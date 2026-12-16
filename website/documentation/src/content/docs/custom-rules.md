---
title: Rules and lazy routing
description: Keep guidance in its configured container and load it only when applicable.
---

Rules are Markdown sources inside the manifest's rules container. Their
metadata describes when guidance applies and when it should be skipped.
Routing exposes those decisions without eagerly importing every rule body.

## Create and edit a rule

```sh
chameleon rules add anti-slop
chameleon rules add go --path=ddd
```

With the default container these create `rules/anti-slop.md` and
`rules/ddd/go.md`. The positional argument is the rule name without the `.md`
extension. `--path` supplies only nested directories. To change the container, edit
`locations.rules.folder` in the [manifest](/reference/manifest/).

An active rule can contain:

```md
---
type: Guidance
title: Direct writing
description: Use concrete language in user-facing prose.
status: stable
x-chameleon-when:
  - Writing or reviewing user-facing prose
x-chameleon-unless:
  - Preserving a verbatim quotation
---

Use active verbs and name the actor. Remove sentences that add no information.
```

The `x-chameleon-*` fields are Chameleon extensions. See
[Markdown and OKF](/reference/markdown/) for the distinction.

## File and inline routing

File mode creates `ROUTER.md` with rule paths, descriptions, applicability and
skip criteria. Exactly one managed AGENTS section points to that router.
The table does not inline rule bodies, agent prompts or skills.

`--omit-router-file` chooses inline mode, where the table lives in the managed
AGENTS section. Switching modes updates the owned section without duplication.
An unmanaged router or malformed markers is a conflict, not permission to
overwrite it.

## Reconcile a selected scope

```sh
chameleon rules sync
chameleon rules sync --path=ddd
```

Sync reconciles valid sources and membership only in the configured container
or selected subtree. It does not scan the whole repository, convert arbitrary
frontmatter or adopt a root-level `anti-slop.md`.

Draft/deprecated rules are not advertised as active. Check validates structural
reachability and metadata. It cannot prove that an LLM followed the guidance.

## Delete deliberately

```sh
chameleon rules delete go --path=ddd
```

Deletion uses the same leaf/nesting resolver. It removes the owned registered
source and membership, while preserving unrelated and adapter destination files.
Use `--dry-run` to review a proposed change before writing files.
