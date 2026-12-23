# Website architecture

`website/` is a private pnpm workspace independent of the CLI release graph.
It owns Node/pnpm pins, one frozen lockfile and common development tools.

| Boundary       | Responsibility                                                                                              |
| -------------- | ----------------------------------------------------------------------------------------------------------- |
| documentation/ | Astro/Starlight configuration, public content, reading shell, search, app assets and Wrangler configuration |
| docs/          | Internal product/design/development/operations guidance, never published                                    |
| .impeccable/   | Shared workflow settings and surface contracts, with runtime review/question artifacts ignored              |

A marketing application belongs in sibling `website/public/`, with its own framework
configuration, output, build and Worker. Add it only when requested. Its
origin is `https://chameleon.soulcodex.link/`. Documentation remains at its own
origin.

Introduce `shared/` only for actual reusable responsibilities. Both applications
may consume shared modules. Shared modules never import application internals,
and the applications never import each other's generated output. Canonical
brand assets retain one source owner when a second consumer arrives.

The documentation app pre-renders HTML. Starlight owns routing, sidebar, TOC,
and Pagefind. The app owns the header identity, home introduction, code-copy
component, semantic theme mapping and build-origin/header integration.
It has no SSR, database, dynamic Worker handler or additional client framework.

Deployment selection is owned by documentation/src/config/deployment.ts.
Components do not parse environment configuration. Local and production builds
carry different origins and indexing policies. Wrangler serves built assets
directly and returns a real 404 for unknown paths.

Original PNGs and transform records belong in the documentation app until an
actual shared owner is needed. Only imported sized WebP derivatives and the
small favicon are emitted to readers.

## Localization ownership

The documentation application owns its supported locale catalog in
`documentation/src/i18n/locales.ts`. Starlight derives its locale configuration
from that catalog, with English at the root and Spanish under `/es/`.

`src/i18n/messages.ts` owns typed application copy. The `i18n` content collection
owns Starlight and Pagefind translation overrides. Starlight supplies language
switching, localized navigation and language metadata. Public page translations
share route identifiers under `src/content/docs/` and `src/content/docs/es/`.

A second website may consume a shared locale catalog once it has that actual
responsibility. Application copy and page content stay with their application.
