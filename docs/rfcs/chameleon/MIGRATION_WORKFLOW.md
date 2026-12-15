# Local integration workflow for the Chameleon migration

## Goal and authority

Deliver one complete migration implementation PR against main, while building
and validating locally in small ordered slices. Use a dedicated integration
branch/worktree and isolated sibling slice branches/worktrees. No GitHub Stack,
per-slice implementation PRs or partial feature merges into main are required.

The owner approved the RFC and selected local Slice 00 integration into the
migration/chameleon feature branch. This supersedes the earlier RFC-only PR and
Accepted-main prerequisite. Record the Accepted RFC on the rollup before any
specifically authorized implementation slice. There is one final migration PR,
not an earlier governance PR. The primary checkout remains coordination-only.

Owner continuation on 2026-12-15 authorizes ordered in-scope local source work
through the plan without routine per-slice approval pauses. Only one eligible
slice runs at a time, retaining all checks/reviews/integration gates. This
supersedes the former local-Slice-00-only authority and per-slice approval
waits. Separate external mutation/publication/activation permissions remain
required.

If the owner says stop or a concrete risk/blocked safety gate is found, stop the
affected execution and explain the verified cause, consequence and bounded
options. Write a checkpoint document recording goal/authority, repository and
worktree identity, exact base/head/dirty state, completed/pending evidence,
active workers, external effects and the next safe action. Never claim an
unperformed action or turn a failed check into a skip. Do not pause merely
because a slice completed when the next authorized slice is eligible.

## Initial integration base

Fresh origin/main and authenticated remote main both resolved to
92bc9e49ec420cf0b7887f3bf35be730d8ee093e when preparing local Slice 00. The
RFC worktree uses docs/chameleon-rfc, the collection worktree uses
migration/chameleon. Both start from that exact main commit. The dirty primary
checkout at fix/symlink-contract-tests is preserved, not used as source.

This is a recorded baseline, not a permanent freshness claim. Before creating a
later slice, verify the current clean, validated rollup tip. Before the final
PR, fetch/rebase onto fresh main and refresh affected evidence. Repository
rename preserves identity/history but requires separately authorized Slice 01
readbacks, not an implicit side effect of local integration.

## Worktree and branch topology

| Role | Branch | Dedicated worktree |
| --- | --- | --- |
| Integration and final PR head | migration/chameleon | `<repo-parent>/.worktrees/<repo>/chameleon-rollup` |
| Current approved Slice NN | migration/chameleon-slice-NN | `<repo-parent>/.worktrees/<repo>/chameleon-slice-NN` |

Create migration/chameleon from freshly verified origin/main for local
Slice 00, then integrate the accepted RFC. Verify branch/base/worktree identity
before use. If a
name/path exists, inspect its owner and contents, do not reset or reuse it
blindly. The rollup worktree owns only integration and cumulative validation,
not parallel feature edits. Worker implements only the approved current slice
in its own worktree. Architect owns plans, acceptance and integration decisions.

Every next slice branches from the current validated rollup tip, not the initial
migration base or another slice branch. Keep sibling branches local by default.
Create only the current authorized slice, not all 18 branches up front. Shared
Git refs do not make separate filesystem checkouts interchangeable. No branch
switching through one worktree, automatic branch deletion or forced cleanup.

## Per-slice integration loop

1. Record the rollup base SHA and clean status, then create the current slice
   branch/worktree from it. Supply the exact plan, affected contracts, selected
   scenarios, authority and stop conditions in the worker packet.
2. Implement the smallest complete slice, preserve unrelated source/user state
   and commit only owned files. Use the same pinned Go/Markdown/shell tools as
   CI, meaningful deterministic tests and selected native diagnostic probes.
   Controlled fixtures/temporary roots/test transports replace public services,
   personal config and real tokens. Test/tool prerequisites are prepared
   explicitly, never hidden downloads inside offline check or test contracts.
3. Run proportionate checks on the exact slice head. Code uses relevant build,
   vet, golangci-lint and behavioral tests, Go target 300/hard cap 330, Markdown
   cap 300 and applicable shell/workflow/config validation. Docs-only work uses
   owning static checks, no gratuitous full Go suite. Record tool versions,
   commands/results and behavior-to-evidence map, not assertion totals.
4. Obtain independent concurrent design/security review of the exact base..head
   diff under standard audit mode. Address blocking findings only. Record the
   reviewed/tested head, refactor/preservation decision and unresolved gates.
