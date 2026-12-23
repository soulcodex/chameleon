# Documentation development

Use the Node version in `.node-version` and direct pnpm version pinned in
`package.json`. Run commands from `website/`. Do not bootstrap pnpm with Corepack.

```sh
pnpm install --frozen-lockfile
pnpm dev:docs
```

Development serves `http://127.0.0.1:4351/`. For a built preview with Pagefind:

```sh
pnpm build
pnpm preview
```

Built preview serves `http://127.0.0.1:4352/`. Rebuild before previewing after
source changes. Search is built by Pagefind and must be checked in built output,
rather than inferred from the development server.

## Content ownership

Public pages live in `documentation/src/content/docs/`. Use Markdown for prose
and MDX only for actual documentation components. Give every page a useful
title/description. Write definitive instructions about the supported workflow,
with examples that match the command contract. Keep delivery status and
execution history outside product documentation. Name tools and adapters
directly. Never separate prose ideas with semicolons.

Use fenced blocks with a language such as `sh`, `yaml` or `md`. CodeBlocks.astro
adds the language toolbar and accessible copy control. Shell blocks are labelled
Terminal. Copied text contains only the block content, without interface labels
or shell prompts. Keep commands and their output in separate blocks.

Internal guidance here and repository RFCs remain outside the collection and
search index. Do not copy obsolete Agentic profile/starter prose into Chameleon.
See ROUTES.md for old route disposition.

## Languages and translations

English is the default language at `/`. Spanish uses `/es/`. Keep the same route
identifiers in both trees so Starlight's language selector preserves the page.
Translate page titles, descriptions, sidebar labels and prose. Keep commands,
flags, API fields, resource IDs, version tags and machine paths unchanged.
Human-authored prompt examples can be translated without renaming their fields.

Write each language for its readers rather than following English sentence order.
Spanish uses direct instructions with tú and concrete verbs. Explain what a command
changes instead of translating internal abstractions literally. Use carpeta for
resource containers, zona de preparación for staging, and archivos que gestiona
Chameleon when describing ownership. Keep harness and skill as domain terms and
explain them on first use. Call the lockfile `chameleon.skills.lock.json`, introducing
it as archivo de bloqueo. Use ámbito and perfil consistently for skill organization.

Shared guides explain the harness and adapters without assuming a particular tool.
Keep destination paths, authentication mappings and runtime details in each adapter's
guide. A quickstart can use a named adapter as a concrete example without making it
the product's defining workflow.

Add or change a guide in both `src/content/docs/` and `src/content/docs/es/`.
Links in Spanish prose point to Spanish routes. Fragments match the translated
heading, so verify them in built HTML. Do not rely on English fallback pages.

`src/i18n/locales.ts` owns supported languages. `src/i18n/messages.ts` owns typed
custom UI copy, including accessible names and clipboard states. The i18n JSON
collection owns framework/search overrides. Starlight supplies its translated
shell and Pagefind selects the page's language. Both trees are pre-rendered.

Check language switching on a nested page, locale-preserving links, localized
search matches/empty states, copy text and feedback, and long labels on mobile.
Validate HTML language, canonical URLs and reciprocal hreflang links in output.

## Checks

```sh
pnpm check
pnpm lint
pnpm format:check
pnpm build
pnpm validate:html
pnpm validate:links
```

ESLint applies a 300-physical-line ceiling to maintained JS/TS/Astro files.
Astro checks component/types. html-validate checks emitted semantics. Linkinator
uses every emitted HTML file as an entry point to check both language trees,
including destinations, fragments and CSS assets through its loopback server.
It skips external origins and the separate local-preview canonical
origin. Canonical origins and HTTP serving receive separate
built-output/browser checks. It does not prove external availability.

The HTML validator permits Astro's legal self-closing void syntax and inline
highlighting styles. Its implicit-button-type advice is disabled for Starlight
controls outside forms. Authored copy buttons set type explicitly. The static
unique-landmark rule is disabled for Starlight's alternate desktop/mobile TOCs,
whose accessible visibility/names must be checked in the rendered browser.

Rendered checks cover both themes, desktop/mobile, keyboard navigation, search
matches/empty results, code-copy feedback, long code/tables, zoom and 404. Use
Impeccable captures and required review. No screenshot framework is installed.

## Dependency ownership

The workspace owns tool versions and the frozen lockfile. Upgrade Astro,
Starlight and MDX as a compatible family. Review pnpm overrides against the
packages they constrain and validate the actual build or crawl that consumes
them. Keep audit reports and upgrade investigation outside product guidance.

Wrangler belongs to this workspace. The documentation application owns its
configuration and static assets. See OPERATIONS.md for build and hosting commands.
