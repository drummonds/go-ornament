# go-ornament

<style>
:root, .light { --ground: #fefdfb; --text: #0f1953; --draw: #2151bb; --second: #b4662f; }
@media (prefers-color-scheme: dark) {
  :root { --ground: #070d25; --text: #d8e6f9; --draw: #99c0f8; --second: #eea471; }
}
.dark { --ground: #070d25; --text: #d8e6f9; --draw: #99c0f8; --second: #eea471; }
:root { color-scheme: light dark; }
html, body { background-color: var(--ground); color: var(--text); }
.navbar.is-primary,
.navbar.is-primary .navbar-brand > a.navbar-item,
.navbar.is-primary .navbar-brand > a.navbar-item:hover,
.navbar.is-primary .navbar-brand > a.navbar-item:focus { background-color: var(--ground); color: var(--text); }
.breadcrumb li.is-active a, .content h1, .content h2, .content strong { color: var(--text); }
a, .content a, .breadcrumb a { color: var(--draw); }
.content a { text-decoration: underline; }
.content pre, .content code { background-color: transparent; color: var(--text); }
.content pre { border: 1px solid var(--draw); tab-size: 4; }

.ornament { position: relative; width: 12rem; max-width: 100%; }
.ornament .ink {
  position: absolute;
  inset: 0;
  background-color: var(--draw);
  mask-mode: luminance;
  mask-size: 100% 100%;
}
.ornament .second { background-color: var(--second); }
.ornament.vine { width: 100%; }
.specimen { display: flex; flex-wrap: wrap; gap: 1.5rem; align-items: flex-start; margin-bottom: 2rem; }
.specimen .drawn { display: flex; flex-wrap: wrap; gap: 1rem; flex: 1 1 12rem; justify-content: center; }
.specimen .code { flex: 2 1 24rem; min-width: 0; }
.specimen.tiles .ornament { width: 100%; }
.specimen.tiles .drawn { display: grid; grid-template-columns: repeat(2, minmax(0, 9rem)); gap: 0; }
.specimen.vine .drawn { flex-basis: 100%; }
.comparison { display: flex; flex-wrap: wrap; }
.comparison > div { display: flex; gap: 1rem; flex: 1 1 18rem; justify-content: center; padding: 1.5rem; background-color: var(--ground); }
.comparison .ornament { width: 9rem; }
</style>

Floral ornament as SVG, drawn from a seed, in pure Go. The same seed always
draws the same ornament. Each picture here is drawn by the code beside it.

```bash
go get git.bytestone.uk/hum3/go-ornament
```

[Source](https://git.bytestone.uk/hum3/go-ornament)

## Margin

Three stems up a 6.4 × 29.7 cm strip, for the side of a page.

<!-- example: margin -->

## Tiles

A square with a quarter-flower at each corner, so that four tiles meeting
complete the flower. The seed grows the motif at the centre.

<!-- example: tiles -->

## Frame

The tile's corners alone, to put something of your own inside.

<!-- example: frame -->

## Initial

A letter with a vine passing over and under its strokes. It comes as two
masks, so that the eyes of the flowers can take a second ink.

<!-- example: initial -->

## A vine of your own

Lay out the stems and the motifs and `Grow` draws them.

<!-- example: vine -->

## Motif kinds

A vine's `Motif` may ask for any of these, which `Kinds()` returns (in no
fixed order). A motif of any other kind is left out.

<!-- kinds -->

## Colouring

Each SVG is a luminance mask: white is ink and black is lifted out. Shown as
an ordinary image it is white, so use it as a CSS mask over the colour you
want. `mask-mode: luminance` is needed, and the box takes the drawing's
shape from the SVG's `viewBox`. Serve the page over HTTP: browsers do not
load a mask from a `file:` page.

```html
<div class="ornament" style="aspect-ratio: 40 / 40; mask-image: url(tile.svg)"></div>
```

```css
.ornament {
  width: 12rem;
  background-color: #2151bb; /* the ink */
  mask-mode: luminance;
  mask-size: 100% 100%;
}
```

For an initial, lay the second mask over the first, with the second ink as
its colour:

```html
<div class="initial">
  <div class="ornament" style="mask-image: url(initial.svg)"></div>
  <div class="ornament second" style="mask-image: url(initial-second.svg)"></div>
</div>
```

```css
.initial { position: relative; width: 12rem; aspect-ratio: 1; }
.initial .ornament { position: absolute; inset: 0; }
.initial .second { background-color: #b4662f; }
```

## On light and dark

The same initial and tile on a light ground and on a dark one.

<!-- comparison -->
