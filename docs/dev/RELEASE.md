# Manual Release Lane

Chameleon's release lane is manual and default-off. It prepares one exact
same-main release draft and retained signed bundle, or attaches and optionally
publishes a previously retained signed bundle to its exact draft. A successful
published promotion also dispatches mandatory Homebrew formula publication.
Normal pull request and main pushes keep their existing validation and never
run this lane.

## Activation gates

The lane is inert unless all of these are true on a manual dispatch from
`refs/heads/main` in `soulcodex/chameleon`:

- full `validate` succeeds for the exact current main SHA;
- repository variable `CHAMELEON_RELEASE_AUTOMATION_ENABLED` is exactly `true`;
- the `release` environment and external protections are enabled for the
  selected operation.

The standalone `dispatch.homebrew-tap.yml` (`Homebrew tap`) workflow uses the
same opt-in variable and fixed main/repository context.

Source files assume these owner-managed external inputs but do not provision or
prove them: App client-ID variable `CHAMELEON_AUTOMATION_APP_CLIENT_ID`, App
private-key secret `CHAMELEON_AUTOMATION_APP_PRIVATE_KEY`, environment `release`
with `deployment: false`, environment variables
`CHAMELEON_GPG_PRIMARY_FINGERPRINT` and `CHAMELEON_GPG_SIGNING_FINGERPRINT`,
and environment secrets `CHAMELEON_GPG_SIGNING_KEY` and
`CHAMELEON_GPG_PASSPHRASE`. The signing key secret must contain only the
configured signing-subkey export. The separate Homebrew workflow reads the App
credentials directly and scopes its tap token to `soulcodex/homebrew-tap` only.
Environment ref policies, App installation and permissions, required workflow
protection, hosted `ubuntu-26.04` runner and preinstalled Homebrew behavior, tap
rulesets and signing availability remain external activation gates.

## Dispatch

Run `Release` manually on `main`. Dispatch selects full validation through
reusable `Validate`; after it succeeds, the guarded release lane runs serially
without cancelling normal CI. A push to `main` runs only validation and never enters the lane.

| Input | Meaning |
| --- | --- |
| `operation` | `prepare` by default, or explicit `promote`. |
| `source_run_id` | Required canonical positive run ID for `promote`. |
| `signed_artifact_id` | Required canonical positive signed artifact ID for `promote`. |

`prepare` rejects nonempty promote IDs. `promote` rejects malformed or missing
IDs and never runs App, build or sign jobs during promotion. Both operations
first capture the fixed repository and current main ref with explicit native
`gh api` GETs into job-local `RUNNER_TEMP` files, then validate the dispatch
event, repository identity, `refs/heads/main`, opt-in and exact current main SHA
from those captures. The Python context validator reads only local captures and
needs no provider credentials. The reusable promotion workflow exports validated
`published`, `noop`, `release_id`, `tag` and `source_sha` outputs.

## Prepare

1. The metadata job mints a short-lived repository-scoped App token with
   contents, pull-request and issue write permissions only. It runs pinned
   release-please 17.13.1 through release-please-action 5.0.4 against `main`.
   The App token is not a job output and no other job references it.
2. Action outputs are candidates only. An explicit candidate-only
   `select-release` phase validates the fixed App slug, sole root output,
   canonical stable `vX.Y.Z` tag, exact validated source SHA and positive ID
   before any response-derived endpoint. Only when it emits a selected candidate
   does the metadata job capture the fixed repository, current main ref, that
   release ID, its single-page asset list and tag ref with explicit native
   `gh api` GETs into private job-local `RUNNER_TEMP` files. The final
   `select-release` phase consumes the original action outputs and those
   captures without provider credentials. It requires `draft: true`,
   `prerelease: false`, null `published_at`, zero assets, and a lightweight
   commit tag at the validated SHA. Annotated tags are rejected. PR-only or
   no-op runs emit `release_created=false` without captures or building.
   Missing or mixed outputs stop before captures.
3. The build job checks out the exact source SHA with complete tags and
   `persist-credentials: false`, verifies local HEAD, lightweight tag, source and
   clean status, then runs `goreleaser release --skip=sign,publish`. GoReleaser
   2.20.6 and stock go-licenses/v2 v2.0.1 are installed job-locally. Product
   modules are prepared by an explicit `go mod download` stage. The build job
   has only `contents: read` and no App or signing credential.
