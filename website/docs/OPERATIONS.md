# Website operations

The production origin is `https://docs.chameleon.soulcodex.link/`.
Documentation is an assets-only Cloudflare Worker. Workers Builds is the sole
routine publisher. Website publishing is
independent of CLI release tags.

## Build targets

| Command                   | Origin and indexing                                                |
| ------------------------- | ------------------------------------------------------------------ |
| pnpm dev:docs             | 127.0.0.1:4351, development                                        |
| pnpm build + pnpm preview | 127.0.0.1:4352, unindexed built preview                            |
| pnpm build:production     | Canonical production origin, indexable                             |
| pnpm cloudflare:check     | Production checks/build and Wrangler dry-run packaging, no publish |

`WEBSITE_DEPLOYMENT_TARGET` selects development/local/production. Unknown values
fail the build. Local output blocks robots and adds noindex. Production output
must not retain preview restrictions. Rebuild locally before leaving a preview
for review, so it does not reuse production canonicals.

## Local Worker

```sh
pnpm cloudflare:check
pnpm build
pnpm --filter @chameleon/documentation cloudflare:dev
```

Wrangler listens on loopback at port 4353 with `--local`. No remote bindings,
main handler or ASSETS binding is configured. The compatibility date matches the
pinned workerd runtime's 2026-12-08 date. Packaging stays under ignored
documentation/.wrangler/production. Use the actual pinned CLI help before operations.

## Workers Builds contract

| Setting                        | Value                                                                            |
| ------------------------------ | -------------------------------------------------------------------------------- |
| Repository / production branch | soulcodex/chameleon / main, verified identity                                    |
| Build root                     | website                                                                          |
| Install control                | SKIP_DEPENDENCY_INSTALL=1                                                        |
| Build command                  | pnpm install --frozen-lockfile && pnpm cloudflare:build:docs                     |
| Deploy command                 | pnpm exec wrangler deploy --config documentation/wrangler.jsonc --env production |
| Watch paths                    | All relevant repository changes, including consumed normative inputs             |
| Branch builds                  | Disabled                                                                         |
| Production Worker              | chameleon-documentation, subject to resource ownership checks                    |

The default config has a local name and no routes. workers.dev and preview URLs
are disabled. Only the explicit production environment owns the Custom Domain.
Account/token/GitHub App scope must be reviewed before connecting Builds, which
can deploy immediately. No secrets belong in source or chat.

## Host redirect

Configure a permanent HTTP 301 from `agentic.soulcodex.link` to
`docs.chameleon.soulcodex.link`, preserving paths and query strings. Use a
Cloudflare Single Redirect for the exact old host. DNS alone cannot return an
HTTP redirect. Keep the docs Worker assets-only.

Verify the destination, exact nested-host TLS, both DNS bindings and redirect
readback. A certificate for `*.soulcodex.link` does not cover
`docs.chameleon.soulcodex.link`. Keep the old host's DNS, TLS and redirect rule
working for readers with historical links. See ROUTES.md for path behavior.

## Recovery evidence

Record exact source SHA, Workers build result, Worker deployment/version and
redirect-rule IDs. Retain a known-good Worker/source and DNS/rule state. Worker
rollback does not restore DNS/settings. Fix/revert main as needed to prevent the
automatic publisher from restoring a bad build. Cached 301s may keep readers at
the new origin after a rule reversal, so recovery must work there too.

Live activation, TLS/DNS, redirect behavior and Pages retirement remain separate
evidence from local build/browser checks.
