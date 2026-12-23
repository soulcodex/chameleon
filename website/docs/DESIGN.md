---
name: 'Chameleon'
description: 'A calm, readable handbook with original Chameleon artwork and warm cream and ink surfaces.'
colors:
  outline: '#0d0600'
  teal-1: '#3cc0ad'
  teal-2: '#2db59f'
  teal-3: '#4ec9b0'
  mint: '#abe29e'
  lime-1: '#c9df5b'
  lime-2: '#b7cf38'
  cream-1: '#fbf7ef'
  cream-2: '#fbe1b7'
  peach: '#f4b786'
  coral: '#fa7872'
  gray: '#aca9a7'
  surface-raised-dark: 'color-mix(in srgb, #fbf7ef 7%, #0d0600)'
  surface-raised-light: 'color-mix(in srgb, #fbe1b7 24%, #fbf7ef)'
  muted-dark: 'color-mix(in srgb, #fbf7ef 76%, #0d0600)'
  muted-light: 'color-mix(in srgb, #0d0600 76%, #fbf7ef)'
  line-dark: 'color-mix(in srgb, #fbf7ef 22%, #0d0600)'
  line-light: 'color-mix(in srgb, #0d0600 22%, #fbf7ef)'
  warning-dark: 'color-mix(in srgb, #fbe1b7 12%, #0d0600)'
  note-dark: 'color-mix(in srgb, #3cc0ad 12%, #0d0600)'
  note-light: 'color-mix(in srgb, #3cc0ad 12%, #fbf7ef)'
  syntax-accent-dark: 'color-mix(in srgb, #fbf7ef 65%, #3cc0ad)'
  syntax-accent-light: 'color-mix(in srgb, #0d0600 65%, #3cc0ad)'
typography:
  page-title:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"
    fontSize: '2.25rem'
    fontWeight: 600
    lineHeight: 1.25
  page-title-small:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"
    fontSize: '1.875rem'
    fontWeight: 600
    lineHeight: 1.25
  headline:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"
    fontSize: '1.6rem'
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: '-0.02em'
  title:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"
    fontSize: '1.25rem'
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: '-0.02em'
  body:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"
    fontSize: '1.0625rem'
    fontWeight: 400
    lineHeight: 1.75
  label:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"
    fontSize: '0.875rem'
    fontWeight: 400
    lineHeight: 1.4
  toolbar:
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"
    fontSize: '0.8125rem'
    fontWeight: 500
    lineHeight: 1.4
  code:
    fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace"
    fontSize: '0.875rem'
    fontWeight: 400
    lineHeight: 1.7
rounded:
  sm: '0.25rem'
  md: '0.5rem'
spacing:
  xs: '0.25rem'
  sm: '0.5rem'
  md: '0.75rem'
  base: '1rem'
  code: '1.25rem'
  lg: '1.5rem'
  xl: '2rem'
components:
  first-harness-action:
    backgroundColor: '{colors.mint}'
    textColor: '{colors.outline}'
    rounded: '{rounded.md}'
    padding: '0.65rem 1rem'
  first-harness-action-hover:
    backgroundColor: '{colors.mint}'
    textColor: '{colors.outline}'
  copy-control:
    backgroundColor: 'transparent'
    rounded: '{rounded.sm}'
    padding: '0.5rem 0.75rem'
  copy-control-hover:
    backgroundColor: '{colors.mint}'
    textColor: '{colors.outline}'
  copy-control-copied:
    backgroundColor: '{colors.mint}'
    textColor: '{colors.outline}'
  sidebar-link:
    typography: '{typography.label}'
    rounded: '{rounded.sm}'
    padding: '0.3em 0.5rem'
  sidebar-link-current:
    backgroundColor: '{colors.mint}'
    textColor: '{colors.outline}'
    rounded: '{rounded.sm}'
  search-trigger:
    rounded: '{rounded.md}'
    height: '2.5rem'
  search-field:
    rounded: '8px'
    height: 'calc(64px * 0.8)'
    padding: '0 calc(70px * 0.8) 0 calc(54px * 0.8)'
  code-frame:
    rounded: '{rounded.md}'
  code-content:
    typography: '{typography.code}'
    padding: '1.25rem'
  code-content-light:
    backgroundColor: '{colors.cream-1}'
    textColor: '{colors.outline}'
  code-content-dark:
    backgroundColor: '{colors.outline}'
    textColor: '{colors.cream-1}'
  pagination-link:
    rounded: '{rounded.md}'
    padding: '1rem'
---

# Design System: Chameleon

## Overview

**Creative North Star: "Calm, readable handbook"**

Chameleon pairs a familiar documentation shell with its original cheerful mascot and wordmark. Warm cream and ink surfaces support sustained reading. The supplied lettering and twelve-color artwork palette establish the identity.

System typography, underlined prose links and a restrained spacing rhythm keep guidance easy to follow. Navigation, examples and visible interaction states carry the interface. Tonal surfaces and fine borders separate content without decorative depth.

