package ornament

// A tile (story 011) in the Delft manner: a square with a quarter-flower
// at each corner, so four tiles meeting complete the flower, and one motif
// from the margin's flora at the centre, grown by the seed. The corners
// are the set's, drawn from a fixed seed, identical on every tile.

const tileSide = 4.0 // cm

// tileCentres are the motifs a centre may be, in the order the seed picks from.
var tileCentres = []string{"flower", "lily", "blossoms", "sprig", "bud", "bells", "umbel", "leaf"}

// Tile draws the tile for seed: the same seed draws the same bytes, and
// every seed the same corners.
func Tile(seed uint32) []byte {
	c := frame()

	r := newRNG(seed*7919 + 17)
	m := motifs[tileCentres[r.int(0, len(tileCentres)-1)]]
	size := r.rangef(1.3, 1.6)
	c.put(`<g class="centre">`)
	c.push()
	c.translate(tileSide/2, tileSide/2-m.off(size)*0.5)
	if m.hang {
		c.translate(0, 0.45*size)
	}
	m.draw(c, r.fork(), size)
	c.pop()
	c.put("</g>")

	return c.svg(tileSide)
}

// Frame draws the tile without its centre (story 207): the square with
// the set's quarter-flower at each corner, the same bytes every time.
func Frame() []byte {
	return frame().svg(tileSide)
}

// frame is a tile's canvas with the corners drawn: the set's, from a
// fixed seed, each clipped to the square.
func frame() *canvas {
	c := newCanvas(tileSide)
	c.layer(lyBloom)

	// the square, to clip the corners to
	c.poly([]pt{{0, 0}, {tileSide, 0}, {tileSide, tileSide}, {0, tileSide}}, true)
	square := c.define()

	corners := newRNG(0x7e11e)
	for _, k := range [][2]float64{{0, 0}, {tileSide, 0}, {tileSide, tileSide}, {0, tileSide}} {
		rr := corners.fork()
		c.put(`<g class="corner">`)
		c.clipShape(square)
		c.push()
		c.translate(k[0], k[1])
		c.flower(rr, 1.05)
		c.pop()
		c.unclip()
		c.put("</g>")
	}
	return c
}
