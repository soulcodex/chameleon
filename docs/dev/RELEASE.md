# Native Release and Homebrew Update

Chameleon releases directly from pushes to `main` after separate default-off
activation. Five linear Release jobs prepare, build, sign, publish and dispatch.
The independent Homebrew workflow updates one owned formula from a published tag.
No manual Release operation or operator run/artifact-ID input exists.

## Activation gates

All Release work is skipped unless the push targets `main` in
`soulcodex/chameleon` and repository variable
`CHAMELEON_RELEASE_AUTOMATION_ENABLED` is exactly `true`. The first job condition
runs before any App token mint. No created release means metadata-only work and
skipped build, sign, publish and dispatch jobs.

The Homebrew workflow has the same default-off variable and fixed
workflow-dispatch, repository, `refs/heads/main` and canonical `vX.Y.Z` checks
before trusted helper checkout. Source files assume these owner-managed external
inputs but do not provision or prove them: App client-ID variable
`CHAMELEON_AUTOMATION_APP_CLIENT_ID`, App private-key secret
`CHAMELEON_AUTOMATION_APP_PRIVATE_KEY`, environment `release` with
`deployment: false`, environment variables `CHAMELEON_GPG_PRIMARY_FINGERPRINT`
and `CHAMELEON_GPG_SIGNING_FINGERPRINT`, and environment secrets
`CHAMELEON_GPG_SIGNING_KEY` and `CHAMELEON_GPG_PASSPHRASE`. The signing key
secret contains only the configured signing-subkey export. Homebrew reads the
App credentials directly and scopes its tap token to `soulcodex/homebrew-tap`.

Environment policies, App installation and permissions, required workflow
protection, hosted runner and preinstalled Homebrew behavior, tap rulesets, and
signing availability remain external activation gates.

## Release jobs

`release.yml` runs on `push` to `main` with non-cancelling concurrency. Workflows
call `gh`, `git`, `gpg`, `go`, `docker` and `brew` directly. Python helpers read
captures and local files only; they decide, admit and verify, but do not execute
pipeline tools or write to providers.

1. **release-please** checks out the pushed source, captures the fixed repository
   and current main ref with native `gh api`, and validates push event,
   repository identity, main ref, activation and source SHA. It mints a
   repository-scoped metadata App token, verifies the expected App slug, runs
   pinned release-please, evaluates action outputs and captures the exact draft
   release, tag ref and zero-asset state. `release_lane.py select-release`
   requires the root-only canonical release fields and exact draft/tag/source
   agreement. The root cohort also updates `[project].version` in
   `ci/pyproject.toml` and only the `chameleon-python-quality` virtual package
   version in `ci/uv.lock` through exact TOML extra-file selectors. The lock
   selector uses `.name.value` because the pinned release-please TOML parser
   wraps scalar values. These CI metadata fields create no independent Python
   component, tag or release.
2. **build** has `contents: read` and no App or signing credential. It checks out
   the exact released source and lightweight tag, verifies clean status, installs
   pinned GoReleaser and go-licenses, builds four unsigned archives, and binds
   the retained unsigned identity. `verify.py unsigned --extract-binaries`, four
   visible `go version -m` calls, four visible `sha256sum` calls and isolated
   Docker verification prove archive safety, attribution, exact binary bytes and
   target build settings. The matching Linux binary also passes Docker smoke.
   Uploaded artifact name binds stage, source, producer run and attempt; returned
   artifact ID and SHA-256 digest are recorded.
3. **sign** runs in environment `release` with `deployment: false`, and only
   `actions: read` and `contents: read`. Native `gh api` captures the unsigned
   artifact metadata and exact producer run attempt. Pure selection and local
   identity verification bind stage, canonical name, source, repository, branch,
   expiry, digest and actual producer attempt. The exact artifact is downloaded
   and reverified, including build-info captures and Docker unsigned verification,
   before signed material is imported. The isolated GnuPG home accepts only the
   configured signing-subkey export and sets all Git GPG/global options false.
   Captured `--list-secret-keys` records prove unavailable primary material, one
   usable intended signing subkey and no unrelated usable private material.
   Only retained `SHA256SUMS` is signed with the pinned signing-subkey
   fingerprint and `!`. A new immutable signed artifact records the unsigned
   artifact ID and digest and binds its own signing run and attempt. Native public
   key import, `--check-sigs`, detached `--verify` status and exit-code captures
   feed pinned certificate digest, exact primary/subkey `VALIDSIG` and return-code
   validation. Docker then verifies the six-file signed family from those
   captures.
