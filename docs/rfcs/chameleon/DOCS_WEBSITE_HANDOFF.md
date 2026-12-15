# DOCS_WEBSITE_HANDOFF: Chameleon

- Status: Planning handoff. No site implementation, repository rename or hosting
  change has run.
- Owner: soulcodex. Execution belongs to the independent documentation
  workstream.
- Scope: Documentation only. Astro + Starlight in a private `website/` pnpm
  workspace, deployed with Cloudflare Workers Static Assets, project-local
  Wrangler and Workers Builds. No marketing app now.
- Required design workflow: Impeccable for website UX/UI design,
  implementation and visual acceptance.
- Product authority: [Chameleon RFC](../0001-chameleon-portable-harness.md),
  accepted by the owner but unimplemented. Its commands/schema are inputs, not
  evidence of shipped behavior.
- Supersedes: The Agentic product brief in the historical planning directory.
  Agentic compatibility, curated profiles, application starters and six-vendor
  parity are withdrawn.

## Task

Build Chameleon documentation for people who maintain their own personal config
repository as a portable agent harness. Explain how they keep rules, agents, MCP
definitions and complete scoped skill management under their control, validate
that harness and explicitly register its native view in OpenCode. Chameleon is a
Go CLI, not an instruction library, project scaffolder, hosted agent runtime or
MCP supervisor.

The surface mode is **Read**. Success is understanding ownership, following a
safe first harness workflow and finding an exact command, manifest field or
diagnostic. Use a documentation home with concise orientation and task-based
links, not a promotional hero, campaign copy, pricing, sales CTA or speculative
product promises.

### Complete outcome

1. A docs-only Astro/Starlight app with truthful version status, Chameleon
   identity, responsive light/dark reading, navigation and usable search.
2. A coherent Chameleon information architecture and verified examples for
   supported behavior. Remove obsolete Agentic profile/starter/compose claims
   instead of porting them into the new product.
3. Original owner-supplied Chameleon assets preserved with provenance, hashes
   and deliberately chosen roles, including the corrected Chameleon-lettered
   sticker.
4. Local static/build/browser evidence. With separate activation authority,
   publish a docs-only assets Worker through Workers Builds at
   `https://docs.chameleon.soulcodex.link/`, establish the permanent old-host
   redirect and verify retirement of any actual old Pages ownership.
5. One public documentation source, independent of the CLI release graph. Report
   local preparation separately from live cutover.

### Mandatory design workflow: Impeccable

The owner requires the installed `impeccable` skill.
Use the installed skill for Chameleon public-website UX/UI design,
implementation, critique, audit and refinement. This also applies to a future
marketing application if separately commissioned. Skill use is a delivery
requirement, not an optional final polish pass.

For authorized website implementation:

1. Read the skill and run its resolved `scripts/impeccable context` launcher
   once per session, from the actual docs worktree with
   `--target website/documentation`. Follow its context directives and explicit
   launcher fallback if needed. This planning directory currently has no
   PRODUCT.md, DESIGN.md or surface brief. Recheck the implementation worktree
   and complete missing product context before designing a new surface.
2. Follow the relevant playbook, including `reference/new-work.md` for the new
   documentation surface and its Read guidance. Record **Read** in the docs
   surface brief. Keep product/design context discoverable under the website
   workspace with one source owner and internal guidance in `website/docs/`.
   Reuse settled reader intent, product constraints, artwork and exact palette.
3. Read `reference/craft-floor.md` immediately before UI edits. Apply the full
   selected workflow, including required design decisions, rather than treating
   this handoff as a substitute for the skill.
4. Inspect actual rendered desktop/mobile layouts in light/dark and exercise
   reader interactions. Use the skill's capture and, when no hook is active,
   detector workflow. Fix findings in batches and verify the result. Complete
   its required finish-review and design-documentation steps for the selected
   workflow, including the shipped specialist agents where directed.

Preserve the supplied brand commitments throughout. Skill defaults do not
authorize replacement artwork, palette changes, marketing scope or publication.
This planning update records the requirement without starting site design.

### Product content contract

Before writing command/schema/task content, read
[website/product.md](website/product.md). It owns reader tasks, safe examples,
manifest/schema/skill semantics and unreleased-versus-shipped claims.

## Context

### Sources and baseline

