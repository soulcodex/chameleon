# Distribution Oss

## First-party Chameleon usage skill

M1 includes skills/chameleon-usage/SKILL.md as a portable first-party product
usage skill, authored after the CLI contract is proven and before OSS/release
readiness. It teaches an agent to help people maintain their own harness via
Chameleon, not to take ownership of the tool implementation or bypass user
permissions. This one usage artifact does not revive the old curated library.
It is separate from the user's scoped source directories.

Keep standard portable skill discovery metadata, actual resource declarations
and a focused entrypoint usable with the default 300-line policy. Supporting
references are added only for cohesive conditional workflows and linked by
explicit task trigger/path. No agents/openai.yaml, vendor-specific wrappers,
private role prompts, new executable helper or duplicated full manual.

Guidance covers root/version/help discovery, manifest intent and generated lock,
rules/router/agents/MCP/env refs, generic skills scopes/profiles/install/update,
locked reproduction, offline check/sync, dry-run boundaries and explicit native
apply. It preserves user content and requires authority for the intended effect.
Remote inspection may use scratch/network, validation never tests MCP health,
--apply may trigger native MCP connections, and commit failures stop/report
partial state with no rollback. Do not print secret values or teach forceful
ownership takeover, blind generated-file edits or downloaded script execution.

Verify examples and diagnostic advice against the actual built CLI and schemas.
Maintain affected usage references with normal command-contract changes rather
than broadening metadata-only release PRs. Slice 14 prepares the repo skill and
references, validating normal install from a controlled exact prerelease
commit/ref. Slice 18 verifies installation from the actual published tag after
release. There is no circular requirement for a release to exist at Slice 14,
no auto-install/activation and no extra installer/wrapper. Prerelease acceptance
is actual metadata/resource validation, one isolated example workflow and
correct reference/authority/failure guidance, not a source-shape or
file-existence test.

## OSS readiness and license policy

The owner selected **Apache-2.0 for new Chameleon code** and the
**actual Valado OSS surface only**, not a generic GitHub community-health
checklist. Introduce LICENSE/NOTICE and contribution guidance with the Go
foundation, then complete the inventory in pre-release Slice 15. Current Agentic
was MIT. Preserve required MIT/third-party notices for retained material and
history, never imply that a repository rename retroactively removes granted
rights. Do not copy upstream organizer source for which no reuse license was
found.

Fresh Valado main is a2b312a38a786a9574ddc7dfc5462e9c79bad13a. Its verified
approach has LICENSE, NOTICE, THIRD_PARTY_NOTICES.md, CONTRIBUTING.md and README
license links. Per-target go-licenses generation and staged/digest-verified Go
LICENSE/PATENTS are included in every GoReleaser archive and checked by release
verification. The generated linked-module closure is Chameleon's, not Valado's
curated dependency table. Development-only tools are inventoried separately.

| Surface | Chameleon acceptance |
| --- | --- |
| LICENSE/NOTICE | New-code Apache-2.0 and Chameleon-specific copyright/attribution, retained legacy obligations recorded, no copied Valado brand or artwork terms |
| THIRD_PARTY_NOTICES | Actual linked dependencies/required texts, license/source provenance and release-generated per-target notices. Unknown/incompatible licenses block release for owner resolution |
| CONTRIBUTING | Small single-purpose PRs, understanding/responsibility for AI-assisted changes, current Go/CLI/schema commands and concrete validation evidence, no invented CLA/DCO |
| README/docs | Accurate license links and only checks/features/releases/Homebrew actually available at the selected source state |
| Release archives/tap | Project notices, generated dependency license/NOTICE/patent texts and verified Go texts in every target archive and installed attribution via the formula |
| Checks | Existing native Go/Markdown/workflow checks plus owning release-license generation/verification, no tests inspecting config/README source shape |

Valado does not provide SECURITY/conduct/support policies, issue/PR templates,
CODEOWNERS, Dependabot, a dedicated vulnerability/license CI workflow or generic
OSS checker. The owner chose not to add them just to satisfy an imagined parity
checklist. Retire obsolete Agentic-only instances/duplicates deliberately during
source/OSS reconciliation, unless an independently required CLI/release control
owns them. Do not remove trusted release-policy validation, mandatory Go lint or
the owner's required GitHub validate gate to copy Valado's currently weaker live
required-check settings. Existing SAST/security-check requirements must be
classified by their actual owner before retirement, not silently bypassed.

Pin go-licenses as a release-only tool. Prefer direct generator commands and
GoReleaser mappings. A small release-owned Go-text staging/digest helper is
justified only where that real verification boundary cannot be expressed
natively, not as a new generic wrapper/checker. Actual target archive inspection
and missing/tampered-notice rejection prove compliance packaging, not mocked
source-field tests. Repository settings, public metadata, private vulnerability
reporting, credentials and publication remain separately authorized activation
steps. No security response-time promise or stale Valado publication claim is
inherited. Website implementation/deployment stays with its independent owner.

## Release and distribution

The owner-selected stack is **GoReleaser + release-please**, with one release
lane rather than two independent publishers:

| Owner | Responsibility |
| --- | --- |
| release-please | Version/changelog metadata, release PRs and the verified tag/draft-release handoff |
| GoReleaser | Reproducible binary builds, platform archives, checksums and signing-artifact packaging from the verified source/tag |
| Release workflow | Coordinate validation, native smoke, retained bundle/draft identity, final publication and the stable Homebrew PR lane |

Do not reimplement either tool's standard responsibilities or allow a separate
GoReleaser/tag-triggered workflow to race the selected publication lane.

Publish Chameleon v0.1.0 from the renamed repository only after M1 acceptance.
VERSION remains the editable product source and GoReleaser injects
version/source identity. Rehearse release-please with a committed empty release
manifest, root package, release-as 0.1.0 and include-component-in-tag false,
asserting PR version 0.1.0 and tag v0.1.0. Do not seed 0.1.0 as an already
released version. bootstrap-sha only limits changelog history. Remove/update
release-as after the initial release PR merges so it cannot pin future releases.
Pin the verified configuration, actions, toolchain and dependency licenses
before enabling publishing.

Retain the approved release flow: full validation of exact main SHA,
release-please metadata PR or draft, verified source/tag, build once, native
artifact smoke, checksums/signing, retained bundle identity, upload exact draft,
verify, publish, then stable Homebrew update. No parallel tag/release workflow
publisher, no mutable-main build, no published-asset replacement or tag rewrite.

A small required GitHub Actions validate/policy gate runs on release-please PRs.
Use policy code from an immutable trusted base revision, never PR-modified
policy under privileged credentials. Authenticate a same-repo App identity and
head-bound metadata-only changes to VERSION/CHANGELOG/manifest. Normal PRs run
full applicable lint/tests. No build/test/docs/security/coverage on the valid
metadata PR, no paths-ignore/skip-ci/bot bypass, and no success on
failed/cancelled validation dependencies. Full main validation precedes
publication. Credentials and external activation are separately authorized and
never available to PR source execution.

Required distribution is Darwin/Linux amd64/arm64 verified binaries, user-local
installer with explicit version/ownership/integrity handling and
**Formula/chameleon.rb in soulcodex/homebrew-tap after each stable release**.
Canonical install is `brew install soulcodex/tap/chameleon`. No Agentic formula
is needed. The formula installs the project/dependency attribution files as well
as the binary, following the verified Valado archive/license approach. Tap
update uses matching tag/archive/checksums and excludes drafts/prereleases. The
owner-selected trusted release App follows the current local Valado main
reference: create/reuse one deterministic release branch and bounded formula PR,
validate its App identity/base/head/complete changed paths and exact rendered
formula bytes against the current stable release, then automatically perform a
direct App-authenticated squash merge through its authorized pull_request-only
bypass. Bind the REST merge to the admitted head SHA and read back merged state,
squash commit and formula bytes. This is the requested open-PR-and-auto-merge
outcome, not a deferred GitHub native auto-merge request. No human approval,
second-bot approval or native auto-merge dependency is added. Ordinary PRs
retain one-review protection and only the owner direct-pushes. Reverify live App
identity, installation scope and bypass actors, never infer them from old
snapshots or reuse Valado secrets. Retry a failed tap update without
republishing the CLI, duplicating changes or downgrading a newer formula.

## Separate documentation workstream

The revised [DOCS_WEBSITE_HANDOFF.md](../DOCS_WEBSITE_HANDOFF.md) owns docs
only, not a marketing app. Preserve the accepted Astro/Starlight + Workers
Static Assets/Wrangler/Workers Builds direction and safe retirement of verified
Pages ownership. Source artwork from `~/Downloads/chameleon-*.png`: the
inspected wordmark says chameleon, the mascot is usable, and the optional
GitHub-app portrait is not transparent. The corrected sticker also says
chameleon and is available as an optional supporting illustration. The handoff
records exact inputs/hashes and Chameleon-specific reader tasks. Old
profile/starter content and route-parity obligations are superseded. The owner
selected `https://docs.chameleon.soulcodex.link/` for documentation and a
permanent HTTP 301 redirect from `agentic.soulcodex.link`, preserving path/query
with explicit meaningful route mappings. `https://chameleon.soulcodex.link/` is
only an optional future marketing origin, with no marketing app now. These are
settled hostname intentions, not evidence of live DNS/TLS or activation. Do not
generate replacements or modify original Downloads assets in this workstream.

Impeccable is mandatory for website UX/UI design, implementation and visual
acceptance. The docs surface uses Read mode. Follow the installed skill's
context, applicable playbooks, rendered checks and required review/documentation
workflow while preserving the supplied Chameleon artwork and palette. The
website handoff owns the receiving-agent requirements. This adds no marketing
implementation or hosting activation authority.

Documentation can prepare independently and never gates Go code on
artwork/hosting. The implementation owner supplies verified
command/schema/release deltas, and the docs owner coordinates any required
same-change reference update. Shared validation job/check changes are
coordinated without transferring release authority or enabling docs secrets in
PRs. Product rename does not automatically rename a hostname or authorize
DNS/Pages/Cloudflare changes.