4. Exactly four archives and `SHA256SUMS` are selected into `bundle/` with
   `identity.json`. Dist metadata, executables and incidental files are not
   retained. The unsigned verifier and matching Linux architecture smoke run in
   isolated Docker before upload. The artifact name binds stage, source,
   producer run and attempt. Upload uses `overwrite: false` and records the
   returned artifact ID and SHA-256 digest.
5. The signing job runs in environment `release` with `deployment: false` and
   only `contents: read` plus `actions: read`. It captures the exact unsigned
   artifact metadata by recorded artifact ID with a pinned native `gh api` GET
   into private job-local `RUNNER_TEMP` captures using the source read-only
   `GITHUB_TOKEN`. Metadata-only `select-artifact` validates stage, canonical
   name, source, run, repository, branch, expiry and digest without provider
   credentials, then emits only the positive producer attempt and source run
   ID. A second native GET captures that exact producer attempt. Final
   `select-artifact` consumes both captures and repeats artifact admission plus
   trusted release `workflow_dispatch` event, path, source, repository and
   attempt predicates without requiring producer success. It fetches the exact
   unsigned artifact ID, run and repository, checks identity and digest, and
   verifies the unsigned bundle before import. It requires the exact pinned
   primary and signing fingerprints from public environment variables. The
   isolated `GNUPGHOME` import accepts only the configured signing subkey export
   and sets all Git configuration inputs false. Hardened native GnuPG captures
   the isolated secret-key colon listing into `RUNNER_TEMP` without logging it,
   and a separate Python step validates that capture for unavailable primary
   private material, one usable intended signing subkey and no unrelated usable
   private material.
6. Only retained `SHA256SUMS` is signed with the pinned signing subkey
   fingerprint plus `!`. All five unsigned file bytes must remain unchanged.
   The pinned signed-bundle verifier runs in Docker without the signing home or
   secrets on a mount. A new immutable signed artifact retains the six-file
   bundle plus identity recording the unsigned artifact ID and digest. Its own
   name and producer bind the actual signing job run ID and attempt, so a
   failed signing job rerun uses its new attempt without changing the original
   unsigned identity or five file bytes.
7. Transfer calls the promotion owner with `publish: false`. It attaches only
   absent verified assets to the same draft, verifies the exact six assets and
   stops while the release is still a draft.

## Promote

Explicit `promote` requires original `source_run_id` and `signed_artifact_id`
from a retained signed artifact. The promotion context captures the fixed
repository and current main ref, then validates the dispatch and compares
current main SHA with the retained source. The promote job then:

1. Captures the signed artifact metadata by validated artifact ID and a second
   exact producer run-attempt read with pinned native `gh api` GETs into private
   job-local `RUNNER_TEMP` captures using the source read-only `GITHUB_TOKEN`.
   Metadata-only `select-artifact` validates stage, name, source, run,
   repository, branch, expiry and digest without provider credentials, then
   emits only positive attempt selectors. Final `select-artifact` consumes both
   captures, repeats artifact admission and requires the trusted
   `.github/workflows/release.yml` path, `workflow_dispatch` event, source,
   repository IDs and exact producer attempt. Producer run success is not
   required so recovery works after a partial attachment.
2. Downloads exactly that artifact ID from that run and repository with digest
   mismatch set to error. Local validation first verifies retained signed
   identity, exact bundle layout, file digests, source agreement, artifact name
   and producer run and attempt without release captures, emitting the
   validated positive release ID, canonical tag, version and source; those
   values may select native endpoints but do not authorize publication. A fresh
   private native capture step then reads the fixed
   repository, current main ref, that tag ref and that release ID from
   `github.com` with API `2026-03-10` and the source read token. The final
   `verify-artifact` step revalidates local retained identity and consumes those
   captures, requiring exact repository, current-main, lightweight tag at
   source, release tag and ID, non-prerelease state and either a stable draft
   with null publication time or a published release with non-null publication
   time. Python validation needs no provider credentials or process and emits
   the original release ID, tag, version and source outputs. The signed-bundle
   verifier runs in isolated Docker. No rebuild, re-sign, App token, private key
   or alternate bundle is available in this job.
