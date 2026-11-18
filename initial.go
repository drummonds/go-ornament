package ornament

// A decorated initial (story 220), after florilegium's initial.lua (Kevin
// Raymond, MIT): a square tile holding a letter, its outline read from an
// OpenType font and painted like a petal; a vine from the lower left corner
// to the upper right that passes over and under the letter's strokes in
// turn, as in an interlaced manuscript initial; leaves where they fit, and
// small flowers in the largest gaps, often the letter's counters; a double
// frame. Left out of the port: the arch of tracery, and the sparkle in a
// second ink.
//
// The face is Latin Modern Roman 10 Bold (GUST e-foundry, the GUST Font
// License: font/GUST-FONT-LICENSE.txt), florilegium's default, embedded
// unchanged.

import (
	_ "embed"
	"math"
	"sort"
	"sync"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

//go:embed font/lmroman10-bold.otf
var faceFile []byte

var face = sync.OnceValue(func() *sfnt.Font {
	f, err := sfnt.Parse(faceFile)
	if err != nil {
		panic("ornament: the embedded face: " + err.Error())
	}
	return f
})

// A contour is one closed curve of a letter's outline: as path commands, and
// flattened to a polygon for the inside test.
type contour struct {
	ops  []outlineOp
	poly []pt
}

// outlineOp is a move ('m'), a line ('l') or a cubic ('c') to c, by a and b.
type outlineOp struct {
	op      byte
	a, b, c pt
}

// The letters are one size: every one is scaled as the M is, which is as
// wide as letterWidth of the tile, so the capitals stand the same height
// whatever their width. A letter is centred across the tile by its own
// outline and stands on a common baseline, the capitals' height centred up
// the tile, an accent rising above and a tail hanging below. One whose
// accents or tail would pass the frame is moved to stand inside it, at its
// size; one longer than the frame has no initial.
const (
	letterWidth = 0.7
	frameInset  = 0.07 // of the tile: the frame the letter stands inside
)

// seat is how far to move a span from lo to hi so that it lies between
// from and to, as little as will do; false when it is longer than that.
func seat(lo, hi, from, to float64) (shift float64, ok bool) {
	switch {
	case hi-lo > to-from:
		return 0, false
	case lo < from:
		return from - lo, true
	case hi > to:
		return to - hi, true
	}
	return 0, true
}

// em is the M's width and height in font units: the measure of every letter.
var em = sync.OnceValue(func() pt {
	_, x0, y0, x1, y1, ok := glyph('M')
	if !ok {
		panic("ornament: the embedded face has no M")
	}
	return pt{x1 - x0, y1 - y0}
})

// outline is the letter's contours at the letters' size on a tile of side
// s, y up. False when the face has no outline for the letter.
func outline(letter rune, s float64) ([]contour, bool) {
	cs, x0, y0, x1, y1, ok := glyph(letter)
	if !ok {
		return nil, false
	}
	k := letterWidth * s / em().x
	ox, oy := s/2-k*(x0+x1)/2, s/2-k*em().y/2
	m := frameInset * s
	dx, wide := seat(ox+k*x0, ox+k*x1, m, s-m)
	dy, tall := seat(oy+k*y0, oy+k*y1, m, s-m)
	if !wide || !tall {
		return nil, false
	}
	ox, oy = ox+dx, oy+dy
	fit := func(q pt) pt { return pt{ox + k*q.x, oy + k*q.y} }
	for i := range cs {
		for j, o := range cs[i].ops {
			cs[i].ops[j] = outlineOp{op: o.op, a: fit(o.a), b: fit(o.b), c: fit(o.c)}
		}
		for j, q := range cs[i].poly {
			cs[i].poly[j] = fit(q)
		}
	}
	return cs, true
}

// glyph is the letter's contours in font units, y up from the baseline,
// and their bounds. False when the face has no outline for the letter.
func glyph(letter rune) (cs []contour, x0, y0, x1, y1 float64, ok bool) {
	f := face()
	var buf sfnt.Buffer
	idx, err := f.GlyphIndex(&buf, letter)
	if err != nil || idx == 0 {
		return
	}
	segs, err := f.LoadGlyph(&buf, idx, fixed.I(int(f.UnitsPerEm())), nil)
	if err != nil || len(segs) == 0 {
		return
	}
	// font units, y up (sfnt gives y down)
	p := func(q fixed.Point26_6) pt { return pt{float64(q.X) / 64, -float64(q.Y) / 64} }
	var cur *contour
	var last pt
	for _, sg := range segs {
		switch sg.Op {
		case sfnt.SegmentOpMoveTo:
			cs = append(cs, contour{})
			cur = &cs[len(cs)-1]
			last = p(sg.Args[0])
			cur.ops = append(cur.ops, outlineOp{op: 'm', c: last})
			cur.poly = append(cur.poly, last)
		case sfnt.SegmentOpLineTo:
			if cur == nil {
				continue
			}
			last = p(sg.Args[0])
			cur.ops = append(cur.ops, outlineOp{op: 'l', c: last})
			cur.poly = append(cur.poly, last)
		case sfnt.SegmentOpQuadTo, sfnt.SegmentOpCubeTo:
			if cur == nil {
				continue
			}
			var a, b, c pt
			if sg.Op == sfnt.SegmentOpCubeTo {
				a, b, c = p(sg.Args[0]), p(sg.Args[1]), p(sg.Args[2])
			} else { // a quadratic as a cubic
				q := p(sg.Args[0])
				c = p(sg.Args[1])
				a = pt{last.x + 2.0/3*(q.x-last.x), last.y + 2.0/3*(q.y-last.y)}
				b = pt{c.x + 2.0/3*(q.x-c.x), c.y + 2.0/3*(q.y-c.y)}
			}
			cur.ops = append(cur.ops, outlineOp{op: 'c', a: a, b: b, c: c})
			f3 := bezier3(last, a, b, c)
			for i := 1; i <= 8; i++ {
				cur.poly = append(cur.poly, f3(float64(i)/8))
			}
			last = c
		}
	}

	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, c := range cs {
		for _, q := range c.poly {
			x0, y0, x1, y1 = math.Min(x0, q.x), math.Min(y0, q.y), math.Max(x1, q.x), math.Max(y1, q.y)
		}
	}
	if x1-x0 < 1 || y1-y0 < 1 {
		return nil, 0, 0, 0, 0, false
	}
	return cs, x0, y0, x1, y1, true
}

// A weaving is an initial laid out and not yet painted: the letter, the
// vine across it and where the vine passes over, and the leaves and flowers
// that found room.
type weaving struct {
	side   float64 // the tile's, cm
	inset  float64 // the frame's
	letter []contour
	vine   []pt
	w0, w1 float64 // the vine's width at its foot and its tip
	runs   []run
	leaves []vineLeaf
	blooms []bloom
	paint  *rng
}

// A run is a stretch of the vine that lies on the letter, from vine[from]
// to vine[to]: it passes over the letter or under it.
type run struct {
	from, to int
	over     bool
}

// A vineLeaf is a leaf on the vine: its foot, its heading in degrees, its
// length, the side it leans to, and the points along its midrib that were
// found clear of the letter.
type vineLeaf struct {
	at     pt
	angle  float64
	length float64
	side   float64
	rib    []pt
}

// A bloom is a flower in a gap: its centre and radius, the point of the vine
// its stalk comes from (nil when the vine is far), whether it is a
// blossom or a floret, round or a star, and whether its eye and stamens
// are in the second ink.
type bloom struct {
	at      pt
	r       float64
	stalk   *pt
	blossom bool
	star    bool
	copper  bool
}

// inside reports whether p is on the letter, by the even-odd rule.
func (v *weaving) inside(p pt) bool {
	in := false
	for _, c := range v.letter {
		n := len(c.poly)
		j := n - 1
		for i := 0; i < n; i++ {
			a, b := c.poly[i], c.poly[j]
			if (a.y > p.y) != (b.y > p.y) && p.x < (b.x-a.x)*(p.y-a.y)/(b.y-a.y)+a.x {
				in = !in
			}
			j = i
		}
	}
	return in
}

// width is the vine's at its i-th point.
func (v *weaving) width(i int) float64 {
	return lerp(v.w0, v.w1, float64(i)/float64(len(v.vine)-1))
}

// weave lays out the initial of letter for seed: nil when the face has no
// outline for it.
func weave(letter rune, seed uint32) *weaving {
	const S = tileSide
	m := frameInset * S
	cs, ok := outline(letter, S)
	if !ok {
		return nil
	}
	r := newRNG(seed*2654435761 + uint32(letter)*40503 + 1)
	v := &weaving{side: S, inset: m, letter: cs, w0: 0.026 * S, w1: 0.01 * S}

	// free space: a grid of the distance to the letter and the frame
	const N = 36
	cell := S / N
	var blocked, free []pt
	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			p := pt{(float64(i) + 0.5) * cell, (float64(j) + 0.5) * cell}
			if v.inside(p) {
				blocked = append(blocked, p)
			} else {
				free = append(free, p)
			}
		}
	}
	clearance := func(p pt) float64 {
		d := math.Min(math.Min(p.x-m, S-m-p.x), math.Min(p.y-m, S-m-p.y))
		for _, b := range blocked {
			d = math.Min(d, math.Hypot(p.x-b.x, p.y-b.y)-cell*0.7)
		}
		return d
	}

	// the vine: from the lower left corner up across the letter to the upper right
	f := fbm1(r, 2)
	ctrl := []pt{
		{m * 1.2, m * 1.2},
		{S * r.rangef(0.14, 0.22), S * r.rangef(0.3, 0.4)},
		{S * r.rangef(0.32, 0.42), S * r.rangef(0.5, 0.58)},
		{S * r.rangef(0.58, 0.68), S * r.rangef(0.42, 0.52)},
		{S * r.rangef(0.74, 0.82), S * r.rangef(0.62, 0.72)},
		{S - m*2.7, S - m*2.9},
	}
	v.vine = catmull(ctrl, 14)
	n := len(v.vine)
	for i := range v.vine {
		v.vine[i].y += 0.03 * S * f(float64(i)/float64(n-1)*6)
	}

	// where it crosses the letter it goes over and under in turn
	over := r.chance(0.5)
	open := false
	for i, p := range v.vine {
		if !v.inside(p) {
			open = false
			continue
		}
		if !open {
			v.runs = append(v.runs, run{from: i, to: i, over: over})
			over = !over
			open = true
		}
		v.runs[len(v.runs)-1].to = i
	}

	// leaves along the vine where they fit, alternating sides
	s, next, side := 0.0, S*r.rangef(0.08, 0.14), 1.0
	for i := 1; i < n-3; i++ {
		s += math.Hypot(v.vine[i].x-v.vine[i-1].x, v.vine[i].y-v.vine[i-1].y)
		if s < next {
			continue
		}
		next += S * r.rangef(0.11, 0.16)
		side = -side
		at := v.vine[i]
		a := deg(v.vine[i+1].x-v.vine[i-1].x, v.vine[i+1].y-v.vine[i-1].y) + side*r.rangef(40, 60)
		l := S * r.rangef(0.16, 0.22)
		rib := []pt{at}
		fits := !v.inside(at)
		for _, u := range []float64{0.35, 0.65, 0.95} {
			p := pt{at.x + l*u*math.Cos(a*rad), at.y + l*u*math.Sin(a*rad)}
			rib = append(rib, p)
			if v.inside(p) || clearance(p) < 0.03*S {
				fits = false
			}
		}
		if fits {
			v.leaves = append(v.leaves, vineLeaf{at: at, angle: a, length: l, side: side, rib: rib})
		}
	}

	// flowers in the largest gaps, each on a stalk from the vine if it is near
	type spot struct {
		at pt
		cl float64
	}
	var spots []spot
	for _, p := range free {
		if cl := clearance(p); cl > 0.06*S {
			spots = append(spots, spot{p, cl})
		}
	}
	sort.SliceStable(spots, func(i, j int) bool { return spots[i].cl > spots[j].cl })
	for _, sp := range spots {
		if len(v.blooms) >= 4 {
			break
		}
		far := true
		for _, b := range v.blooms {
			if math.Hypot(sp.at.x-b.at.x, sp.at.y-b.at.y) < b.r+sp.cl+0.04*S {
				far = false
			}
		}
		if !far {
			continue
		}
		b := bloom{at: sp.at, r: math.Min(sp.cl*0.85, 0.12*S)}
		best := math.Inf(1)
		var from pt
		for _, p := range v.vine {
			if d := math.Hypot(p.x-sp.at.x, p.y-sp.at.y); d < best {
				best, from = d, p
			}
		}
		if best < 0.3*S {
			b.stalk = &from
		}
		b.blossom = b.r > 0.07*S && len(v.blooms) < 2
		b.star = r.chance(0.5)
		b.copper = r.chance(0.5)
		v.blooms = append(v.blooms, b)
	}

	v.paint = r.fork()
	return v
}

