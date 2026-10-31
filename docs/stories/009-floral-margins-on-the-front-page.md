# 009 — Floral margins on the front page (#82)

**Status:** proposed
**Roadmap:** none — the look of the front page (story 006)

## Why

The front page (story 006) is correct and plain: a slogan, a count, a
search box and a tree of cards on white. A visitor meeting the archive
should feel it is a place lives are kept with care, the way a good book
feels in the hand. [Florilegium](https://github.com/kevinraymond/florilegium)
(Kevin Raymond, MIT) draws procedurally generated Delft-blue floral
page margins for LuaLaTeX: petals, leaves and stems as parametric
curves computed as the page is set, in tones of one ink, with a *grown*
mode that fills the free space and initials and flowers at headings.
That is the look wanted here, in the margins of the front page, but the
site is static HTML built by Go, and florilegium has no HTML, SVG or
CSS output: it writes vectors into a PDF (and a PostScript port renders
through Ghostscript). So the story is a port of the drawing, not a use
of the package.

## Vocabulary

| Term | Meaning |
|---|---|
| Margin | The ornament down each side of the front page, outside the column of text |
| Ornament | The drawing: stems that branch, leaves on them, flowers of petals, drawn as curves |
| Ink | The one colour the ornament is drawn in, tones of it for depth: the site's link blue, so it follows the palette in light and dark |
| Seed | What makes one drawing rather than another; the same seed draws the same ornament |

## How

| Way | Complexity | Testability | Domain clarity | Operational risk |
|---|---|---|---|---|
| **Port the drawing to Go**: the build writes `site/margin.svg` (stems, leaves, petals as SVG paths with `currentColor`), and `style.css` places it down the front page's sides | a few hundred lines of geometry, bounded: curves to SVG path text, no library | the SVG is deterministic from the seed, so a fixture pins it; its structure (groups, path counts) is testable without an eye | high: the ornament is the site's, drawn by the builder like the shards and the tree | none: a static file, no runtime dependency, works without wasm |
| Render once with LuaLaTeX, convert to SVG (`pdftocairo`), commit the file | an afternoon | none to test | low: a picture pasted in | a TeX toolchain to make it, a heavy fixed image, cannot follow the palette or be regrown |
| Draw in the browser from `kinship.wasm` | small on top of the port | as the port | the page without wasm is undecorated; the ornament appears after load | a flash of bare page; decoration tied to the search's wasm |

The port is the choice: a static SVG from the build is the site's way of
doing things (lofigui, HTML and CSS first), and the drawing is the
part worth having. The browser could draw it later from the same Go.

## What changes

- `internal/ornament` (or a name the port earns): a seeded generator of
  stems, leaves and flowers as SVG paths, the geometry ported from
  florilegium's Lua with its MIT notice kept in the source and in the
  README's credits.
- `site.Build` writes `site/margin.svg`; `index.html` and `style.css`
  place the ornament down both sides of the front page, in the ink
  (`currentColor` set from `--link`), behind nothing a reader needs.
- The seed: the day of the build, so the margins change daily, or the
  featured life's id, so they are hers; the story decides when the
  drawing is seen.

## Acceptance

| Viewport | Colour scheme | Outcome |
|---|---|---|
| wider than the text column plus margins (about 70 rem) | light | the ornament down both sides in the link blue, the text column unmoved |
| the same | dark | the same ornament in the dark scheme's link blue |
| narrower than 70 rem | any | no ornament; the page as it is today |
| any, wasm failing or absent | any | the ornament still shown: it is a file, not a script |
| print | | no ornament |

| Build | Outcome |
|---|---|
| the same seed twice | byte-identical `margin.svg` |
| a different seed | a different drawing of the same kind |
| any register, including one with no featured life | `margin.svg` written; the ornament does not depend on the records |

## Out of scope

- Person pages, item pages and documents: the front page only, until it
  is liked there.
- *Grown* mode (filling the free space round the text), initials and
  flowers at headings, and seasonal ageing; the margin first.
- Animation.

## Decisions

The port rather than a rendered picture: above. Whether the seed is the
day or the featured life is left to the build, and an ADR if it turns
out to matter.

## Done when

- [ ] tests express the acceptance table and pass
- [ ] README credits florilegium, MIT notice kept in the ported source
- [ ] changelog entry
- [ ] issue closed with a link to the release
