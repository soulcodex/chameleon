# Website operations

The public production origin is `https://docs.chameleon.soulcodex.link/`.
Documentation is an assets-only Cloudflare Worker. Workers Builds is the sole
routine publisher. Website publishing is independent of CLI release tags.
The documentation does not require Cloudflare Access authentication.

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
| Repository / production branch | soulcodex/chameleon / main                                                       |
| Build root                     | website                                                                          |
| Node / pnpm                    | Workspace .node-version / package.json packageManager                            |
| Install control                | SKIP_DEPENDENCY_INSTALL=1                                                        |
| Build command                  | pnpm install --frozen-lockfile && pnpm cloudflare:build:docs                     |
| Deploy command                 | pnpm exec wrangler deploy --config documentation/wrangler.jsonc --env production |
| Watch paths                    | Documentation and shared build inputs listed below                               |
| Branch builds                  | Disabled                                                                         |
| Build cache                    | Disabled                                                                         |
| Production Worker              | chameleon-documentation                                                          |

The default config has a local name and no routes. workers.dev and preview URLs
are disabled. Only the explicit production environment owns the Custom Domain.
The website workspace owns the lockfile and tool versions. Keep the build root
at website, rather than the application directory.

A PR merge into main triggers the production publisher when a watched path
changes. GitHub owns PR review and required checks. Cloudflare owns the Git
connection, deployment credentials and build settings. Do not add a second
publisher through GitHub Actions.

### Build watch paths

Configure these include paths in Workers Builds. Paths are relative to the
repository root. Leave exclude paths empty.

```text
website/documentation/*
website/package.json
website/pnpm-lock.yaml
website/pnpm-workspace.yaml
website/.node-version
website/eslint.config.mjs
website/tsconfig.json
website/.gitattributes
```

Cloudflare's wildcard includes nested documentation paths. Shared dependencies
and tooling also trigger a build. Ordinary CLI-only changes skip it. Add new
consumed shared inputs to this list when adding them to the application.
An independent marketing application owns its own Worker and watch paths.

Cloudflare bypasses path filtering for pushes with zero changed files, 3000 or
more changed files, or 20 or more commits. See the
[build watch paths documentation](https://developers.cloudflare.com/workers/ci-cd/builds/build-watch-paths/).

### First deployment and connection

Select the account that owns soulcodex.link. Local remote commands use
CLOUDFLARE_ACCOUNT_ID to select it. Account IDs and credentials are not stored
in the application configuration. Keep credential values out of source and chat.

For a Worker without a deployment, the dashboard disables the repository
connection. Build and validate the reviewed main revision, then publish its first
deployment with the explicit production deploy command above. Connect Workers
Builds after that deployment. Use the same production command for future builds.

Review the selected repository, main branch, root, commands, GitHub App access
and deploy-token scope before connecting. Limit repository access to Chameleon.
Use a Chameleon deployment token and keep it managed by Cloudflare. Connecting
Builds can deploy immediately. Keep preview branch builds disabled.

Verify the build's full source SHA and resulting deployment. After connection,
main merges are the routine publication decision. Disconnect Builds to stop
automatic publishing during recovery.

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