4. **publish** has `actions: read` and `contents: write`, with no App or signing
   secret. It captures and verifies the signed artifact ID, digest and actual
   producer attempt, downloads it by ID, verifies local identity, then captures
   the retained release state and current main ref. Native GnuPG and Go captures
   feed isolated Docker signed-family verification. `release_lane.py publish
   --phase before` verifies retained bytes, current main equality and the exact
   repository, lightweight tag, commit, release and asset subset. It emits
   scalar missing-asset flags. Release-ID uploads then call
   native `gh api` only for absent files at the fixed
   `uploads.github.com/repos/soulcodex/chameleon/releases/ID/assets` endpoint,
   with binary `--input`, no `--clobber`, no tag-addressed upload and no automatic
   retry. Before-write, attached, pre-publication and published captures are each
   revalidated: existing asset IDs and digests must remain unchanged, all six
   assets must be complete, and pre-publication IDs must match at publication.
   The exact release ID is PATCHed with `{"draft": false}` and read back. A
   verified already-published exact family is a no-op; any drift refuses.
5. **dispatch-homebrew** runs only after publication succeeded and does not wait
   for tap publication. It installs pinned `gh` 2.108.0, mints a
   source-repository-only `actions: write` App token, validates the canonical
   tag, dispatches `dispatch.homebrew-tap.yml` with a native REST POST to
   `actions/workflows/.../dispatches` at API `2026-03-10`, validates the
   positive `workflow_run_id` response and writes the exact Actions run link to
   the step summary.

Producer run admission requires event `push` at the exact root path
`.github/workflows/release.yml`. Retired manual events, wrapper paths, Validate
paths and operator IDs are refused.

## Homebrew update job

`dispatch.homebrew-tap.yml` accepts only the required published `tag` input and
runs one independent `update` job with non-cancelling concurrency. Fixed
context checks precede trusted helper checkout. The job never checks out tag
source as its helper; the trusted helper SHA stays distinct from the published
release source SHA.

1. Native `gh api` captures the fixed repository, lightweight tag ref, commit
   object, release by tag and ID, one-page asset list and bounded release list
   into a before-download directory. `homebrew_release.py snapshot` validates
   immutable published state, exact six canonical uploaded assets, SHA-256
   digests, current stable release currency, canonical tag/source agreement and
   destination absence. Capture reads are bounded to 4 MiB and paginated release
   lists are bounded to 100 pages of 100 entries.
2. `gh release download` fills a fresh bundle directory. A second full capture
   feeds `homebrew_release.py verify`, which rehashes exact retained bytes and
   requires before/after snapshot agreement without rewriting either capture.
3. Native GnuPG import, `--check-sigs` and detached `--verify` captures retain
   pinned public-certificate and signature evidence. The public tap
   `soulcodex/homebrew-tap` main is cloned shallowly without credentials and
   with `core.hooksPath=/dev/null`. `homebrew_tap.py --gpg-captures` verifies the
   signed family, binds the pinned certificate digest and renders against the
   real current `Formula/chameleon.rb`. Its action is `created`, `updated` or
   `unchanged`. Downgrade, mixed or unknown layout, and same-version byte
   conflict refuse without overwrite. `unchanged` skips brew, token mint, commit
   and all tap writes.
4. For a changed formula, preinstalled Homebrew runs native `brew style`,
   `brew trust --formula` and `brew audit --strict --os=all --arch=all --formula`
   with job-owned state before any tap token. The local tap clone then commits
   only `Formula/chameleon.rb` with the canonical release audit message and
   verifies committed bytes. Fresh bounded release captures and pure
   `homebrew_release.py verify` recheck currency and retained bytes before token
   mint.
