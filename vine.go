package ornament

// A vine (story 018) is a composition given point by point, where the
// margin's is hand-picked: the stems and the motifs of a genealogical
// chart, placed by internal/chart, drawn by the same canvas and flora and
// so the same mask of white ink and black lifts.

// Vine is a composition to grow: the page's size and the stems and motifs
// on it, in page centimetres with y up.
type Vine struct {
	Width, Height float64
	Stems         []Stem
	Motifs        []Motif
	// Pen is how many times the margin's width a motif's own stem (a
	// sprig's, a tendril) is drawn, for a drawing seen smaller than the
	// margin; 0 is once.
	Pen float64
}

// Pt is a point on the page, cm, y up.
type Pt struct{ X, Y float64 }

// Stem is a tapered stem through its points, smoothed, W0 wide at the
// first and W1 at the last.
type Stem struct {
	Pts    []Pt
	W0, W1 float64
}

// Motif is one of the flora at a point: Kind is a key of the margin's
// motifs (flower, lily, blossoms, cyme, umbel, sprig, leaf, bud, bells,
// tendril), its base at X, Y, pointing at Angle degrees (90 is up), Size
// as the margin sizes it.
type Motif struct {
	Kind        string
	X, Y        float64
	Angle, Size float64
}

// Kinds are the motifs a vine may ask for.
func Kinds() []string {
	out := make([]string, 0, len(motifs))
	for k := range motifs {
		out = append(out, k)
	}
	return out
}

// Grow draws the vine: the same vine and seed draw the same bytes. A
// motif of a kind the flora lacks is left out.
func Grow(v Vine, seed uint32) []byte {
	c := newCanvas(v.Height)
	if v.Pen > 0 {
		c.pen = v.Pen
	}
	r := newRNG(seed*7919 + 17)
	c.layer(lyStem)
	for _, s := range v.Stems {
		pts := make([]pt, len(s.Pts))
		for i, p := range s.Pts {
			pts[i] = pt{p.X, p.Y}
		}
		if len(pts) >= 2 {
			c.stem(catmull(pts, 5), s.W0, s.W1)
		}
	}
	for _, m := range v.Motifs {
		mo, ok := motifs[m.Kind]
		if !ok {
			continue
		}
		rr := r.fork()
		c.layer(mo.layer)
		c.push()
		c.translate(m.X, m.Y)
		c.rotate(m.Angle - 90)
		mo.draw(c, rr, m.Size)
		c.pop()
	}
	return c.svg(v.Width)
}
