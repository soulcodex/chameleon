# Website context

This private pnpm workspace owns Chameleon public websites. Documentation is
the first application. Follow repository instructions, then load the relevant
guide before changing this workspace.

| Work                               | Required context                                                                                 |
| ---------------------------------- | ------------------------------------------------------------------------------------------------ |
| Product claims and reader tasks    | docs/PRODUCT.md                                                                                  |
| Application/shared ownership       | docs/ARCHITECTURE.md                                                                             |
| UI, copy, tokens or visual changes | The installed impeccable skill, docs/DESIGN.md when present, and the documentation surface brief |
| Content, locales and development   | docs/DOCUMENTATION_WEBSITE.md                                                                    |
| Hosting, origins, DNS or recovery  | docs/OPERATIONS.md                                                                               |
| Routes and old content             | docs/ROUTES.md                                                                                   |
| Artwork or derivatives             | documentation/src/assets/brand/PROVENANCE.md                                                     |

Impeccable is mandatory. Documentation is a Read surface. Respect the supplied
artwork and palette, inspect rendered light/dark desktop/mobile output and
complete the skill's applicable review/documentation workflow.

Keep authored TS/JS/Astro implementation at or below 300 physical lines using
ESLint. Split by responsibility and keep behavior-driving values owned.
Use Starlight navigation, content and search. Add tests only
for a concrete observable contract and realistic defect at its smallest layer.

The public content collection excludes internal website guidance and repository
RFCs/runbooks. Write definitive, accessible guidance about behavior, usage and
ownership. Keep execution status, temporary caveats and rollout history outside
tracked product documentation. Never separate prose ideas with semicolons.
Name tools directly. Keep shared guides adapter-independent and tool-specific
setup in the corresponding adapter guide. Use a named tool as an example when
a concrete adapter is needed.

Public documentation supports English and Spanish. Keep matching pages, localized
UI text and links complete in both languages. Preserve command names, flags,
manifest keys, paths and other machine identifiers when translating prose.

Prepare locally, with a working preview before any push. Hosting activation,
production publication, DNS/redirect changes and Pages retirement have separate
authority.