5. A fixed tap-only App token with contents and pull-request write permission
   captures repository, main ref, deterministic branch ref and pull-request list.
   `homebrew_publish.py --mode preflight` returns create, existing-branch recovery
   or inspect. New commits push the deterministic branch through a step-scoped
   credential helper and create an owned PR with native `gh api`. Existing
   branches capture a fresh main clone plus branch commit summary, formula bytes
   and ancestry comparison; `--mode branch` recovers the original run URL and
   only accepts the candidate commit. Closed merged PRs are verified no-ops.
6. For an existing or created PR, fresh release captures are verified again, then
   native captures record a fresh public main clone and ref, branch refs, PR
   detail and paginated files, head commit summary and formula bytes, ancestry
   comparison, and fresh release state. `homebrew_publish.py --mode admit`
   requires fixed bot id/login/type, fixed tap repository and branch, canonical
   title/body with recovered original run URL, sole-parent commit message,
   Formula-only commit and PR files, matching formula blob and bytes, and an
   accepted current main formula action. A closed merged owned PR with the exact
   admitted head validates supported state, identity, head, retained candidate
   and unchanged current-main formula before a verified no-op. It emits the
   admitted exact head.
7. Native `gh api` squash-merges with `sha=admitted-head`. `--mode
   merge-response` accepts only a positive returned squash SHA. Readback captures
   fresh main clone formula, merged PR detail and formula at the returned commit;
   `--mode readback` requires closed merged owned PR identity, exact admitted
   head, unchanged current main formula and matching candidate bytes at both
   formula locations. Current REST PR detail omits `merge_commit_sha`, so
   verification keeps the captured merge response and commit/formula evidence
   without a separate provider PR-to-commit association lookup. That changes
   audit provenance, not signature admission or final formula integrity.
   Diverged, closed-unmerged, multiple PR, foreign commit, file-list or identity
   drift refuses without writes.

## Installation verification

`dispatch.installation-verification.yml` is the only hosted native
installation exception. It runs after successful `Homebrew tap` completion on
`main` and on manual `workflow_dispatch` on `main`. It requires fixed repository
`soulcodex/chameleon` and dispatch ref `refs/heads/main`. For `workflow_run` it
also requires upstream success, head branch `main`, exact path
`.github/workflows/dispatch.homebrew-tap.yml` and canonical head repository.
No PR, push, schedule or release gate triggers it. It uses `contents: read` only,
with no App token, signing environment or secret, cache or provider write.

The `ubuntu-24.04` resolve job checks out trusted helpers at `github.sha` with
`persist-credentials: false`. Native read-only `gh api` captures resolve the
latest published stable release once. `homebrew_release.py snapshot` admits its
immutable published metadata, lightweight-tag source, currency and six canonical
assets without using `target_commitish`. `gh release download` fetches that tag,
native GnuPG captures retain pinned public-key and detached signature evidence,
and `homebrew_tap.py` verifies the signed family, pinned trust anchor and
archive digests, then renders the expected formula. The job passes validated
tag, version, release ID, source SHA and expected formula SHA-256 to the matrix.
No published stable release produces an explicit unavailable failure, not
success.

The `fail-fast: false` matrix runs on `ubuntu-24.04` and `macos-26-intel` with
separate temporary HOME, XDG and cache roots per route and distinct installed
binary paths. Both routes check the explicit installed binary path, exact
`chameleon VERSION (SOURCE)` output and `--help` only. They run no
installed-product `init`/`check`/`apply`, feature journey, adapter or OpenCode
behavior, MCP, npx or source build, add no shared installed-binary PATH entry,
use no sudo or startup edit and retain no owner state:

1. Download the tag-pinned public `install.sh` with HTTPS-only `curl`, install
   the resolved tag into the isolated binary directory with
   `--strict-signature`, then check that explicit binary.
2. Tap `soulcodex/tap` from the public tap, record the tap commit, check public
   `Formula/chameleon.rb` against the expected formula SHA-256 before
   formula-scoped `brew trust --formula` or execution, install
   `soulcodex/tap/chameleon`, check its exact formula version, resolve the
   installed path with `brew --prefix --installed` and check that binary.