**Key Characteristics:**

- Original artwork and lettering retain their colors, proportions and illustrated edges.
- Cream and ink reading themes share mint selection and confirmation states.
- System reading type and monospace examples keep the hierarchy familiar.
- Starlight owns navigation, the table of contents and Pagefind search.

## Colors

The palette combines warm cream and near-black ink with the teal, mint and warmer details of the supplied artwork. The frontmatter preserves every original palette value. Theme mixtures retain the source `color-mix()` expressions with their base colors resolved.

### Primary

- **Teal 1:** The dark-theme link and focus accent. It also tints note surfaces and mixes with reading text for syntax accents in both themes.
- **Teal 2 and Teal 3:** Preserve these colors within the original illustrations and lettering.
- **Mint:** The shared selection, current-page, first-harness action and copy-confirmation fill. Pair it with ink text.
- **Syntax accents:** Theme-specific mixtures of reading text and Teal 1 distinguish functions, constants, keywords and code links without introducing a separate palette.

### Secondary

- **Lime 1 and Lime 2:** Preserve the original artwork's green details.
- **Peach and Coral:** Preserve the original artwork's warm details.

### Neutral

- **Outline:** Near-black ink for light-theme text, links and focus. It becomes the dark-theme page surface and remains the text color on mint.
- **Cream 1:** The light-theme page surface and dark-theme reading text.
- **Cream 2:** The light warning surface and the warm tint mixed into the light raised surface.
- **Gray:** Preserve the original artwork's gray details.
- **Raised surfaces:** Theme-specific mixtures distinguish the sidebar, inline code and code toolbar from the page.
- **Muted text and lines:** Theme-specific mixtures of text and surface provide secondary labels and dividers.
- **Note and warning surfaces:** Restrained theme mixtures support explanatory and caution content. The light warning uses Cream 2 directly.

### Named Rules

**The Original Artwork Rule.** Keep the supplied mascot, wordmark, sticker and portrait intact. Preserve their source colors, lettering, proportions, transparency and illustrated edges.

**The Reading Contrast Rule.** Use ink links on cream and teal links on ink. Keep prose links underlined and use mint with ink text for the current page, the first-harness action and copy confirmation.

## Typography

**Reading Font:** The system sans-serif stack in the frontmatter. Starlight appends its system and emoji fallbacks.

**Code Font:** Starlight's system monospace stack in the frontmatter.

**Character:** Familiar, compact headings and generous body leading support long guidance. Original illustrated lettering supplies brand expression without an additional display font.

### Hierarchy

- **Page title:** Semibold document title. Use `page-title`, changing to `page-title-small` at the narrow breakpoint.
- **Headline:** Semibold second-level section heading, with balanced wrapping and slightly tightened tracking.
- **Title:** Semibold third-level section heading using the same balanced wrapping and tracking.
- **Body:** Regular reading copy. Paragraphs and list items have a maximum measure of (70ch).
- **Label:** Compact desktop sidebar and search-trigger text. Current sidebar labels use semibold weight (600). Mobile sidebar links inherit the body size.
- **Toolbar:** Compact language and copy-control text. Language labels use medium weight (500), while the Copy button inherits regular text weight.
- **Code:** Monospace fenced examples with their own tighter leading. Inline code uses the inherited smaller code size (0.8125rem). Tables use compact reading text (0.9375rem).

The type ramp uses explicit roles rather than a mathematical scale. Tight tracking applies to headings inside Markdown content. The Starlight page title keeps its inherited tracking.

### Named Rules

**The Reading Rhythm Rule.** Keep body copy within the reading measure and preserve the distinction between prose, compact navigation labels and monospace examples.

## Layout

A fixed masthead frames a constrained reading column. The masthead height is (4.75rem), the left sidebar width is (16.5rem), and the content maximum is (47rem). The desktop table of contents sits to the right of the reading column with a fine divider. Sidebars scroll independently when their contents exceed the viewport.

The spacing tokens collect the repeated quarter-rem steps used by the shell and custom components. Content panels use vertical padding (1.5rem), with horizontal padding (1rem) increasing to (1.5rem) for the wide shell. Consecutive prose blocks use a (1rem) rhythm. Section headings after other content receive a larger gap (1.5em).

- At or below (30rem), the page title uses its smaller role. The wordmark narrows from (10.5rem) to (8.5rem) and the separate Docs label is hidden.
- At (38rem) and above, the introduction component places its fixed-width mascot beside flexible copy. Below that breakpoint, its existing content order stacks the mascot beneath the copy and action.
- At (50rem) and above, the sidebar is persistent and search gains its bordered text trigger. Below that width, the menu opens the navigation pane and search uses its icon control.
- At (72rem) and above, the table of contents occupies the right sidebar. Below that width, it uses Starlight's compact control beneath the masthead.

Code frames have a shrinkable width. Long code lines scroll inside the focusable code area. Tables remain within the content width and scroll horizontally when needed.

