# Documentation routes

Public content belongs to documentation/src/content/docs/. Internal website
and repository guidance stays outside the public collection and search index.

| Path                           | Reader task                                                        |
| ------------------------------ | ------------------------------------------------------------------ |
| /                              | Understand Chameleon and choose a starting point                   |
| /getting-started/installation/ | Install with Homebrew or the versioned Linux/macOS shell installer |
| /getting-started/quickstart/   | Create a first personal harness                                    |
| /concepts/ownership/           | Understand source, staging and adapter ownership                   |
| /custom-rules/                 | Author rules and configure lazy routing                            |
| /agents/                       | Manage agent identities and prompt bodies                          |
| /guides/mcp/                   | Declare MCPs and credential references                             |
| /skills/                       | Manage bundles, scopes, profiles and the lockfile                  |
| /guides/opencode/              | Stage and apply OpenCode configuration                             |
| /commands/                     | Look up CLI commands                                               |
| /reference/manifest/           | Look up manifest fields and path resolution                        |
| /reference/markdown/           | Understand Markdown budgets and OKF metadata                       |
| /reference/adapters/           | Check adapter capabilities                                         |
| /reference/diagnostics/        | Interpret validation results                                       |
| /troubleshooting/              | Resolve ownership, validation and apply conflicts                  |

## Language routes

The table lists English routes. Every page has a Spanish counterpart under
`/es/`, including `/es/` for the home page. Slugs remain the same in both
languages. Titles, navigation, descriptions, prose and UI controls are localized.
Starlight's language selector links to the corresponding page.

Internal Spanish links retain `/es/`. Fragments follow the translated headings.
Canonical and alternate-language links identify each language's own URL.

## Historical routes and host redirect

The old host redirects permanently to docs.chameleon.soulcodex.link with HTTP
301, preserving paths and query strings. Route exceptions need a meaningful
replacement. Redirect behavior is owned by Cloudflare zone rules.

Retired Agentic paths `/profiles/`, `/vendors/` and `/customization/` return a
real 404. They do not redirect to unrelated content or receive an SPA fallback.
An application profile is distinct from a Chameleon skill profile.

TOC anchors derive from page headings. Validate destination paths, fragments
and the real 404 response in the built site.
