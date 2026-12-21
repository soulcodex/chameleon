# Manual Release Lane

Chameleon's release lane is manual and default-off. It prepares one exact
same-main release draft and retained signed bundle, or attaches and optionally
publishes a previously retained signed bundle to its exact draft. Normal pull
request and main pushes keep their existing validation and never run this lane.

## Activation gates

The lane is inert unless all of these are true on a manual dispatch from
`refs/heads/main` in `soulcodex/chameleon`:

- full `validate` succeeds for the exact current main SHA;
- repository variable `CHAMELEON_RELEASE_AUTOMATION_ENABLED` is exactly `true`;
- the `release` environment and external protections are enabled for the
  selected operation.

Source files assume these owner-managed external inputs but do not provision or
prove them: App client-ID variable `CHAMELEON_AUTOMATION_APP_CLIENT_ID`, App
private-key secret `CHAMELEON_AUTOMATION_APP_PRIVATE_KEY`, environment `release`
with `deployment: false`, environment variables
`CHAMELEON_GPG_PRIMARY_FINGERPRINT` and `CHAMELEON_GPG_SIGNING_FINGERPRINT`,
and environment secrets `CHAMELEON_GPG_SIGNING_KEY` and
`CHAMELEON_GPG_PASSPHRASE`. The signing key secret must contain only the
configured signing-subkey export. Environment ref policies, App installation,
required workflow protection, hosted runner behavior and signing availability
remain external activation gates.

## Dispatch

Run `Validate & Index` manually on `main`. Dispatch always selects full
validation. After `validate` succeeds, the release job runs serially without
cancelling normal CI.

| Input | Meaning |
| --- | --- |
| `operation` | `prepare` by default, or explicit `promote`. |
| `source_run_id` | Required canonical positive run ID for `promote`. |
| `signed_artifact_id` | Required canonical positive signed artifact ID for `promote`. |

`prepare` rejects nonempty promote IDs. `promote` rejects malformed or missing
IDs and never runs App, build or sign jobs. Both operations recheck dispatch
event, repository identity, `refs/heads/main`, opt-in and exact current main SHA.

## Prepare

1. The metadata job mints a short-lived repository-scoped App token with
   contents, pull-request and issue write permissions only. It runs pinned
   release-please 17.13.1 through release-please-action 5.0.4 against `main`.
   The App token is not a job output and no other job references it.
2. Action outputs are candidates only. A root release must be the only output,
   use a canonical stable `vX.Y.Z` tag, exact validated source SHA and positive
   ID. REST readback must confirm that ID, tag, `draft: true`, `prerelease:
   false`, null `published_at`, zero assets, and a lightweight commit tag at the
   validated SHA. Annotated tags are rejected. PR-only or no-op runs exit
   without building. Missing or mixed outputs stop.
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
   only `contents: read` plus `actions: read`. It fetches the exact unsigned
   artifact ID, run and repository, checks producer metadata, run attempt,
   identity and digest, and verifies the unsigned bundle before import. It
   requires the exact pinned primary and signing fingerprints from public
   environment variables. The isolated `GNUPGHOME` import accepts only the
   configured signing subkey export, sets all Git configuration inputs false,
   and checks GnuPG colon records for unavailable primary private material, one
   usable intended signing subkey and no unrelated usable private material.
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
from a retained signed artifact. The promotion context rechecks the dispatch
and current main SHA. The promote job then:

1. Reads the signed artifact by ID and its original attempt-specific run. It
   requires an unexpired artifact with non-null digest, exact artifact name
   binding, source, repository IDs, `main` branch, trusted
   `.github/workflows/validate.yml` path and `workflow_dispatch` event. Producer
   run success is not required so recovery works after a partial attachment.
2. Downloads exactly that artifact ID from that run and repository with digest
   mismatch set to error. It verifies local identity, exact bundle layout,
   current source agreement, lightweight tag and release ID. The signed-bundle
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

## Evidence limits

Source and fixture tests prove predicates, state transitions, synthetic signing
byte preservation and isolated Docker checks. They do not prove hosted Actions
execution, App installation, environment protection, real signing credential
behavior, a published release or native Darwin/other-architecture runtime.
Linux Docker smoke covers only the container's matching architecture. Stock
`go-licenses/v2` assembly-inspection warnings for `golang.org/x/sys/unix` are
recorded non-fatal limits, not a warning-free or legal-completeness claim. See
[quality gates](QUALITY.md) for the owning verifier and CI checks.
