# go-ornament

Floral ornament as SVG, drawn from a seed: a page margin, a square tile and
its frame, a decorated initial, and any vine a caller lays out. The same seed
always draws the same ornament. Pure Go.

It began as a port of [florilegium](https://github.com/kevinraymond/florilegium)
by Kevin Raymond (MIT), which draws its flowers in LuaTeX, and was first part
of [bytestone](https://git.bytestone.uk/hum3/bytestone).

```bash
go get git.bytestone.uk/hum3/go-ornament
```

```go
import ornament "git.bytestone.uk/hum3/go-ornament"

svg := ornament.Margin(20261228)
```

| Function | Draws |
|---|---|
| `Margin(seed)` | The authored margin: three stems up a 6.4 × 29.7 cm strip |
| `Tile(seed)`, `Frame()` | A square tile, and its corners alone |
| `Initial(letter, seed)` | A letter in a vine, as two ink masks |
| `Grow(vine, seed)` | A caller's `Vine`: its stems and the motifs on them (`Kinds()` lists the motifs) |

Each SVG is drawn in one ink as a luminance mask, for the page to colour.

## Licence

MIT. The geometry is florilegium's, Copyright (c) 2026 Kevin Raymond, MIT.
The initial's face is Latin Modern Roman 10 Bold, under the GUST Font
License (`font/GUST-FONT-LICENSE.txt`).

## Links

| | |
|---|---|
| Documentation | https://go-ornament.docs.bytestone.uk/ |
| Source | https://git.bytestone.uk/hum3/go-ornament |
| Mirror | https://github.com/drummonds/go-ornament |