- Working checkout: `/Users/soulcodex/Code/Personal/agentic`. It contains
  unrelated user changes and is coordination-only. Refresh the actual baseline
  and create a dedicated verified docs worktree before any implementation.

- Repository intent: rename the existing `soulcodex/agentic` in place to
  `soulcodex/chameleon`, retaining repository identity/history/stargazers. The
  Go/repository owner owns that separate activation gate. Do not create a
  replacement/fork or claim the rename has happened.

- Historical main snapshot: `92bc9e49ec420cf0b7887f3bf35be730d8ee093e`. Current
  implementation/release/hosting state must be refreshed before use, not
  inferred from that snapshot or local branch.

- Historical docs sources: `docs/.mkdocs/mkdocs.yml`,
  `docs/.mkdocs/requirements.txt`, `docs/.mkdocs/overrides/main.html`, public
  `docs/*.md` and `.github/workflows/docs.yml`. These describe Agentic and a
  Pages deployment path, not authoritative Chameleon content or proof of a
  currently live Pages site.

- Valado reference snapshot: `a2b312a38a786a9574ddc7dfc5462e9c79bad13a`. Reuse
  its workspace/app/hosting ownership, not its branding, domains, marketing app,
  locales, videos, private Access policy or credentials. Verify
  implementation-date tooling compatibility before copying pins or commands.

- Owner-selected hostname intent, confirmed on 2026-12-15:

  | Hostname | Intended responsibility |
  | --- | --- |
  | `docs.chameleon.soulcodex.link` | Canonical Chameleon documentation, served by the documentation Worker |
  | `agentic.soulcodex.link` | Permanent HTTP 301 redirect to the new documentation origin |
  | `chameleon.soulcodex.link` | Optional future marketing origin, with no application, DNS or hosting work in this phase |

  Hostname and old-host disposition are settled planning decisions. Verify live
  account/zone/DNS/TLS ownership and obtain activation authority before writes.
  The old source configured `https://agentic.soulcodex.link/`, which is not
  proof of its current hosting. The redirect contract is in
  [website/hosting.md](website/hosting.md).

### Brand inputs and reading constraints

Before selecting assets, applying tokens or reviewing the rendered surface,
read [website/brand.md](website/brand.md). It owns original input hashes,
provenance, the accepted palette, image handling and reading/contrast rules.

### Workspace and application ownership

```text
website/
  package.json, pnpm-lock.yaml, pnpm-workspace.yaml, .node-version
  documentation/
    package.json, astro.config.ts, wrangler.jsonc
    src/content/docs/             public Chameleon documentation
    src/assets/brand/             selected originals and provenance
    src/styles/                   semantic Starlight theme mapping
    public/                       favicon/robots and static derivatives as needed
    dist/                         generated output, ignored
  docs/                           contributor/product/design/operations guidance
```

`website/` is an independent private pnpm workspace with pinned coherent tooling
and a frozen lockfile. Use direct pnpm setup, not Corepack.
`website/documentation/public/` is the documentation app's static directory, not
the deferred `website/public/` marketing app. If separately requested, that
sibling app may serve `https://chameleon.soulcodex.link/` without relocating the
documentation app or changing its canonical origin. Do not create that app, an
empty placeholder or a speculative shared runtime now.

Keep Astro output static, trailing slashes consistent, Starlight navigation/TOC
and Pagefind search. No SSR, database, dynamic Worker handler, new client
framework, analytics, authentication wall or remote content execution is needed.
Internal Go quality/RFC/runbook artifacts stay internal unless explicitly
selected as public content. Docs deploy independently of CLI
SemVer/release-please. Current compatible package/runtime pins are an
implementation check, not frozen by this handoff.

The CLI workstream also owns skills/chameleon-usage/SKILL.md and necessary
lazy references as portable usage guidance. Link its actual released source and
normal optional skill installation flow once verified. Coordinate command and
safety examples with that owner, without duplicating an entire second manual,
auto-installing it or treating agent guidance as extra execution authority.

### Information architecture and old routes

Proposed public navigation, to reconcile with implemented contracts before
publication:

