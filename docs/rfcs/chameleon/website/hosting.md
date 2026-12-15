# Website hosting and cutover contract

## Deployment contract

Retain the accepted docs-only Worker and Workers Builds direction. Recheck the
implementation-date Wrangler schema/help and Cloudflare contract before
configuring or executing anything.

- Own `website/documentation/wrangler.jsonc` with pinned project-local Wrangler.
  Static `assets.directory: ./dist`, trailing-slash handling and a real 404
  page. No SPA fallback, unnecessary ASSETS binding, SSR adapter or main
  handler.
- Base/local config has no routes, `workers_dev: false`, `preview_urls: false`
  and `send_metrics: false`. Production is an explicit environment with its own
  Custom Domain. Proposed names are `chameleon-documentation-local` and
  `chameleon-documentation`, subject to resource/ownership checks.
- Production build/deploy selection must be explicit. Local output uses local
  origins and noindex where applicable. Production Custom Domain, canonicals,
  sitemap and absolute documentation links use
  `https://docs.chameleon.soulcodex.link/`, with no preview noindex left behind.
- Workers Builds is the sole routine publisher. No Cloudflare Pages project and
  no parallel GitHub Actions production deploy pipeline. CI may validate/package
  without publishing.

### Permanent legacy-host redirect

Prepare a Cloudflare-native Single Redirect scoped to the exact old hostname,
subject to activation-time verification of zone ownership and rule support:

| Setting | Contract |
| --- | --- |
| Match | `http.host eq "agentic.soulcodex.link"`, covering HTTP and HTTPS |
| Target | `concat("https://docs.chameleon.soulcodex.link", http.request.uri.path)` |
| Status | `301`, permanent |
| Query string | Preserve explicitly |
| Route exceptions | Explicit meaningful replacements take precedence over the generic host redirect |

For example,
`https://agentic.soulcodex.link/commands/?example=1` redirects to
`https://docs.chameleon.soulcodex.link/commands/?example=1`. Do not send all old
paths to the docs home. The new origin owns final trailing-slash behavior and
404s for retired or unknown paths. Keep the docs Worker assets-only.

The old hostname must retain a working Cloudflare-proxied DNS/redirect binding
and valid TLS after Pages retirement. DNS alone cannot issue an HTTP redirect.
Verify certificate coverage for both exact hostnames before activation. In
particular, `*.soulcodex.link` does not cover
`docs.chameleon.soulcodex.link`. A certificate covering the exact nested name
must be active. Do not infer that it exists from the selected hostname or an
unrelated first-level certificate.

### Workers Builds settings

| Workers Builds setting | Intended value, verify before activation |
| --- | --- |
| Repository / production branch | The same renamed repository, `soulcodex/chameleon` / main, after identity readback. Do not connect a newly created repository |
| Build root | `website`, owning lockfile/Node/pnpm pins |
| Non-production branch builds | Disabled initially |
| Watch paths | Start with all relevant repo changes, including normative schema/example inputs consumed by the docs build |
| Install control | `SKIP_DEPENDENCY_INSTALL=1` with an explicit frozen install in the build command |
| Build command | `pnpm install --frozen-lockfile && pnpm cloudflare:build:docs`, implemented by docs-owned scripts |
| Deploy command | `pnpm exec wrangler deploy --config documentation/wrangler.jsonc --env production` |
| Credentials | Cloudflare-managed integration token scoped to the approved repo/Worker. No credential values in source or chat |
| Commit evidence | Full WORKERS_CI_COMMIT_SHA, build outcome and Worker version/deployment ID |

Docs-owned scripts cover Astro/type/lint checks, production build and emitted
HTML/link checks. `cloudflare:check` builds/validates docs and packages the
explicit production config with `wrangler deploy --dry-run` into ignored local
output. This is not a deploy. Loopback-only local Wrangler uses `--local` and no
remote bindings. Do not copy Valado scripts that also build its marketing app.

Connecting the Git integration or starting a build may publish immediately. Hold
integration connection/activation until the owner approves the selected
repository/account/zone/Worker/hostname and GitHub App/deployment-token scopes.
After activation, a merge to main is the routine docs release decision. Never
copy Valado Access policy or broadly scoped default credentials. Do not deploy
from PR jobs or expose cloud secrets to untrusted PR code.

## Ordered delivery and retirement

1. **Prepare.** Refresh baseline and instructions in the docs worktree.
   Inventory actual docs/deployment sources, old URLs and live-state unknowns.
   Keep any existing publisher/source operational while preparing the
   replacement. Select the new assets by this handoff, not their prefix alone.
2. **Build and validate locally.** Follow the mandatory Impeccable workflow
   above. Implement the independent docs app, truthful
   unreleased/current content, semantic tokens, search, 404 and asset
   provenance. Validate through Astro preview and local Wrangler. Use one
   canonical public source when migration completes, not two permanent editable
   copies.
3. **Approve activation.** Use the selected documentation hostname and permanent
   old-host redirect. Verify repository rename identity, Cloudflare
   account/zone/Worker, both DNS bindings/TTL, exact-host TLS and the proposed
   redirect rule/priority. Inspect actual Pages
   settings/deployment/domain, even if an earlier API lookup returned 404.
   Record current state and rollback material. Obtain explicit authority before
   connecting Builds, deploying or changing DNS.
4. **Publish and redirect.** Publish the exact approved production commit at
   `docs.chameleon.soulcodex.link` through the approved build path. Reconcile
   any conflicting CNAME at that hostname before its Worker Custom Domain
   attaches. Verify HTTPS/TLS, canonicals, assets, search, statuses/404 and
   production indexing before switching the old host. Under activation
   authority, reconcile the old host's recorded DNS to Cloudflare-proxied
   redirect ownership and enable its permanent rule. Verify HTTP and HTTPS
   requests return 301 with the intended Location, path/query handling, route
   exceptions and no loop. Record source/build/Worker and redirect-rule IDs.
5. **Retire actual Pages ownership.** After acceptance and under explicit
   authority, unpublish any live old Pages site and remove its obsolete
   Pages domain/DNS ownership while retaining the old hostname's working
   redirect DNS/TLS/rule. Remove `.github/workflows/docs.yml` Pages
   actions/permissions, but do not claim workflow deletion unpublishes a site.
   Do not leave a dangling Pages DNS target. If Pages is already inactive,
   record that readback instead of inventing a teardown. Verify the selected
   permanent redirect still works after retirement. Delete the github-pages
   environment only if unused and separately authorized.
6. **Retire obsolete source/tooling.** Replace old docs validation commands,
   remove the verified obsolete `docs/.mkdocs` stack/requirements/overrides and
   reconcile references/watch paths. Preserve internal docs and unrelated
   dependencies. No MkDocs or GitHub Pages path should remain the docs
   publisher.
7. **Retain recovery evidence.** Keep a known-good Worker/source/config and the
   recorded DNS/TLS/redirect-rule state. Rollback of a Worker does not restore
   DNS/settings or redirect rules. Permanent redirects can remain cached by
   clients, so verify the destination before enabling 301 and retain recovery
   at the new documentation origin rather than assuming a rule reversal brings
   every reader back to Pages.
   Fix/revert main as needed so the next automatic build cannot reintroduce a
   regression. Pages is not an implicit fallback after retirement. Recovery
   writes still need authority. No force-push or blind deletion of historical
   deployments.

Return to the [website handoff](../DOCS_WEBSITE_HANDOFF.md) for authority and
validation.