3. Reads the same release ID and explicit asset list. Existing assets must be a
   subset of the six exact signed names, each with uploaded state, positive ID,
   matching size and matching server SHA-256. Extra, duplicate, starter,
   missing-digest or different-byte assets stop without writes.
4. Uploads only absent files with native `gh api` raw binary input to the fixed
   `https://uploads.github.com/repos/soulcodex/chameleon/releases/RELEASE_ID/assets`
   endpoint. It does not use tag-addressed upload, returned arbitrary URLs,
   `--clobber`, `DELETE`, automatic retry or rollback. Draft, tag and source are
   refreshed before side effects and after attachment.
5. Requires the exact six assets while preserving existing IDs, sizes, digests
   and uploaded state. It then optionally PATCHes the same release ID with
   `draft: false`. Successful publish readback requires non-null `published_at`,
   non-draft state, matching tag and source, and the same asset IDs. An already
   published exact same identity is a verified no-op on retry. Any drift stops.

In both transfer and promote, `release_lane.py publish` delegates to
`release_lane_transitions.py`. It owns ID-bound missing-only uploads, immediate
source/tag/draft refresh, existing-asset preservation, readback and the
retained-byte no-op plus public partial failure identifiers. A fixed independent
upload or `PATCH` call cannot select the missing set or enforce retained-byte,
refresh and readback agreement. The native `gh` transport can still preserve
existing assets and avoid tag-addressed or clobbered uploads. The surviving
release and Homebrew adapters use `github_cli.py` as their shared transport for
scrubbed tokens, fixed host/API, bounded JSON or binary streaming and
incomplete-file cleanup. It is not a separate workflow entrypoint.

## Homebrew completion

The promotion job remains App-free and signing-free. After a successful
`promote` with `published=true`, including a verified `noop=true` retry, a
separate source-App job captures and rechecks the trusted current dispatch
context before minting a source-repository-only `actions:write` token. It
dispatches `dispatch.homebrew-tap.yml` at `main` with the validated tag through API
`2026-03-10` and consumes the returned positive `workflow_run_id`. It never
searches for a run. A separate `GITHUB_TOKEN` step with `actions:read` and
`checks:read` runs pinned `gh 2.108.0` `run watch --exit-status` on that exact
ID. The waiting job has a bounded timeout and fails on a failed, cancelled,
skipped or timed-out update.

`Homebrew tap` is `workflow_dispatch` with only required `tag`. It reuses the
default-off variable and fixed repository, `refs/heads/main` and trusted helper
context. After its fixed-context guard it captures the repository and current
main ref. It then validates dispatch context with
`release_lane.py context --operation prepare`. A non-cancelling Chameleon-only
concurrency group serializes formula work across tags without blocking other
repositories or shared tap formulas. The no-App context job validates the
current main SHA. The update job checks out that exact trusted helper commit
with `persist-credentials: false` and never checks out tag code. It keeps the
trusted helper commit distinct from the fetched release source SHA.

The update job fetches the retained published release family with source
`GITHUB_TOKEN`, renders one formula from the verified signed family, then runs
preinstalled `/home/linuxbrew/.linuxbrew/bin/brew` on `ubuntu-26.04` for
`brew style`, `brew trust --formula` and `brew audit --strict --os=all
--arch=all`. It sets `HOMEBREW_DEVELOPER=1`, `HOMEBREW_NO_AUTO_UPDATE=1` and
job-owned HOME, XDG, cache, log, trust and temporary state. Only after these
checks pass does a step mint the fixed tap-only App token with contents and
pull-request write permission. One publisher call then verifies, creates or
reuses the owned formula PR, and performs the exact-head squash and readback.
Source and tap tokens remain separate step-scoped variables, and the tap token
is not an output. This lane runs no signing, build, release write, Homebrew
installation, update, native install/test proof or current-main attribution
comparison.