Existing PR tests, local tests, OpenCode and adapter validation, and local
Docker-only execution rules remain unchanged. Each job summary records release
tag, source SHA, release ID, tap commit, runner and architecture, route outcomes
and binary paths. Failure does not change or roll back publication or tap state
and adds no required PR status. Manual retries re-resolve the latest published
stable release without rebuild, resign or republish, and automatic retry does
not exist. A published release and matching tap formula remain required before
live installation evidence exists.

## Local validators and retained layout

Artifact root contains only `bundle/` and `identity.json`. Unsigned bundles hold
four `chameleon_<version>_<os>_<arch>.tar.gz` archives and `SHA256SUMS`; signed
bundles add `SHA256SUMS.sig`. Identity binds format, state, repository ID, source
SHA, tag, release ID, actual producer run and attempt, artifact name, per-file
size and SHA-256, and for signed artifacts the original unsigned artifact ID and
digest. Archive members must be regular, canonical paths with required project
and Go attribution, generated license payload, verified binary bytes and native
Go metadata bound by SHA-256 capture.

`verify.py` is pure and requires explicit captured native evidence:

- `snapshot --bundle DIR --version V --sha SHA --goroot DIR` or
  `unsigned|bundle --bundle DIR --tag TAG --sha SHA --goroot DIR` accepts
  `--build-info-dir DIR` for `<os>_<arch>.buildinfo.txt` and `.sha256.txt`
  captures, or `--extract-binaries DIR` to emit binaries for visible
  `go version -m` and `sha256sum` capture.
- `bundle` also requires `--gpg-captures DIR` containing
  `public-key-check-sigs.txt`, `SHA256SUMS.status.txt`, `SHA256SUMS.stderr.txt`
  and `SHA256SUMS.returncode.txt`.
- `release_lane.py publish --phase before|attached|pre|published` validates
  retained signed identity and release/assets captures; later phases require
  `--previous-captures` and enforce ID preservation and completeness.
- `homebrew_release.py snapshot|verify` validates bounded published-source
  captures and exact retained bundle bytes.
- `release_gpg.py` and `release_buildinfo.py` read pinned trust-anchor bytes and
  captured evidence only. They never spawn `gpg` or `go`. `release_signing.py`
  validates captured public fingerprints and secret-key rows.

`smoke.py` runs only inside the pinned isolated Linux Docker environment and
checks real binary `version`, generic `init`/`check` and release-tag schema
header. All helper, verifier and installer tests run only in pinned disposable
Docker with read-only source and no host or network fallback.

## Recovery and conflict handling

Off-flag, wrong repository/main/event or failed admission stops before release
credentials or provider effects. Metadata-only pushes stop after
release-please. Failed build or sign prevents publish and dispatch. Before
publication, any source, tag, release, retained-byte or state conflict stops
without force, clobber, deletion or retagging.

Partial release upload failure retains the exact draft and signed artifact.
Diagnostics identify release, signed artifact, producer run/attempt and failing
asset. Re-running publish captures existing assets, skips them, uploads only
missing files and preserves prior IDs, sizes and digests. Published state is
immutable; fix forward rather than deleting assets.

Release success means verified publication and accepted tap dispatch, not a
completed tap PR. Tap failure leaves the release green and unchanged. Retry the
same published tag; it verifies immutable published bytes, preserves owned PR
recovery and exact-head outcome readback, and never rebuilds or re-signs.
Already-merged recovery validates supported PR state, identity, head, candidate
and current-main formula without inventing a historical squash SHA. Failed tap
state is not rolled back.

## Evidence limits

Source tests, captured-fixture tests and isolated Docker checks prove pure
predicates, capture refusals, byte preservation and local tool integration. They
do not prove hosted Actions execution, App installation or permissions,
environment protection, live signing credential behavior, preinstalled Homebrew
style, trust or audit results, tap rulesets, native Darwin or other-architecture
runtime, or a published release. Hosted Homebrew source checks are not native
install, test or runtime proof. Linux Docker smoke covers only its matching
architecture. Stock go-licenses assembly-inspection warnings for
`golang.org/x/sys/unix` remain non-fatal limits, not legal completeness.
