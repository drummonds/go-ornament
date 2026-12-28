package ornament

// The composition, after florilegium's authored.lua (Kevin Raymond, MIT):
// three stems through hand-picked control points up a margin 6.4 cm wide
// and 29.7 cm tall, leaves at chosen fractions of their length, and motifs
// at chosen points, each joined to its stem by a branch. Only the parameters
// are sampled (every petal, lobe and vein, and a jitter of a millimetre or
// two on the control points), so every seed gets the same garden,
// differently grown.

import "slices"

import "math"

const (
	width  = 6.4  // the margin, cm
	height = 29.7 // the page, cm
)

var root = pt{1.35, 0.75}

// stemSpec is a main stem: its control points (cm), base and tip width, and
// what grows at its tip.
type stemSpec struct {
	pts     []pt
	w0, w1  float64
	tip     string
	tipSize float64
	tipAng  float64
}

var stems = []stemSpec{
	{pts: []pt{{1.35, 0.75}, {2.3, 3.2}, {1.7, 6.6}, {2.9, 10.2}, {2.1, 13.8}, {3.2, 17.6}, {2.3, 21.2}, {2.9, 24.4}, {2.7, 25.6}},
		w0: 0.085, w1: 0.03, tip: "flower", tipSize: 1.7, tipAng: 90},
	{pts: []pt{{1.55, 0.75}, {3.1, 4.2}, {3.7, 8.3}, {2.7, 12.2}, {3.9, 15.8}, {4.4, 18.4}},
		w0: 0.065, w1: 0.028, tip: "lily", tipSize: 1.15, tipAng: 70},
	{pts: []pt{{1.15, 0.75}, {0.95, 3.6}, {2.1, 7.3}, {1.3, 10.6}, {1.4, 12.0}},
		w0: 0.06, w1: 0.028, tip: "flower", tipSize: 0.95, tipAng: 90},
}

// leafAt is a leaf at a node: stem, fraction of its length, side (+1 left), length, lobed.
type leafAt struct {
	stem  int
	at    float64
	side  float64
	len   float64
	lobed bool
}

var leaves = []leafAt{
	{0, 0.08, -1, 2.3, true}, {0, 0.20, 1, 2.2, false}, {0, 0.33, -1, 2.0, true}, {0, 0.47, 1, 1.9, true},
	{0, 0.60, -1, 1.8, false}, {0, 0.72, 1, 1.6, true}, {0, 0.84, -1, 1.4, false},
	{1, 0.15, 1, 2.1, true}, {1, 0.33, -1, 1.9, false}, {1, 0.52, 1, 1.8, true}, {1, 0.72, -1, 1.5, true},
	{2, 0.22, 1, 1.8, false}, {2, 0.46, -1, 1.7, true}, {2, 0.70, 1, 1.4, false},
}

// branchTo is a motif on a branch: stem, fraction where the branch leaves,
// the motif's centre (cm), the motif and its size.
type branchTo struct {
	stem  int
	at    float64
	x, y  float64
	motif string
	size  float64
}

var branches = []branchTo{
	{0, 0.90, 0.95, 27.9, "sprig", 1.6},
	{0, 0.95, 4.75, 24.9, "bud", 0.7},
	{0, 0.86, 4.85, 23.1, "flower", 1.0},
	{0, 0.78, 0.95, 22.4, "umbel", 1.3},
	{0, 0.70, 0.9, 19.3, "blossoms", 0.75},
	{0, 0.74, 5.35, 21.4, "blossoms", 0.65},
	{1, 0.86, 5.55, 16.6, "cyme", 1.9},
	{0, 0.55, 0.8, 16.0, "bud", 0.7},
	{2, 0.95, 0.75, 14.6, "cyme", 1.5},
	{0, 0.60, 5.25, 13.4, "blossoms", 0.8},
	{2, 0.55, 0.65, 11.4, "bud", 0.6},
	{1, 0.45, 5.35, 10.6, "umbel", 1.4},
	{2, 0.62, 0.75, 9.0, "bells", 0.9},
	{1, 0.28, 5.2, 6.6, "flower", 1.05},
	{2, 0.30, 0.7, 5.6, "sprig", 2.0},
	{0, 0.22, 4.7, 3.2, "cyme", 1.6},
	{1, 0.62, 5.6, 12.0, "tendril", 0.4},
	{0, 0.40, 1.0, 13.2, "tendril", 0.35},
	{0, 0.97, 3.9, 28.3, "cyme", 1.2},
	{0, 0.93, 5.25, 25.4, "blossoms", 0.6},
	{0, 0.82, 1.0, 24.7, "leaf", 1.4},
	{1, 0.80, 5.7, 19.9, "bud", 0.6},
	{1, 0.64, 5.05, 14.9, "leaf", 1.4},
	{1, 0.38, 5.35, 8.8, "cyme", 1.4},
	{2, 0.50, 0.75, 7.4, "blossoms", 0.6},
	{0, 0.10, 0.85, 3.1, "leaf", 1.5},
	{1, 0.16, 5.6, 4.4, "bud", 0.6},
	{2, 0.85, 2.6, 11.5, "bud", 0.55},
}

