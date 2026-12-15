# Chameleon identity and retirement inventory

## Current execution boundary

Slice 01 starts from the validated local rollup at
a073f6ed1a4ea267070ecc36f17f8c1069da18ab. The owner authorized the in-place
provider rename, which succeeded. Source retirement and public-site changes have
not occurred. The owner resumed the plan after the checkpoint. Fresh readbacks
pass, and this slice is source-ready for review before local integration.

## Verified identity snapshot

The pre-rename authenticated GitHub snapshot on 2026-12-15 identified
soulcodex/agentic as
public, repository ID1169489663 and nodeR_kgDORbT-_w, with default branch main
and admin permission for the authenticated owner. These IDs match the accepted
RFC. The selected target soulcodex/chameleon returned authenticated404, which is
not a reservation or a guarantee that rename validation will accept the name. No
tags/releases or repository webhooks were returned by the bounded reads. No
credentials were read or printed.

The local rollup is migration/chameleon. Slice 01 uses its own
migration/chameleon-slice-01 worktree at the exact recorded rollup base. The
unrelated primary checkout is coordination-only and must remain unchanged.

## Existing integration implications

- GitHub Pages is configured with build_type workflow and custom domain
  agentic.soulcodex.link. Deploy Docs is active, triggered by docs/** on main or
  workflow_dispatch. Local source integration cannot trigger it. Do not change
  DNS, domains, Pages settings, workflow state or deployment integration here.
- Validate & Index, SAST and Dependabot Updates are active. The checked-in
  workflows use third-party action references, no soulcodex/agentic self-action
  reference or root action.yml/action.yaml was found.
- README advertises the old raw GitHub install.sh URL and repository/Codecov
  badges. Issue/security links and MkDocs repo metadata use the old slug.
  Git/web redirects do not alone prove raw-content, Pages or external service
  continuity. Bounded actual post-rename reads now verify the named paths.
- Release/App installation identities, future trusted release configuration and
  cloud integration ownership are not established by this source scan. Do not
  infer credentials or activation permission from the repository name/owner.

## Retirement ownership

| Existing surface | Consumer and disposition |
| --- | --- |
| bin/agentic, install.sh, tooling/lib/install.sh | Legacy CLI and installer. Inventory now, retire in Slice 13 after the new public journey is proven |
| agents/, profiles/, index/, tooling/lib/compose.sh and sync paths | Old curated composition/catalog product, not the user's future harness sources. Retirement belongs to Slice 13 |
| skills/ catalog and deployment tooling | Legacy library and acquisition bridge. Replace through the full Go-native skill lifecycle and retire obsolete source in Slice 13, preserve required attribution |
| vendors/ and native switch/generation scripts | Six-adapter legacy library. OpenCode M1 gets its own staged/owned adapter, no parity or compatibility alias obligation |
| schemas/ legacy declarations | Inventory callers, replace with the canonical Chameleon schema suite in owning feature slices, retire only after proven callers move |
| README.md, docs/commands.md and source docs | Keep available behavior truthful, update changed CLI references in their owning slices and retire obsolete product claims in Slice 13 |
| docs/.mkdocs, docs assets and Deploy Docs | Independent docs owner controls replacement/retirement. Preserve active hosting until authorized cutover, no incidental deployment |
| .github/ contribution/security/templates/CODEOWNERS and scanners | Reconcile by actual ownership in foundation/OSS/CI slices. Preserve required validate and protections, no blanket security cleanup |
| justfile and repository AGENTS.md | Foundation owns current build/quality/contributor routing, retirement slice removes obsolete recipes/contracts only after their callers move |
| docs/rfcs/ | Accepted architecture and current migration plan, not obsolete public Agentic content. Preserve through later retirement |

## Completion gate

Before declaring Slice 01 complete, record authorized rename acceptance and
before/after exact repository IDs/source refs, old/new Git and web redirect
readback, affected integration disposition, and only authorized local remote
metadata changes. A Git revert cannot undo provider state. Unknown ownership,
blocked authority or a concrete continuity risk requires a checkpoint and owner
decision, not a guessed fallback or a replacement repository.

## Rename decision gate

Official GitHub guidance recommends the existing Pages custom-domain setup to
avoid a repository-name change affecting the site URL. It guarantees ordinary
Git/web redirects but excludes project-site URLs and action reuse. It does not
provide a repository-rename guarantee for raw.githubusercontent.com paths.
The old raw install.sh URL remains advertised in the current README. This is a
continuity uncertainty, not a verified outage or a new Agentic compatibility
requirement. Keep the old slug unused and verify that URL after any authorized
rename. The domain, DNS, Pages configuration and credentials remain untouched.

The owner explicitly authorized the exact rename and accepted the legacy raw
installer uncertainty. The rename succeeded, retaining repository IDs/main and
Pages custom-domain binding. An immediate old-web final-URL assertion failed,
then one bounded read-only diagnostic returned the expected redirect/HTTP200,
working old/new Git refs, unchanged raw installer bytes and docs HTTP200.
The first response URL was not captured. Short-lived rename propagation or
cache behavior is plausible, not proven. The owner resumed execution after
that checkpoint. Fresh old/new web/Git refs, raw bytes and docs checks pass.
The canonical origin slug is updated with its transport preserved. No rename-
back, replacement repository, old-slug recreation or hosting workaround is used.

Sources:
[GitHub repository rename](https://docs.github.com/en/repositories/creating-and-managing-repositories/renaming-a-repository),
[Pages custom-domain ownership](https://docs.github.com/en/pages/configuring-a-custom-domain-for-your-github-pages-site/managing-a-custom-domain-for-your-github-pages-site).

## Authorized repository metadata

After rename, the owner requested updated repository description/topics and
temporary removal of its website link. The GitHub About description now matches
the personal harness/Go/OpenCode-first direction. Topics are agent-harness,
ai-agents, cli, configuration-management, golang, mcp, opencode and skills.
The homepage field is empty. Independent REST/GraphQL readbacks verify the same
repository IDs and exact fields. Pages build type/custom-domain binding and DNS
were not changed. This does not unpublish the current site or activate new docs.

## Slice acceptance evidence

Before and after provider state share repository ID1169489663 and node
R_kgDORbT-_w. The canonical full name is soulcodex/chameleon, default main is
92bc9e49ec420cf0b7887f3bf35be730d8ee093e. Fresh public old/new Git main refs
match that same source. The old web URL resolves to the new repository with
HTTP200. The advertised legacy raw install.sh is HTTP200 with SHA-256
c95ebaea0af48c919b2f2fbf45f1066e234198da1a10ded37b689b602da2862f, unchanged from
pre-rename. Existing docs HTTPS returns200 and retains the same Pages domain. No
content from those HTTP responses was executed.

Repository About metadata is checked separately from implementation source.
Preserve later owner edits to the description, do not overwrite them from an old
snapshot. The homepage remains empty and the eight current topics match the
owner-requested product direction. No tag/release/App/credential/protection,
DNS, publishing, native apply or old-source retirement occurred. Only the
planned local origin URL changed, preserving transport and other remotes.

Validation is Markdown/static plus direct provider/HTTP/Git readbacks. No Go
behavioral suite or refactor applies to this identity-only architecture slice.
The unknown cause of the initial redirect assertion remains documented, not
misreported as a verified platform defect or an ongoing outage. Later source
and live activation still require their own exact-head/runtime evidence.
