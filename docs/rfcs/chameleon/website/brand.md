# Website brand inputs and reading constraints

## Owner-supplied assets

Active input pattern: **`~/Downloads/chameleon-*.png`**. Four files were
visually inspected on 2026-12-15. Dimensions were independently checked with PNG
headers and `sips`. Downloads paths are local handoff inputs, never public-site
URLs.

| Source | Dimensions | Bytes | Verified content and role |
| --- | --- | --- | --- |
| `~/Downloads/chameleon-mascot.png` | 1254 x 1254 | 1,345,526 | Teal/lime mascot with cream face and bandana, no lettering. Optional restrained docs-home/support illustration |
| `~/Downloads/chameleon-wordmark.png` | 2172 x 724 | 1,374,918 | Lowercase **chameleon** wordmark. Canonical docs header identity with an accessible text/link name |
| `~/Downloads/chameleon-github-app.png` | 1254 x 1254 | 473,996 | Square mascot portrait on a cream background. Available for an approved small-icon/avatar derivative, not a request to create or rebrand a GitHub App |
| `~/Downloads/chameleon-sticker.png` | 1254 x 1254 | 1,350,293 | Combined mascot/layers/integration artwork lettered **chameleon**. Optional docs-home/support illustration, not a marketing hero |

SHA-256 of these exact inputs:

```text
chameleon-mascot.png     7ddce38ed1a28ab13240c805111d082eee23be8ab407a5e41ad213c534192e94
chameleon-wordmark.png   1aa1676389b99403de7de0878f91b1e02e11cf890ea77284e03c39f20fb24a70
chameleon-github-app.png a7bbb1db8b6c1ed5dc0ca70e431d2c568dfeb0d37bb1654e0fa55089712e8c5d
chameleon-sticker.png    db9c95e35c9ea17fa897b3305bdf891e9857cae920d6db402696df325c098137
```

The mascot, wordmark and sticker are 8-bit RGBA with alpha. The GitHub-app
portrait is an 8-bit indexed PNG with no alpha. Do not apply a blanket
transparency assumption or remove the portrait's cream background automatically.
The mascot hash matches the historical mascot. The wordmark and sticker
are updated Chameleon-lettered inputs and must not inherit historical
checksums. Recheck hashes immediately before copying because Downloads inputs
can be replaced independently of this handoff.

Copy, do not move, selected publication assets into
`website/documentation/src/assets/brand/`. Record filenames, input hashes,
owner-supplied provenance and any transformations. No edit to Downloads,
generated replacement image, redraw/recolor, face/wordmark crop or artistic
cleanup is authorized. Inspect existing white cutlines/edge texture against
both themes before treating them as defects. The wordmark is the header
identity. The mascot/sticker remain optional supporting illustrations.

Serve sized derivatives only when needed, retaining their originals and
source/transform records. Preserve alpha/sharp edges and use explicit
dimensions/aspect ratios. Do not load all full-resolution assets on every
reference page. Below-fold illustrations can lazy-load. Decorative images get
empty alt text. A linked logo needs a clear “Chameleon documentation” accessible
name without duplicate image/text announcements. At small sizes, use an approved
legible icon/text combination rather than shrinking the full wordmark until
unreadable.

## Palette and reading experience

Retain the accepted 12 color values. Rename the product-local CSS namespace to
Chameleon rather than carrying Agentic tokens into new code. Semantic roles, not
repeated raw hex values, own the actual theme mapping.

```css
:root {
  --chameleon-outline: #0D0600;
  --chameleon-teal-1: #3CC0AD;
  --chameleon-teal-2: #2DB59F;
  --chameleon-teal-3: #4EC9B0;
  --chameleon-mint: #ABE29E;
  --chameleon-lime-1: #C9DF5B;
  --chameleon-lime-2: #B7CF38;
  --chameleon-cream-1: #FBF7EF;
  --chameleon-cream-2: #FBE1B7;
  --chameleon-peach: #F4B786;
  --chameleon-coral: #FA7872;
  --chameleon-gray: #ACA9A7;
}
```

Use Starlight's supported theme mechanisms for
surface/text/link/focus/code/selection tokens. Keep the reading UI quiet, use a
workhorse/system reading face and monospace code, comfortable
measure/line-height and no unnecessary remote fonts. Preserve the character's
eyes/mouth and leave text/control space unobstructed. Do not turn the docs home
into a full-bleed mascot/wordmark marketing composition.

Outline on cream-1 has approximately 18.839:1 contrast, and outline on teal-1
about 8.949:1. Teal-1, teal-2, gray and coral on cream-1 are below 3:1, so they
are not acceptable normal text or required focus/UI boundaries there. Use dark,
underlined light-theme links rather than assuming brand teal is readable. Verify
actual composited states at WCAG AA thresholds: 4.5:1 normal text, 3:1 large
text and 3:1 required non-text indicators. Logos' contrast exception does not
cover adjacent navigation or controls. Never rely only on color.

Return to the [website handoff](../DOCS_WEBSITE_HANDOFF.md) for authority.