// ghosts are pale flowers behind everything: centre (cm) and size.
var ghosts = []struct{ x, y, size float64 }{{3.4, 5.4, 1.5}, {2.7, 16.9, 1.25}}

// motif is a kind of thing a branch ends in: how it sits (its layer, how far
// its base is from its centre, how it is turned upright, whether it hangs)
// and how it is drawn.
type motif struct {
	layer   int
	upright float64
	off     func(s float64) float64
	hang    bool
	draw    func(c *canvas, r *rng, s float64)
}

var motifs = map[string]motif{
	"flower": {layer: lyBloom, off: func(float64) float64 { return 0 }, draw: (*canvas).flower},
	"lily":   {layer: lyBloom, upright: 0.4, off: func(s float64) float64 { return 0.15 * s }, draw: (*canvas).lily},
	"blossoms": {layer: lyBloom, upright: 0.5, off: func(s float64) float64 { return 0.6 * s },
		draw: (*canvas).blossoms},
	// florilegium's cymes and umbels (forget-me-nots, cow parsley) are
	// sprays of blossoms here, at the size the branch allows
	"cyme": {layer: lyAiry, upright: 0.6, off: func(s float64) float64 { return 0.5 * s },
		draw: func(c *canvas, r *rng, s float64) { c.blossoms(r, 0.55*s) }},
	"umbel": {layer: lyAiry, upright: 1.0, off: func(s float64) float64 { return 0.6 * s },
		draw: func(c *canvas, r *rng, s float64) { c.blossoms(r, 0.6*s) }},
	"sprig": {layer: lyAiry, upright: 0.8, off: func(s float64) float64 { return 0.5 * s }, draw: (*canvas).sprig},
	"leaf": {layer: lyLeaf, upright: 0.2, off: func(s float64) float64 { return 0.5 * s },
		draw: func(c *canvas, r *rng, s float64) {
			c.scale(s, s)
			spec := leafSpec{w: r.rangef(0.22, 0.3)}
			if r.chance(0.6) {
				spec.lobed, spec.depth = true, r.rangef(0.4, 0.8)
			}
			c.leaf(r, spec)
		}},
	"bud": {layer: lyBloom, upright: 0.5, off: func(s float64) float64 { return 0.5 * s }, draw: (*canvas).bud},
	// bells hang: a pair of buds pointing down
	"bells": {layer: lyBloom, hang: true, off: func(float64) float64 { return 0 },
		draw: func(c *canvas, r *rng, s float64) {
			c.rotate(180)
			c.bud(r, 0.8*s)
			c.stalk(pt{0, 0}, pt{-0.15 * s, -0.25 * s}, pt{-0.4 * s, -0.25 * s}, pt{-0.5 * s, -0.1 * s})
			c.translate(-0.5*s, -0.1*s)
			c.bud(r, 0.6*s)
		}},
	"tendril": {layer: lyAiry, off: func(s float64) float64 { return s },
		draw: func(c *canvas, r *rng, s float64) { c.rotate(90); c.tendril(r, s) }},
}

// at is the point along a polyline at fraction f of its length, with the unit tangent.
func at(pts []pt, f float64) (p, tangent pt) {
	p, tangent, _ = where(pts, f)
	return p, tangent
}

// where is at, and the fraction of the length the point is really at: the
// first of pts at or past f.
func where(pts []pt, f float64) (p, tangent pt, frac float64) {
	s, tot := arclen(pts)
	want := f * tot
	for i := 1; i < len(pts); i++ {
		if s[i] >= want {
			tx, ty := norm(pts[i].x-pts[i-1].x, pts[i].y-pts[i-1].y)
			return pts[i], pt{tx, ty}, s[i] / tot
		}
	}
	n := len(pts)
	tx, ty := norm(pts[n-1].x-pts[n-2].x, pts[n-1].y-pts[n-2].y)
	return pts[n-1], pt{tx, ty}, 1
}

// branchWidth is the base and tip width of a branch leaving st at the
// fraction f of its length: florilegium's 0.035 cm, or the stem's own
// width there where the stem has tapered below it, since a branch is never
// thicker than the stem it grows from (story 219); the tip in proportion.
func branchWidth(st stemSpec, f float64) (w0, w1 float64) {
	w0 = math.Min(0.035, lerp(st.w0, st.w1, f))
	return w0, w0 * 0.4
}

