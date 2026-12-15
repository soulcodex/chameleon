# Slice 01: Rename the existing repository and establish the Chameleon baseline

- Status: Integrated locally at1949cff77fb4fa89fdf532a4a89c741937e7bf56 after
  exact-head design/security approval and cumulative static validation.
- Depends on: Slice 00, plus the owner-approved RFC recorded on the local rollup
  (Slice 00).
- Design: [RFC 0001](../0001-chameleon-portable-harness.md).
- Authority/progress: [scratchpad](scratchpad.md).

## Outcome

Retain the same repository identity/history/stargazers while adopting Chameleon
URLs. Establish a fresh, reproducible implementation baseline without touching
unrelated work or claiming Agentic compatibility.

## Affected surfaces and ordered work

1. Refresh the actual default branch and applicable instructions read-only.
   Inspect current tags/releases and selected-name availability with owner
   authority. Historical repo ID is 1169489663 and node R_kgDORbT-_w. A public
   target 404 is not proof of private/reserved-name availability.
2. With separately recorded external-write authority, rename that repository to
   soulcodex/chameleon. Read back identical IDs/history and expected new slug.
   Verify old web/Git redirects. Do not create a replacement/fork or reuse the
   old slug. Update only authorized local remote metadata after verification.
3. Record fresh main SHA, GitHub workflow/action references, release/App
   installations and documentation integration implications. Do not rename Apps,
   move domains, create credentials or connect Builds in this slice.
4. Prepare this slice from the verified rollup base defined by the local
   workflow, not the dirty coordination HEAD or stale main. Repository rename
   is separately authorized provider state, never implied by integrating source
   or assumed to be reversible through Git. Establish the tracked retirement
   inventory: old bin/agentic,
   library/catalog/profile/vendor/tooling/index/install surfaces, old product
   docs, CI jobs and schema URLs. Inventory only direct consumers. Removing
   their implementation belongs to Slice 13, public-site retirement to the
   separate docs stream.

## Acceptance and evidence

| Scenario | Evidence |
| --- | --- |
| Correct identity | Authenticated before/after repo ID/node/slug and source SHA readback, not a star-count threshold |
| Collision or insufficient authority | Stop before mutation, keep current repository intact and record the precise gate |
| Redirect and integrations | Read-only old/new URL checks and a bounded action/workflow/hosting reference inventory |
| Preserve local work | Verified dedicated slice worktree at the recorded base. The dirty coordination checkout remains unchanged |

## Checks, risks and recovery

Use read-only repository metadata/refs and static reference checks. No Go build
or behavioral suite is applicable. A rename can break action references and
Pages project URLs even when ordinary Git/web redirects work. Any rename-back
is another separately authorized operation, not an automatic recovery write.
If the target cannot be obtained, return to the owner rather than invent a new
module/repository name.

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
