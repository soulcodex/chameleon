# Slice 17: Prepare exact-source release automation and lightweight release PR checks

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 16, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

One safe release lane and a required current-head policy gate, ready for an
authorized canary. No release or credential/protection change during coding.

## Affected surfaces and ordered work

1. Use release-please for version/changelog/release-PR/tag/draft metadata,
   leaving binary packaging to GoReleaser in the same verified release lane.
   Add release-please-config.json/.release-please-manifest.json, VERSION and
   CHANGELOG ownership plus .github/workflows/{validate,release-please}.yml
   and a bounded .github/release policy implementation. Prefer an existing
   maintained owning tool, not substantial inline workflow code or a new
   exported CLI command just for CI. VERSION is the editable product source.
2. Rehearse release-please's supported bootstrap in an isolated fixture so the
   first metadata PR is exactly 0.1.0 and tag v0.1.0. Use a committed empty
   manifest, root package, release-as 0.1.0 and no component in tag. Do not seed
   an already-released 0.1.0. Remove/update release-as after its first merge.
   Product version, manifest API and OKF version remain separate.
3. Execute classification from immutable trusted base policy, not PR-modified
   code with privileged credentials. Bind classification to trusted bot
   identity, same-repo PR/head SHA, intended branch and complete paginated
   changed-file records. Only regular VERSION/CHANGELOG/release manifest
   metadata may pass. Generated CHANGELOG.md stays owned by release-please,
   excluded from the authored Markdown cap and rumdl rewrite. README, setup and
   authored docs/skills never become metadata-only exceptions. Labels/branch
   names/actor strings alone cannot bypass normal checks. Mixed code/bot PRs run
   full checks or fail policy, never get a lightweight pass.
4. Keep PR triggers unfiltered and retain a genuine required GitHub Actions
   validate result. Approved metadata PRs run policy only, with no lint/build/
   tests/docs/security/coverage. Normal/main validation requires relevant lint,
   build/tests/scans and fails on failed/cancelled/missing required
   dependencies, including the applicable pinned rumdl/Markdown size and
   setup-script shell gates. Local bootstrap stays separate from CI setup. No
   skip-ci, paths-ignore, forged check or branch-protection bypass for code.
5. After full validation of exact main SHA, call one same-workflow release lane:
   release-please metadata PR, or retain draft/tag for the merged release PR,
   verify tag/source, build once, native smoke/sign/verify retained bundle,
   upload to that draft, reverify and publish only on activation authority. Do
   not rely on GITHUB_TOKEN-generated events triggering another publisher.
6. Keep release-please creation/tag/draft and release/tap jobs explicitly
   inactive during local slice/rollup work, the final migration PR and its first
   main merge. Use an inactive-by-default dispatch/environment activation
   boundary, not missing secrets or privileged source execution as the safety
   mechanism. Verify normal validation still runs and only authorized post-main
   Slice18 can activate publisher events. Local fixtures/native lint prove
   preparation, live current-main canary belongs after the migration merge.
7. Separate App PR-event credentials from build/sign/publish jobs. Do not run
   downloaded PR code with release secrets. Define source/draft/bundle IDs and
   retry rules, no rebuild into an already verified publication identity.

Adopt Valado's release-tagged schema headers and independent API identifier, not
its source-rewriting extra-files scope. VERSION remains the sole product version
source, build/scaffold metadata derives schema refs. The lightweight
metadata-only allowlist does not gain arbitrary Go/examples/docs paths. Verify
this in first-version rehearsal and source build/scaffold evidence, while
keeping publisher activation after the migration main merge.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| First version | Supported isolated release-please rehearsal produces exactly the selected 0.1.0 proposal |
| Policy identity/head | Public classifier behavior rejects fork/spoof/mixed/renamed/symlink/incomplete-pagination/stale-head inputs |
| Required check | Failure/cancellation/missing normal dependency cannot turn validate green, with native workflow lint and later authorized canary |
| Single publication | Verifier rejects source/tag/draft/bundle disagreement and recovery retains exact immutable bundle, no parallel publisher |
| Credential separation | Scoped workflow/security review and actionlint. No unit tests inspect YAML source fields |

## Checks, risks and recovery

Native JSON/config schema checks, actionlint, security tooling and focused
classifier/verifier behavior. Authenticated App/ruleset/environment/signing
readback and real current-head PR/check canary belong to Slice 18. Keep external
publishing unavailable until those gates pass. No secrets/protection bypass
provisioning or fake successful run claim.

## Required quality, authority and handoff

Delivery follows the [local rollup workflow](MIGRATION_WORKFLOW.md): this
slice's source uses its own branch/worktree from the current validated rollup
tip, then integrates only the exact checked/reviewed commit with ff-only. No
per-slice main PR/merge. Live external effects remain separately authorized.

Apply
[the RFC quality gate](references/engineering.md#mandatory-engineering-quality-and-rollout-gates)
for touched code/tests: pinned native lint, Go target 300/hard cap 330, inward
imports, SRP/SoC and named meaningful values. Admit only distinct valuable tests
at the smallest proving layer. Record the bounded refactor decision and
preservation evidence, or no-change/defer. Do not defer these gates to final
acceptance. Static-only slices mark irrelevant code/tests/refactors not
applicable.

Only the current eligible slice under recorded owner continuation may run after
the Accepted RFC is integrated into the local rollup. Delegate production work
to worker in its own verified worktree, keep coordination checkout untouched and
preserve user work. Architect owns plans/reviews. Use neutral concurrent
design/security review of the exact diff. Supply verified contract deltas to the
[docs owner](DOCS_WEBSITE_HANDOFF.md), including required same-change reference
edits, without taking website scope. Record exact head, scenario/lint/refactor
evidence, verdict and remaining gates in the scratchpad. Stop on unknown
ownership, leaked values, unsupported format, changed base or wider
contracts/authority. Continuation permits only the next eligible local slice
after all gates pass. External-write, history-rewrite, install, release and
account gates remain.
