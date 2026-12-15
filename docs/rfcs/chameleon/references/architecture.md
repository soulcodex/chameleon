# Architecture

## Repository/product rename and versions

Slice 01 describes a separately authorized rename operation and identity
reconciliation after the RFC decision. This plan does not authorize that
mutation. Authenticate target-name availability before mutation. A public 404
for soulcodex/chameleon does not prove availability of a private/reserved name.
Rename existing repository ID 1169489663, then read back the unchanged
ID/node/history and the expected new slug. Verify old Git/web redirects. Do not
reuse the old slug for a new repository, which would break redirects.

Only after that gate use `github.com/soulcodex/chameleon` for the Go module and
canonical artifact/install URLs. Update local remote configuration without
running forbidden remote-list commands. Audit external action/reusable-workflow
references because GitHub does not redirect those. Pages project URLs also do
not inherit repository-rename redirects. Actual hosting/settings are rechecked
with the independent docs owner, not inferred from a failed unauthenticated
Pages API lookup.

Propose **0.1.0** as the first unpublished Chameleon product version, subject to
Slice 00 approval. Do not manufacture an Agentic 1.0 tag or preserve its
declared VERSION floor. Product, manifest API and OKF versions are separate: CLI
SemVer 0.1.0, Chameleon API chameleon.soulcodex.link/v1alpha and OKF 0.3. Later
Chameleon breaking changes use an explicit pre-1.0 version decision. Do not turn
the withdrawn Agentic compatibility requirement into permission to lose a user's
harness/config data.

## Go architecture and direct consumers

```text
cmd/chameleon/main.go                    process lifecycle only
cmd/di/di.go                             manual composition root
internal/domain/{harness,guidance,agent,mcp,skill}/
internal/application/{initialize,check,sync,rule,agent,mcp,skill}/
internal/adapters/cli/cobra/              input mapping, not policy
internal/adapters/output/{text,json}/    report presentation
internal/adapters/{manifest,markdown,filesystem,opencode}/
internal/adapters/source/{https,git}/      explicit skill acquisition only
internal/pkg/buildversion/               injected product/source identity
schemas/chameleon.schema.json            embedded structural contract
```

This adapts Valado's verified layer-first architecture, not its domain or
package graph. Domain owns typed resource paths/IDs, active-resource and limit
rules. Application owns read/check/change plans and only consumed interfaces.
Cobra, YAML/JSONC nodes, native config DTOs and concrete filesystem handles stay
in adapters. cmd/di constructs dependencies and streams explicitly. No Viper,
runtime DI framework, public Go SDK, catch-all utils package or speculative
interfaces for hypothetical adapters.

Use the standard library for embedding schemas/minimal scaffolds and for file
operations where its current APIs meet the boundary. Keep Cobra and a maintained
JSON Schema draft-2020-12 validator at the edge, with the same explicit dialect
in the editor schema suite. YAML-language-server 2.0.0 documents this support.
Prior source inspection found Cobra and santhosh-tekuri/jsonschema/v6 in Valado.
Maintained YAML v4 and HuJSON are candidates for source-preserving edits. Slice
02/03 pins supported compatible versions/licenses and proves strict frontmatter
semantics and JSONC round trips before persisting user data. Pinning need not
happen in a planning artifact.

The main execution paths are:

1. check/doctor: confined reads -> parse/structural and semantic validation ->
   deterministic diagnostics -> text/JSON. No writer capability is injected.
2. Mutator: confined read snapshot -> requested domain change -> complete
   validated write plan -> bounded filesystem commit -> concise result.
3. Skill acquisition/update: explicit HTTPS resolution -> private scratch ->
   complete payload/source/lock validation -> fail-fast canonical commit. No
   native apply, script execution or background fetch is implied.
4. Native sync: source/lock check -> selected skills profile -> OpenCode mapping
   -> render plan.
   Normal sync writes isolated staging only. --apply additionally reconciles
   the selected native root with owned-path/key receipts.
5. Release: exact-source validation -> policy-only metadata PR or verified
   draft -> one verified artifact bundle -> publication -> stable tap PR/merge.
   Release credentials are not accessible to ordinary CLI or PR validation.