The publisher emits public progress and failure identifiers `tag`, `version`,
`release_id`, `source_sha`, `branch`, `pr_number`, `head_sha`, `merge_sha` and
`run_url` where available. It does not roll back partial tap state. Retry the
standalone workflow with the retained tag or repeat explicit `promote` with the
same release IDs. A verified same-version merged or already published result is
a no-op success. A skipped mandatory update cannot show green, so a disabled,
invalid or failed Homebrew path remains visibly incomplete and fails the
release workflow.

`homebrew_release.py` with `homebrew_github.py` owns that bounded published
snapshot and exact asset-ID acquisition, including before/after identity
agreement, retained-byte receipt, incomplete-download cleanup, private staging
and one rename. Fixed download steps cannot enforce that acquisition contract.
`homebrew_publish.py` with `homebrew_tap_github.py` owns branch/PR recovery,
original-run identity, unrelated-main preservation, exact-head squash and
readback, and public partial IDs. A fixed independent Git, PR or merge call
lacks original-run/branch recovery and unrelated-main reconciliation.

## Retained layout and verification

Artifact root contains only `bundle/` and `identity.json`. Unsigned `bundle/`
contains four `chameleon_<version>_<os>_<arch>.tar.gz` archives and
`SHA256SUMS`. Signed `bundle/` adds `SHA256SUMS.sig`. Identity JSON binds format,
state, repository ID, source SHA, tag, release ID, producer run and attempt,
artifact name, per-file size and SHA-256, and for signed artifacts the original
unsigned artifact ID and digest.

The hosted-state CLI reports validated scalar GitHub outputs on success and
usable public IDs on failure. Local commands are:

```bash
python3 ci/release/verify.py unsigned --bundle DIR --tag vX.Y.Z --sha SHA
python3 ci/release/verify.py bundle --bundle DIR --tag vX.Y.Z --sha SHA
```

`smoke.py` runs only inside the pinned isolated Linux Docker environment and
verifies the real matching-architecture release binary's version output, generic
`init`/`check`, and generated manifest release-tag schema header.

The shared verifier helpers own local contracts that fixed commands cannot.
`release_gpg.py` serves bundle and Homebrew verifiers with pinned
public-certificate validation, temporary public-keyring check and signature
verification, unconditional cleanup and no private key or network.
`release_buildinfo.py` with `release_archive.py` owns safe per-target archive
extraction and cleanup plus offline non-executing `go version -m` source,
target and module predicates, so producer verification does not grow a
workflow-owned extraction loop. `smoke.py` owns its matching-architecture
`version`/`init`/`check`/release-schema CLI journey and temporary harness
cleanup. Docker isolation and network or root restrictions come from workflow
caller flags, not its UID and socket checks alone.

## Recovery and conflict handling

Partial upload failure retains the exact signed artifact and draft. Diagnostics
report the release, source run, signed artifact and failing asset. Retry the
same explicit promote with the same IDs. Exact assets are skipped and only
missing assets upload. Existing asset IDs, sizes and digests stay unchanged.

Conflicting assets, extra or starter assets, expired artifacts, missing digests,
changed bytes, source/tag/release drift or a missing retained bundle stop
without deletion, byte replacement, automatic rebuild or publication. Resolve
ownership explicitly with new authorized authority. Published state is
irreversible. Do not claim immutable release behavior unless it is separately
enabled and read back.

Failed Homebrew publication retains public publisher IDs and partial tap state.
Retry from the retained published release. Do not rebuild, re-sign, republish
the CLI or alter tags and assets. Existing merged or already published exact
identity is a no-op. There is no automatic rollback or forced branch update.

## Evidence limits

Source and fixture tests prove predicates, state transitions, synthetic signing
byte preservation and isolated Docker checks. They do not prove hosted Actions
execution, App installation or permissions, environment protection, real
signing credential behavior, preinstalled Homebrew style, trust or audit
results, tap rulesets, a published release or native Darwin/other-architecture
runtime. Hosted Homebrew source checks are not native install, test or runtime
proof. Linux Docker smoke covers only the container's matching architecture.
Stock `go-licenses/v2` assembly-inspection warnings for `golang.org/x/sys/unix`
are recorded non-fatal limits, not a warning-free or legal-completeness claim.
See [quality gates](QUALITY.md) for the owning verifier and CI checks.
