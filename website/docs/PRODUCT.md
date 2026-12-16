# Chameleon

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Astro and Starlight in a private pnpm website workspace. Documentation is a
static application with Pagefind search. Cloudflare Workers Static Assets and
Workers Builds own production hosting.

## Users

The documentation serves English and Spanish readers. English uses root URLs,
and Spanish uses `/es/`. Readers can change language on the same page.

People maintaining their own portable personal agent-harness repositories.
They author guidance, prompts, MCP definitions and skills, then use an adapter
to generate configuration for their chosen agent tool.

## Product Purpose

Chameleon is a self-contained Go CLI for managing a user-owned harness.
The manifest owns intent and membership. Markdown owns guidance and prompts.
Adapters produce tool-specific configuration while preserving unrelated settings.

## Capabilities and Constraints

The harness contains rules with lazy routing, agents with unique role IDs,
MCP declarations and complete skill bundles. Scopes organize skills. Profiles
select a view. One lockfile records resolved content and provenance.

Checking is offline and read-only. Skill acquisition and updates use explicit
HTTPS operations. Sync stages adapter output. Apply changes the selected
adapter destination. The configured tool may start or connect enabled MCPs when
it loads that configuration.
Chameleon does not supervise MCP processes or authenticate OAuth sessions.

Linux and macOS installations support x86-64 and ARM64. Homebrew is the primary
installation method. The shell installer is an alternative, downloaded from a
versioned release tag in the Chameleon repository.

## Brand Commitments

Preserve the supplied mascot, wordmark, sticker and portrait with their original
lettering and exact twelve-color palette. Use the wordmark in the masthead and
the mascot beside the documentation home introduction. Asset provenance belongs
with the source artwork. Valado supplies website architecture and layout
precedents. Chameleon keeps its own identity.

## Product Principles

- Keep canonical sources under the user's control.
- Separate authoring, checking, acquisition, staging and adapter activation.
- Explain ownership and effects before asking a reader to run a command.
- Name each tool directly and use “adapter” for the shared concept.
- Write definitive, accessible documentation about lasting behavior and usage.
- Keep delivery status and execution records outside product documentation.
- Never separate prose ideas with semicolons.
- Preserve unrelated files, settings and original assets.

## Accessibility and Inclusion

Target WCAG AA with keyboard access, visible focus, light/dark reading,
responsive navigation, 200% zoom and usable long code/table content.
