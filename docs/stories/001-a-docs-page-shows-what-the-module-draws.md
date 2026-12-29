# 001 — A docs page shows what the module draws (#1)

## Why

The module draws ornament, and nothing of its own shows what it draws: the
README is a table of function names. Someone deciding whether to use it has to
write a program to see a picture. bytestone's brand page shows tiles and the
margin, but not the frame, the initial or a caller's vine, and it is the site's
brand rather than the library's page.

## What changes

- **Page** `go-ornament.docs.bytestone.uk`, from a new `index.md` at the root: a
  gallery for someone deciding whether to use the module. It shows the margin,
  several tiles, the frame, an initial in its two inks and a vine grown from a
  layout of the caller's, each beside the code that draws it. It lists the motif
  kinds a vine may ask for, sorted (`Kinds()` returns them in no fixed order).
- **Examples:** each is written once, as Go. The build runs it for the picture
  and copies that same source onto the page. `index.md` holds the prose and
  marks where each example goes. The examples are compiled by `task check`.
- **Colouring:** the SVGs are luminance masks, so the page shows each through a
  CSS mask, and says how, with the CSS a caller needs.
- **Colours:** bytestone's, copied into this repository from its
  `internal/brand/palette.go`, following the reader's light or dark setting:

  | Used for | Light | Dark |
  |---|---|---|
  | ground | `#fefdfb` | `#070d25` |
  | text | `#0f1953` | `#d8e6f9` |
  | drawings | `#2151bb` | `#99c0f8` |
  | initial's second ink | `#b4662f` | `#eea471` |

  `md2html`'s pages are light only, so this page carries its own CSS for the
  dark setting, its code blocks and links included.
- **Comparison strip:** one section at the end shows an initial and a tile on
  the light ground and on the dark, side by side.
- **Build:** a new `task docs:build` draws the pictures, renders the page into
  `docs/` and writes the favicon. It needs no module the repository does not
  already require.
- **`task-plus.yml`:** `pages_build` runs `task docs:build`; `pages_deploy`
  sends `docs/` by rsync to the site `go-ornament`.
- **`README.md`:** a Documentation link to the page.
- **`.gitignore`:** `docs/` is ignored whole today. `docs/stories/` is tracked;
  what the build writes stays ignored.
- **Docs server** (`~/Cloudstation/IT/statichost`, not this repository; the
  human's step): `go-ornament.docs.bytestone.uk` becomes a site, before the
  first deploy.

## Acceptance

| Thing | When | Outcome |
|---|---|---|
| `task docs:build` | on a clean checkout | `docs/index.html`, its pictures and a favicon are written |
| `task docs:build` | run twice on the same source | the same bytes both times |
| `task check` | an example no longer compiles against the module | fails |
| the code shown beside a picture | an example's seed or layout is changed and the page rebuilt | code and picture both show the change |
| margin, tiles, frame, initial, vine | page opened | each is visible, beside the code that draws it |
| motif kinds | page opened | every kind of `Kinds()`, in sorted order |
| the initial | page opened | both inks show, the second in copper |
| ground, text, code, drawings | reader's setting is light | the light colours above, all readable |
| ground, text, code, drawings | reader's setting is dark | the dark colours above, all readable |
| comparison strip | either setting | an initial and a tile in both schemes side by side |
| `git status` | after `task docs:build` | nothing the build wrote is listed |
| `tp pages deploy` | after the build | `docs/` goes to the site `go-ornament` |
| `https://go-ornament.docs.bytestone.uk/` | after the site exists and the first deploy | 200, the page as built |
| `README.md` | after this story | links to the page as Documentation |

## Out of scope

- Space-filling layout (`ROADMAP.md`): it gets a section when there is
  something to show.
- A workbench for the drawing code: many seeds side by side, experiments.
- Swatches or any other control to recolour the page.
- Changes to what the module draws or to its API, `Kinds()`' order included.
- bytestone's brand page, which stays as the site's brand.
- Keeping the copied colours in step with bytestone's by any automatic means.

## Decisions

none

## Done when

- [ ] tests express the acceptance table and pass
- [ ] spec updated
- [ ] ADR written if a fork was resolved
- [ ] roadmap ticked and stamped; changelog entry
- [ ] issue closed with a link to the release