// Margin draws the ornament for seed: the same seed draws the same bytes.
func Margin(seed uint32) []byte { return margin(seed, nil) }

// margin is Margin, telling onStem of every stem as it is drawn.
func margin(seed uint32, onStem func(pts []pt, w0, w1 float64)) []byte {
	c := newCanvas(height)
	c.onStem = onStem
	r := newRNG(seed*7919 + 17)
	jit := r.fork()

	place := func(layer int, x, y, a float64, fn func()) {
		c.layer(layer)
		c.push()
		c.translate(x, y)
		c.rotate(a - 90)
		fn()
		c.pop()
	}

	// stems
	grown := make([][]pt, len(stems))
	for i, st := range stems {
		cp := make([]pt, len(st.pts))
		for k, p := range st.pts {
			if k > 0 {
				p = pt{p.x + jit.sym(0.12), p.y + jit.sym(0.12)}
			}
			cp[k] = p
		}
		grown[i] = catmull(cp, 5)
	}
	c.layer(lyStem)
	for i, stem := range slices.Backward(stems) {
		c.stem(grown[i], stem.w0, stem.w1)
	}
	// the scroll at the root
	var scroll []pt
	for i := 0; i <= 24; i++ {
		t := float64(i) / 24
		a := math.Pi*0.5 + t*1.4*2*math.Pi
		rr := 0.55 * math.Pow(1-0.85*t, 1.3)
		scroll = append(scroll, pt{root.x - 0.55 - rr*math.Cos(a), root.y + 0.05 + rr*math.Sin(a)})
	}
	c.stem(scroll, 0.06, 0.012)

	// terminal flowers
	for i, st := range stems {
		pts := grown[i]
		p, q := pts[len(pts)-1], pts[len(pts)-4]
		ax, ay := norm(p.x-q.x, p.y-q.y)
		m := motifs[st.tip]
		rr := r.fork()
		place(m.layer, p.x+ax*0.2, p.y+ay*0.2, st.tipAng, func() { m.draw(c, rr, st.tipSize) })
	}

	// ghosts behind everything
	for _, g := range ghosts {
		rr := r.fork()
		place(lyGhost, g.x, g.y, 90, func() {
			c.lift = 0.62
			c.flower(rr, g.size)
			c.lift = 0
		})
	}

	// leaves at the nodes
	for _, lf := range leaves {
		p, t := at(grown[lf.stem], lf.at)
		a := deg(t.x, t.y) + lf.side*jit.rangef(40, 55)
		l := lf.len * 1.12 * jit.rangef(0.92, 1.05)
		rr := r.fork()
		bend := lf.side * jit.rangef(0.08, 0.3)
		spec := leafSpec{w: 0.26, bend: bend}
		if lf.lobed {
			spec.lobed, spec.depth = true, jit.rangef(0.45, 0.75)
		}
		place(lyLeaf, p.x, p.y, a, func() {
			c.scale(l, l)
			c.leaf(rr, spec)
		})
	}

	// branches and their motifs
	for _, b := range branches {
		s, t, frac := where(grown[b.stem], b.at)
		px, py := b.x+jit.sym(0.1), b.y+jit.sym(0.1)
		m := motifs[b.motif]
		dx, dy := norm(px-s.x, py-s.y)
		ax, ay := norm(dx, dy+m.upright)
		o := pt{px - ax*m.off(b.size), py - ay*m.off(b.size)}
		axis := pt{ax, ay}
		if m.hang {
			o = pt{px - dx*0.2*b.size, py + 0.45*b.size}
			axis = pt{dx, -0.3}
		}
		bpts := branchPath(jit, s, t, o, axis)
		w0, w1 := branchWidth(stems[b.stem], frac)
		c.layer(lyStem)
		c.stem(bpts, w0, w1)
		if math.Hypot(o.x-s.x, o.y-s.y) > 1.0 {
			i := int(float64(len(bpts)) * 0.4)
			p, q := bpts[i], bpts[i+1]
			side := -1.0
			if jit.chance(0.5) {
				side = 1
			}
			a := deg(q.x-p.x, q.y-p.y) + side*jit.rangef(40, 60)
			ls := jit.rangef(0.45, 0.7)
			rr := r.fork()
			place(lyLeaf, p.x, p.y, a, func() {
				c.scale(ls, ls)
				c.leaflet(rr, 0)
			})
		}
		rr := r.fork()
		ang := deg(ax, ay)
		if m.hang {
			ang = 90
		}
		place(m.layer, o.x, o.y, ang, func() { m.draw(c, rr, b.size) })
	}

	return c.svg(width)
}