| Group | Proposed pages |
| --- | --- |
| Start | Overview, installation, first personal harness, source/generated/native ownership |
| Guides | Rules and lazy routing, agents, MCP definitions and credentials, skill installation/scopes/updates/lockfile, OpenCode registration |
| Reference | CLI commands, manifest, Markdown/OKF profile, adapter capabilities, diagnostics/check/doctor |
| Troubleshooting | Line-budget errors, missing declarations/resources, duplicate IDs, env refs, ownership conflicts/drift and unsupported transports |

Retain useful familiar slugs such as `/getting-started/installation/`,
`/getting-started/quickstart/`, `/commands/`, `/skills/` and `/agents/` where
they fit Chameleon's actual content. Rewrite their bodies rather than preserving
Agentic semantics. Old `/profiles/`, multi-vendor `/vendors/`,
application-starter/deploy instructions and obsolete schemas are
**not compatibility obligations**. Inventory actual old routes/anchors and
record whether each is reused, intentionally retired or explicitly redirected.
Do not redirect unrelated pages to misleading replacements or return the docs
home with 200 for missing URLs. A real missing route must return 404.

The old content/route-parity and documentation-hostname-preservation
requirements are superseded by the product redefinition. The selected permanent
host redirect does not reinstate Agentic profiles, starters or vendor parity.
Preserve path/query by default at the host redirect, with explicit mappings
only for meaningful content replacements. Retired paths without a replacement
reach a real 404 at the new origin. Source routes remain historical inventory
until verified against actual hosting. Do not keep a legacy-profile support
portal or Agentic migration guide as a hidden release prerequisite.

### Deployment contract

Before hosting preparation, cutover, redirect or retirement, read
[website/hosting.md](website/hosting.md). It owns Workers Builds, exact-host
TLS/DNS, permanent redirect, ordered activation and recovery. No live authority
is conferred by this handoff.

## Boundaries

### Workstream coordination and authority

The docs workstream owns presentation/content, the documentation app/brand and
its hosting preparation/cutover. The CLI owner owns product behavior, schemas,
installers, release-please, binary/Homebrew publication, repository rename and
RFC status. This handoff grants no authority to implement those surfaces or the
user's personal harness.

Docs preparation can proceed independently of final migration merge. Accurate
command/schema content depends on implemented evidence. Required same-change
reference updates still accompany CLI contract changes under repository rules,
coordinated with the docs owner. This is not a reason to block unrelated Go work
on visual approval/hosting. Do not remove internal docs, unrelated
tooling/Python or user changes just to retire MkDocs.

Coordinate shared `validate.yml` checks with the CLI owner. Replace only the
obsolete docs-build responsibility, preserve relevant required-check
identities/dependencies and retain policy-only metadata release-PR skips. No new
publisher or change to Go release authority. README branding/install references
follow the same product-truth rule. Another repo's tap README/formula needs its
own authority. Keep README a small entrypoint like Valado's 100-line reference,
not a second documentation app. Link detailed CLI, contributor setup and
troubleshooting. CLI contributors use scripts/setup.sh on macOS/Linux, never a
website Node/pnpm setup merged into that script. Coordinate pinned rumdl and
project 300-physical-line Markdown checks for maintained .md/.mdx content, while
preserving generated changelog/legal ownership and policy-only release PRs.
Long temporary handoff/spec content must be split cohesively before committing,
not exempted wholesale from the project cap.

The CLI migration follows [local integration](MIGRATION_WORKFLOW.md): isolated
slice worktrees collect validated source into one rollup, followed by one
migration implementation PR against main. Supply required same-change docs
reference deltas through that boundary, without creating an automatic extra
website PR/deployment dependency. Preserve the independent docs ownership and
worktree/activation gates. CLI live release/Homebrew evidence follows its final
main merge, not local source integration.

Implementation requires a dedicated verified docs worktree and a separate
authorized implementation task. This planning artifact authorizes no repository
edit, PR publication, merge, external write, credential provisioning, production
deployment, integration setup, DNS/Pages change, destructive cleanup or history
rewrite. Never request token values in chat. Hostname intent is settled above.
Stop when resource ownership, exact-host TLS, live settings or required-check
policy cannot be established.

## Validation and return evidence

Before selecting checks, claiming completion or returning the workstream,
read [website/validation.md](website/validation.md). It owns the distinct
static/browser/live evidence scenarios, required handoff and primary sources.
A build or screenshot alone cannot prove hosting, source truth or interaction.