## Elevation & Depth

Reading surfaces use tonal layering and fine borders. Code frames and pagination have no drop shadow. Search uses Starlight's large dialog shadow, an overlay and a gently blurred backdrop (0.25rem). The sidecar records the exact inherited light and dark dialog shadows.

### Named Rules

**The Flat Reading Surface Rule.** Keep reading panels, code frames and pagination flat. Reserve the inherited dialog shadow and blurred backdrop for search.

## Shapes

Use the small rounded token for sidebar links, keyboard hints and copy controls. Use the medium rounded token for the first-harness action, code frames, desktop search trigger and pagination. Borders are thin (1px), using the theme's line color. Search input corners retain Pagefind's radius (8px).

Code frames clip their outer corners while the code area scrolls internally. Artwork retains its complete original silhouette and transparent edges. Interface SVG icons use the implemented arrow, copy and checkmark paths.

## Components

### First-harness action

A clear mint action with ink text and a localized label. It uses the medium radius, semibold weight (600), a minimum height (48px), and an arrow separated from its label by (0.75rem). Hover retains the same mint fill. Keyboard focus uses the shared outline.

### Code copy control

A persistent, compact text-and-icon button in every code toolbar. The resting fill is transparent. Hover and copied states use mint with ink text. The control has a minimum width (6rem), minimum height (44px), small radius and a label gap (0.5rem).

Copying temporarily disables the button and changes the label to Copying. Success replaces the copy SVG with a checkmark and changes the visible label to Copied, alongside an announced status. The confirmation resets after (2200ms). Failure shows a visible manual-copy instruction beneath the block. The clipboard receives only the source content. Labels, accessible names, status messages and manual recovery instructions come from the current language catalog.

Keyboard focus uses the shared outline with an inward offset (-2px) to remain inside the toolbar. No entrance animation is applied to copy states.

### Code frame

A flat, bordered container with medium corners and a raised toolbar. The toolbar identifies the language, placing its label opposite Copy. Terminal identifies shell examples. The code area uses the code type role and code padding token. Its focus outline uses an inward offset (-3px).

Shiki uses its CSS variables theme with Chameleon color assignments. The code area uses the page surface and reading text in each theme. Functions, constants, keywords and code links use the syntax accent mixture. Strings, parameters and string expressions keep the reading text color. Comments and punctuation use the muted text role. The raised toolbar and fine border distinguish the block from surrounding prose.

### Navigation

Starlight owns grouped sidebar links and the table of contents. Sidebar items are compact, left aligned and connected by fine group dividers. Current-page links use mint, ink and semibold text. Other links keep the theme text color, with the shared focus outline. Group carets rotate with the inherited short transition (0.2s ease-in-out).

Keep the original wordmark in the masthead link, with a single accessible name from the current language catalog. The adjacent documentation label follows the responsive visibility rule. Starlight localizes the theme selector and supplies a language selector that preserves the page between English and Spanish.

### Search

Starlight's search trigger uses a thin border and medium corners on desktop, with an inline shortcut hint. Hover strengthens its border and text. On narrow screens the trigger becomes a magnifier control.

Pagefind supplies the search field and results within Starlight's dialog. The field uses the theme surface, text and line colors, with the link accent on focus. Placeholder text uses the muted role. Search results retain text excerpts and a clear focused result treatment. The desktop dialog has a maximum width (40rem), while the mobile dialog fills the viewport.

### Pagination

Previous and next links use flat, bordered containers with medium corners and padding from the base spacing token. A small direction label sits above the larger destination title (1.5rem). Hover strengthens the border. Keyboard focus uses the shared outline. Links wrap into one column when a pair cannot fit.

### Introduction artwork

The building-blocks mascot appears at a fixed width (175px) with its aspect ratio intact. The introduction component uses a flexible copy column and a gap from the large spacing token. Its accessible image description names the mascot, green bandana and stacked blocks. Keep the artwork's complete silhouette.

## Do's and Don'ts

### Do:

- **Do** use the supplied artwork with its original lettering, colors, aspect ratio and edges.
- **Do** use the semantic Chameleon theme properties so surfaces, borders, text and focus adapt together.
- **Do** keep prose links underlined and provide visible keyboard focus for every control.
- **Do** retain mint with ink text for current navigation and copy confirmation.
- **Do** keep long code and tables within their own horizontal scroll containers.
- **Do** use Starlight navigation and Pagefind search with the existing theme mapping.

### Don't:

- **Don't** redraw, recolor, crop or clean up the supplied artwork or replace its lettering with a font.
- **Don't** apply the colorful artwork palette to body text without the established theme contrast mapping.
- **Don't** add decorative shadows to reading panels, code frames or pagination.
- **Don't** hide copy controls until hover or communicate copy success with color alone.
- **Don't** stretch the reading column to accommodate long commands or tables.
- **Don't** introduce remote fonts or a second navigation system.
