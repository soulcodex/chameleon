# Chameleon artwork provenance

Original PNGs are owner-supplied Chameleon artwork. They were copied unchanged
from the owner's Downloads inputs. No generated artwork, recoloring, cropping
or edge cleanup was performed. Keep the illustrated outline and sticker edge.

| Original                 | SHA-256                                                          |
| ------------------------ | ---------------------------------------------------------------- |
| chameleon-mascot.png     | 7ddce38ed1a28ab13240c805111d082eee23be8ab407a5e41ad213c534192e94 |
| chameleon-wordmark.png   | 1aa1676389b99403de7de0878f91b1e02e11cf890ea77284e03c39f20fb24a70 |
| chameleon-sticker.png    | db9c95e35c9ea17fa897b3305bdf891e9857cae920d6db402696df325c098137 |
| chameleon-github-app.png | a7bbb1db8b6c1ed5dc0ca70e431d2c568dfeb0d37bb1654e0fa55089712e8c5d |

Mascot/wordmark/sticker preserve RGBA transparency. The portrait has an opaque
cream background, retained in its small favicon derivative. The portrait's
filename does not authorize creating or changing a GitHub App.

| Derivative              | Source and transformation                                                           | Role                               |
| ----------------------- | ----------------------------------------------------------------------------------- | ---------------------------------- |
| chameleon-wordmark.webp | Wordmark PNG, cwebp quality 92, alpha quality 100, width 600, aspect ratio retained | Header identity                    |
| chameleon-mascot.webp   | Mascot PNG, same options, width 360                                                 | Restrained supporting illustration |
| chameleon-sticker.webp  | Sticker PNG, same options, width 480                                                | Available supporting illustration  |
| public/favicon.png      | Portrait PNG, sips resize 64 by 64, full image retained                             | Browser favicon                    |

Sized imports have explicit dimensions. Original PNGs are not imported into
page output. Decorative illustration uses empty alt. The header link has the
single accessible name Chameleon documentation, with an empty-alt image.
