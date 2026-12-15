# Slice 16: Build verifiable archives and an ownership-aware installer

- Status: Queued under owner continuation. Start only after prior slice gates.
- Depends on: Slice 15, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Locally rehearsed Darwin/Linux amd64/arm64 binary distribution with integrity,
version/source identity and non-destructive installation. No public release yet.

## Affected surfaces and ordered work

1. Use GoReleaser for binary/archive/checksum/signing-artifact packaging. Add
   .goreleaser.yaml, VERSION/bootstrap metadata, release public identity and
   the bounded archive verifier under .github/release/. Pin supported tools.
   Build CGO-free archives with LICENSE/NOTICE/THIRD_PARTY_NOTICES, per-target
   go-licenses output and staged digest-verified Go LICENSE/PATENTS. Include
   source/version identity, SHA256SUMS
   and signed checksum metadata. Reuse maintained verification tools first.
2. Add verifier checks for missing/tampered project and generated license/Go
   texts in every target archive, using actual source closure/digests from Slice
   15. Snapshot-build once from the recorded source and inspect exact archive
   layout. Smoke native binary variants where runners exist. Cross-compilation
   alone is not native execution evidence. Record missing native runner evidence
   as a release blocker, not inferred compatibility.
3. Replace the retired source-clone install.sh with a documented
   version-selectable user-local binary installer. Verify checksums before
   replacement and expose explicit strict verification against an owner-pinned
   signing identity. Same server checksums prove integrity, not independent
   authenticity. No silent sudo.
4. Define minimal owned install/upgrade/uninstall behavior. Refuse unmanaged or
   package-manager-owned destinations, leave personal harness/config untouched
   and retain prior binary for failed replacement. No Agentic invocation
   aliases.
5. Rehearse release verification and installer paths against local synthetic
   bundles/fixtures. First-version recovery uses retained known-good binary or
   an explicitly built prior candidate, not an invented published Agentic tag.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Real binary/archive | Native supported artifacts report intended version/SHA and run a minimal harness check outside the repo |
| License bundle | Snapshot archive inspection verifies every required project/dependency/Go text per target, and missing/tampered files fail promotion |
| Corrupt/wrong identity | Wrong archive/checksum/signature/source/version is rejected before install or publish promotion |
| Install ownership | Selected user-local install/upgrade/uninstall preserves unmanaged destinations, package-manager installs and harness data |
| Interrupted replacement | Prior usable binary remains or explicit recovery evidence shows its retained location, no partial success claim |

## Checks, risks and recovery

goreleaser check/snapshot, native artifact smoke, signature/integrity and
focused installer integration, Go quality where touched, shellcheck for
maintained shell and direct docs references. Only the installer requires a
shell, not Chameleon's runtime. No new wrapper without a concrete
release-verification owner. Actual signing keys/identities/credentials and
network publication need separate authority.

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