5. From the clean integration worktree, reverify that the rollup is still the
   recorded base and the candidate is the approved head. Fast-forward only with
   git merge --ff-only using that exact commit. No untested merge commit,
   cherry-pick/replayed changes, force/reset or automatic conflict resolution.
   If rollup advanced, do not merge the stale candidate. Update/recreate only
   owned slice work in its worktree, rerun affected checks and review its delta.
6. Confirm the integrated head equals the accepted slice head and run applicable
   cumulative checks there. Only that green integrated head becomes the next
   slice base. If a check fails, stop new slices, report the failure and repair
   only under current authority. No automatic rollback or declaration of
   success.
7. Record source-ready status separately from publication/activation. Retain the
   slice commits/review evidence until the final PR is accepted. The owner
   continuation permits the next eligible slice only after all current gates
   pass, not merely because the local merge succeeded.

Full integrated checkpoints cover foundation 02, completed skills 10, native
apply 12, journey/retirement 13 and release/source preparation 17/18. Reuse
shared behavioral evidence, run only relevant gates between checkpoints and the
full applicable product/repository gate before the final migration PR. Native
runner or tool gaps remain explicit blockers for the affected acceptance, not
mocked portability claims or skipped checks described as passes.

## Single migration implementation PR

After Slices 01-17 source work and Slice 18 source preparation are integrated
and accepted locally, authorize publication separately. Slice 18 live activation
is not a prerequisite for this source PR, that would require released code
first. Keep its release/Homebrew/native availability evidence visibly pending
rather than claim that code-ready means release-ready. The independent website
stream stays under its own worktree/owner and authority, no unrequested
marketing app.

In the rollup's own worktree, run the mandatory pr-description fresh-main
publication helper to fetch/rebase onto current origin/main and verify it is an
ancestor. Do not merge main as a freshness substitute. If HEAD changes, re-run
the affected checks, exact-head review and complete final integration gate.
Preserve the accepted scope when resolving incoming main changes, escalate
conflicts that require wider decisions. No already-pushed history rewrite or
force-with-lease without explicit authority.

Publish only migration/chameleon and create one Conventional Commit migration
PR with --base main, a complete reviewed diff, slice/evidence index, known
compatibility withdrawal and explicit remaining activation gates. Local slices
are review units, not public stacked PRs. Keep required remote CI/review on the
exact final head, local approval never substitutes for GitHub required checks.
Before merge, verify fresh head/base and all required evidence. If main moves,
rebase and revalidate the changed head through the same gate before updating.
No automatic main merge authority or blanket bypass is granted by this plan.
The existing docs/** main deployment must be classified before final merge,
with hosting effects approved or removed by their owning workstream. Local RFC
integration does not trigger that publisher.

## Post-merge activation and safeguards

After the migration PR merges, record its actual main commit and run required
full main validation. Slice 18 activation uses that actual merged source/tag and
newly verified artifacts, not cached identities from pre-rebase slice heads or
a pre-merge bundle. Release-please metadata PRs and Homebrew formula PRs are
normal later publication artifacts, not additional migration implementation PRs.

Release/tap jobs must stay inactive during local integration, the final PR and
its first main merge until separately authorized Slice 18 activation. Use an
explicit inactive-by-default dispatch/environment gate owned by 17/18 and verify
its event behavior, not an assumption that missing secrets prevents execution.
No release-please PR/tag/draft, release upload, tap/App change, native personal
apply or hosting/DNS activation is an incidental consequence of a source merge.
This is the initial migration activation gate, not a new human/second-bot
approval on every later stable formula PR. Once authorized, preserve the
automated trusted stable release/tap lane. Existing Slice 01 rename authority
remains separate. Live canary, publication,
Homebrew merge/install and released usage-skill checks still must complete after
the main merge before calling M1 release-ready.

## Acceptance evidence and stop conditions

| Contract | Smallest useful evidence |
| --- | --- |
| Clean reproducible base | Fresh origin/main and repository identity plus branch/worktree/base SHA readbacks, dirty coordination state unchanged |
| Exact reviewed integration | Recorded clean base and candidate SHA, ff-only accepted tip identity and green applicable cumulative checks |
| No stale proof | Base/head advancement invalidates affected results, rebase refreshes evidence before final publication |
| One source transition | Local slice register, one main-targeting migration implementation PR and no partial feature merges into main |
| No activation cycle | Source-ready proof before PR, explicit inactive event semantics, separate actual-main/post-release evidence afterward |

Stop on changed base/head, unclear worktree ownership, unrelated user changes,
nondeterministic/unexplained check failures, missing required native evidence,
conflicts outside the approved slice, unexpected external effects or source/
tag/bundle disagreement. Preserve failed state/evidence, do not reset shared
refs, force main, weaken gates or invent a second publisher to continue.