// trace puts the letter's outline on the canvas as the current path.
func (c *canvas) trace(cs []contour) {
	for _, ct := range cs {
		for _, o := range ct.ops {
			switch o.op {
			case 'm':
				c.moveTo(o.c)
			case 'l':
				c.lineTo(o.c)
			default:
				c.curveTo(o.a, o.b, o.c)
			}
		}
		c.closePath()
	}
}

// florilegium's stroke widths are absolute, in big points, set for an
// initial some two centimetres square; the tile is twice that. The canvas's
// strokes come out ten times their width, which the flora is tuned around;
// the initial's lines are florilegium's own, so a tenth is asked for.
const (
	initialPen = tileSide / 2.0 / 10
	trueBP     = bpPerCM / 10 // a width in cm, as the canvas's stroke wants it
)

// strand paints a stretch of the vine: a tapered ribbon in the ink at its
// darkest, a shade deeper than the flora's stems, so that it reads against
// the letter where it passes over with nothing parting them.
func (c *canvas) strand(pts []pt, w0, w1 float64) {
	c.smooth(ribbon(pts, func(t float64) float64 { return lerp(w0, w1, t) }), true, 1)
	c.fill(1)
}

// draw paints the weaving, in two inks.
func (v *weaving) draw() *canvas {
	S, m, r := v.side, v.inset, v.paint
	c := newCanvas(S)
	n := len(v.vine)

	// the ground: a pale glaze and a double frame
	c.layer(lyGhost)
	e := 0.012 * S
	c.poly([]pt{{e, e}, {S - e, e}, {S - e, S - e}, {e, S - e}}, true)
	square := c.define()
	c.clipShape(square)
	c.flood(c.tone(0.975), 0, 0, S, S)
	c.mottle(r, 0, 0, S, S, 6, S*0.2, 0.93, 1.0, 0)
	c.unclip()
	c.strokeShape(square, 0.8*initialPen, c.tone(0.1))
	c.poly([]pt{{m * 0.5, m * 0.5}, {S - m*0.5, m * 0.5}, {S - m*0.5, S - m*0.5}, {m * 0.5, S - m*0.5}}, true)
	c.stroke(0.3*initialPen, c.tone(0.15)*0.8)

	// the vine, whole, under the letter
	c.layer(lyStem)
	c.strand(v.vine, v.w0, v.w1)

	// the letter: the vine under it put out, then wash, granulation, light
	// lifted out and pooled edges
	c.layer(lyLeaf)
	c.trace(v.letter)
	letter := c.define()
	c.liftShape(letter, 1)
	t0 := r.rangef(0.22, 0.28) // a shade paler than florilegium's, so the vine reads on it
	c.fillShape(letter, c.tone(t0))
	c.clipShape(letter)
	c.mottle(r, 0, 0, S, S, 22, S*0.06, t0-0.12, t0+0.2, 20)
	for k := 1; k <= 9; k++ {
		x := S*(0.15+0.7*(float64(k)-0.5)/9) + r.sym(0.02*S)
		y0, y1 := S*r.rangef(0.1, 0.25), S*r.rangef(0.72, 0.9)
		end := pt{x + r.sym(0.03*S), y1}
		op := r.rangef(0.25, 0.45)
		c.streak3(pt{x, y0}, pt{x + 0.02*S, lerp(y0, y1, 0.35)}, pt{x - 0.02*S, lerp(y0, y1, 0.7)}, end,
			0.018*S, 0.003*S, func() { c.lift_(op) })
	}
	c.strokeShape(letter, 0.07*S*trueBP, c.tone(0.04)*0.45)
	c.unclip()
	c.strokeShape(letter, 0.35*initialPen, c.tone(0.04)*0.7)

	// the strands that pass over: drawn again on top of the letter, inside
	// its outline only. florilegium parts them from it with a halo of paper;
	// here the vine is darker than the letter and needs none.
	c.layer(lyAiry)
	for _, rn := range v.runs {
		if !rn.over {
			continue
		}
		a, b := max(0, rn.from-2), min(n-1, rn.to+2)
		seg := v.vine[a : b+1]
		c.clipShape(letter)
		c.strand(seg, v.width(a), v.width(b))
		c.unclip()
	}

	// the leaves
	for _, lf := range v.leaves {
		rr := r.fork()
		c.push()
		c.translate(lf.at.x, lf.at.y)
		c.rotate(lf.angle - 90)
		c.scale(lf.length, lf.length)
		c.leaflet(rr, -lf.side*0.2)
		c.pop()
	}

	// a bud at the vine's tip
	c.layer(lyBloom)
	tip, before := v.vine[n-1], v.vine[n-4]
	c.push()
	c.translate(tip.x, tip.y)
	c.rotate(deg(tip.x-before.x, tip.y-before.y) - 90)
	c.bud(r.fork(), 0.11*S)
	c.pop()

	// the flowers, each on a hairline from the vine
	for _, b := range v.blooms {
		if b.stalk != nil {
			from := *b.stalk
			c.layer(lyStem)
			c.moveTo(from)
			c.curveTo(pt{lerp(from.x, b.at.x, 0.3), lerp(from.y, b.at.y, 0.1) + 0.03*S},
				pt{lerp(from.x, b.at.x, 0.7), b.at.y - 0.02*S}, b.at)
			c.stroke(0.35*initialPen, c.tone(0.12))
			c.layer(lyBloom)
		}
		rr := r.fork()
		c.push()
		c.translate(b.at.x, b.at.y)
		c.second = b.copper
		if b.blossom {
			c.blossom(rr, b.r)
		} else {
			c.floret(rr, b.r*0.8, b.star)
		}
		c.second = false
		c.pop()
	}
	return c
}

// Initial draws the decorated initial of letter for seed, a tile the size
// of Tile's, in two inks: ink is the drawing and second the flowers' eyes
// and stamens, each a mask for the page to colour, the second lifted out
// of the first so they do not mix. The same letter and seed draw the same
// bytes. False when the face has no outline for the letter.
func Initial(letter rune, seed uint32) (ink, second []byte, ok bool) {
	v := weave(letter, seed)
	if v == nil {
		return nil, nil, false
	}
	c := v.draw()
	return c.svg(v.side), c.svgSecond(v.side), true
}
