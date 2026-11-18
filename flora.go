package ornament

// The primitives, after florilegium's flora.lua (Kevin Raymond, MIT). Each
// draws in its own local frame (centimetres, base or centre at the origin,
// pointing along +y) under the canvas's transform, from an rng, so no two
// are alike. Painting is layered like a watercolour: a flat wash, darker
// blotches over it, pooling at the edges, pale streaks lifted out, a few
// fine lines on top.

import "math"

// ---------------------------------------------------------------- washes

func (c *canvas) speck(x, y, r, a float64) {
	co, s := math.Cos(a), math.Sin(a)
	c.poly([]pt{{x + r*co, y + r*s}, {x - 0.6*r*s, y + 0.6*r*co}, {x - r*co, y - r*s}, {x + 0.6*r*s, y - 0.6*r*co}}, true)
}

// mottle granulates the wash inside the current clip: n darker and lighter
// blotches of about size over a box, then fine specks.
func (c *canvas) mottle(r *rng, x0, y0, x1, y1 float64, n int, size, dark, light float64, specks int) {
	for i := 0; i < n; i++ {
		x, y := r.rangef(x0, x1), r.rangef(y0, y1)
		rr := size * r.rangef(0.5, 1.4)
		c.smooth(blob(r, x, y, rr, rr*r.rangef(0.5, 1), 0.35, 7), true, 1)
		if r.chance(0.6) {
			c.fill(c.tone(dark+r.sym(0.06)) * r.rangef(0.10, 0.22))
		} else {
			c.lift_(c.tone(light+r.sym(0.06)) * r.rangef(0.06, 0.13))
		}
	}
	if specks > 0 && !c.ghost() {
		for i := 0; i < specks; i++ {
			c.speck(r.rangef(x0, x1), r.rangef(y0, y1), size*r.rangef(0.03, 0.08), r.rangef(0, math.Pi))
		}
		c.fill(c.tone(dark-0.08) * r.rangef(0.3, 0.5))
	}
}

// streak is a tapered ribbon along f, w0 wide at the start and w1 at the end,
// painted by paint.
func (c *canvas) streak(f func(float64) pt, n int, w0, w1 float64, paint func()) {
	pts := sample(f, n)
	c.smooth(ribbon(pts, func(u float64) float64 {
		w := lerp(w0, w1, u)
		if u < 0.12 {
			w *= 0.4 + 5*u
		}
		return w
	}), true, 1)
	paint()
}

// streak3 is the same along one cubic Bézier, much cheaper.
func (c *canvas) streak3(p0, p1, p2, p3 pt, w0, w1 float64, paint func()) {
	c.taper(p0, p1, p2, p3, w0, w1)
	paint()
}

func roundHalf(w float64) func(float64) float64 {
	return func(v float64) float64 {
		const m = 0.62
		if v < m {
			return w * (0.16 + 0.84*math.Pow(math.Sin(math.Pi/2*v/m), 1.3))
		}
		q := (v - m) / (1 - m)
		return w * math.Sqrt(math.Max(0, 1-q*q))
	}
}

// ---------------------------------------------------------------- petals and flowers

// petalSpec is what a flower asks of a petal; zero means sample it.
type petalSpec struct {
	w, tone float64
	pointed bool // lanceolate, for lilies; else obovate with a narrow claw and a wavy margin
	noHeart bool
}

// petal is one petal, base at the origin, pointing +y, length 1.
func (c *canvas) petal(r *rng, o petalSpec) []pt {
	w := o.w
	if w == 0 {
		if o.pointed {
			w = r.rangef(0.15, 0.2)
		} else {
			w = r.rangef(0.40, 0.48)
		}
	}
	bend := r.sym(0.08)
	t0 := o.tone
	if t0 == 0 {
		t0 = r.rangef(0.34, 0.42)
	}
	u := c.unit()
	fine := u > 0.45 && !c.ghost()
	wave := fbm1(r, 3)
	notch := 0.0
	if !o.pointed && r.chance(0.4) {
		notch = r.rangef(0.03, 0.06)
	}
	spine := func(v float64) pt { return pt{bend * v * v, v} }
	var half func(float64) float64
	if o.pointed {
		half = func(v float64) float64 {
			return w * 2 * math.Pow(math.Sin(math.Pi*math.Pow(v, 0.8)), 0.85) * (1 - 0.3*v)
		}
	} else {
		half = roundHalf(w)
	}
	edge := func(v float64, side int) float64 {
		amp, ph := 0.03, 40.0
		if o.pointed {
			amp = 0.012
		}
		if side > 0 {
			ph = 0
		}
		e := amp * wave(v*6+ph) * v
		if notch > 0 && v > 0.9 {
			e -= notch * (v - 0.9) * 10 * (1 - (v-0.9)*10)
		}
		return e
	}
	n := 16
	if u > 0.5 {
		n = 20
	}
	outline, _, _ := blade(spine, n, half, half, edge)
	c.smooth(outline, true, 1)
	shape := c.define()
	c.clipShape(shape)
	c.flood(c.tone(t0), -1, -0.1, 1, 1.2)
	if !o.noHeart { // the heart of the flower is pale
		for k := 1; k <= 4; k++ {
			c.smooth(blob(r, 0, 0, w*(0.25+0.2*float64(k)), 0.06+0.13*float64(k), 0.28, 9), true, 1)
			c.lift_(0.1)
		}
	}
	size, nb, ns := 0.12, 3, 0
	if o.pointed {
		size = 0.06
	}
	if fine {
		nb, ns = 5, 5
	}
	c.mottle(r, -w*1.2, 0.12, w*1.2, 1.05, nb, size, t0-0.2, t0+0.2, ns)
	// darker brush strokes running out from the base, between the streaks
	if fine {
		for i, k := 0, r.int(3, 4); i < k; i++ {
			f := r.sym(0.95)
			v0, v1 := r.rangef(0.15, 0.4), r.rangef(0.7, 1.0)
			x0, x1 := f*half(v0)*0.8+bend*v0*v0, f*half(v1)*0.9+bend*v1*v1
			op := c.tone(t0-0.25) * r.rangef(0.12, 0.25)
			c.streak3(pt{x0, v0}, pt{x0 + (x1-x0)*0.3, lerp(v0, v1, 0.35)}, pt{x1 * 0.95, lerp(v0, v1, 0.7)}, pt{x1, v1},
				r.rangef(0.03, 0.07), 0.005, func() { c.fill(op) })
		}
	}
	// pooling: the outline restroked wide and soft, only its inner half shows
	pool := 0.3
	if c.ghost() {
		pool = 0.15
	}
	c.strokeShape(shape, 1.6*u, c.tone(0.08)*pool)
	// pale streaks lifted out, fanning from the base
	ns = r.int(5, 7)
	if o.pointed {
		ns = r.int(3, 5)
	}
	for k := 1; k <= ns; k++ {
		f := (float64(k)-0.5)/float64(ns)*2 - 1 + r.sym(0.05)
		l := r.rangef(0.35, 0.8)
		scale := 1.0
		if o.pointed {
			l, scale = r.rangef(0.4, 0.85), 0.6
		}
		l *= 1 - 0.35*f*f
		if o.pointed && k == (ns+1)/2 {
			f, l = 0, r.rangef(0.8, 0.92)
		}
		x1 := f*half(l)*0.85 + bend*l*l
		mx := f*half(l*0.5)*0.6 + r.sym(0.02) + bend*l*l*0.3
		op := r.rangef(0.55, 0.9)
		c.streak3(pt{f * 0.03, 0}, pt{mx * 0.5, l * 0.3}, pt{mx, l * 0.6}, pt{x1, l},
			scale*r.rangef(0.022, 0.045), 0.002, func() { c.lift_(op) })
	}
	// a few fine dark veins, following the petal
	if fine {
		for i, k := 0, r.int(2, 4); i < k; i++ {
			f := r.sym(0.85)
			v0, v1 := r.rangef(0.2, 0.35), r.rangef(0.75, 0.95)
			x0, x1 := f*half(v0)*0.7+bend*v0*v0, f*half(v1)*0.9+bend*v1*v1
			c.smooth(sample(bezier3(pt{x0, v0}, pt{x0 + (x1-x0)*0.2, lerp(v0, v1, 0.4)}, pt{x1 * 0.97, lerp(v0, v1, 0.75)}, pt{x1, v1}), 5), false, 1)
			c.stroke(0.15, c.tone(0.1)*r.rangef(0.18, 0.32))
		}
	}
	c.unclip()
	return outline
}

// heart is the pale star-shaped heart of a flower with np petals, the stamens
// and the eye, at the origin; rr is the radius scale.
func (c *canvas) heart(r *rng, np int, rr float64) {
	for k := 1; k <= np; k++ {
		a := (float64(k)-0.5)*360/float64(np) + r.sym(8)
		c.push()
		c.rotate(a)
		c.streak3(pt{0, 0}, pt{0.01, 0.1 * rr}, pt{-0.01, 0.2 * rr}, pt{0, r.rangef(0.24, 0.36) * rr},
			0.06*rr, 0.004*rr, func() { c.lift_(0.85) })
		c.pop()
	}
	c.circle(0, 0, 0.13*rr)
	c.lift_(0.9)
	if !c.ghost() {
		for i := 0; i < 8; i++ {
			a, d := r.rangef(0, 2*math.Pi), r.rangef(0.05, 0.12)*rr
			c.moveTo(pt{0, 0})
			c.lineTo(pt{d * math.Cos(a), d * math.Sin(a)})
			c.stroke(0.2, c.tone(0.1)*0.7)
			c.circle(d*math.Cos(a), d*math.Sin(a), 0.008*rr)
			c.fill(c.tone(0.05) * 0.9)
		}
	}
	c.circle(0, 0, 0.042*rr)
	c.fill(c.tone(0.05))
}

// flower is five broad petals seen from the front; s is the petal length.
func (c *canvas) flower(r *rng, s float64) {
	c.push()
	c.scale(s, s)
	c.rotate(r.rangef(0, 72))
	const np = 5
	t0 := r.rangef(0.3, 0.46)
	if r.chance(0.25) {
		t0 = r.rangef(0.2, 0.28)
	}
	for k := 0; k < np; k++ {
		c.push()
		c.rotate(float64(k)*360/np + r.sym(6))
		sc := r.rangef(0.9, 1.06)
		c.scale(sc, sc)
		c.translate(0, 0.04)
		c.petal(r, petalSpec{tone: t0 + r.sym(0.04)})
		c.pop()
	}
	c.heart(r, np, 1)
	c.pop()
}

// blossom is a small flower with round petals seen from the front, a violet
// or a forget-me-not; rr is its radius. Fewer layers than the large flower.
func (c *canvas) blossom(r *rng, rr float64) {
	c.push()
	c.scale(rr, rr)
	c.rotate(r.rangef(0, 72))
	t0 := r.rangef(0.30, 0.45)
	for k := 0; k < 5; k++ {
		c.push()
		c.rotate(float64(k)*72 + r.sym(8))
		sc := r.rangef(0.9, 1.08)
		c.scale(sc, sc)
		hw := roundHalf(r.rangef(0.36, 0.44))
		outline, _, _ := blade(func(v float64) pt { return pt{0, v} }, 12, hw, hw, nil)
		c.smooth(outline, true, 1)
		shape := c.define()
		c.fillShape(shape, c.tone(t0+r.sym(0.05)))
		c.clipShape(shape)
		c.smooth(blob(r, r.sym(0.2), r.rangef(0.5, 0.9), 0.35, 0.3, 0.3, 8), true, 1)
		c.fill(c.tone(t0-0.2) * 0.3)
		c.streak3(pt{0, 0}, pt{0.02, 0.2}, pt{-0.02, 0.4}, pt{r.sym(0.05), 0.55}, 0.12, 0.01, func() { c.lift_(0.7) })
		c.strokeShape(shape, 1.2*c.unit(), c.tone(0.08)*0.25)
		c.unclip()
		c.pop()
	}
	c.circle(0, 0, 0.22)
	c.lift_(0.85)
	if c.second { // stamens round the eye, a dash of the second ink
		ph := r.rangef(0, 72)
		for k := 0; k < 5; k++ {
			a := (ph + float64(k)*72) * rad
			c.circle(0.15*math.Cos(a), 0.15*math.Sin(a), 0.035)
		}
		c.eye(1)
	}
	c.circle(0, 0, 0.09)
	c.eye(c.tone(0.08))
	c.pop()
}

// floret is a flower a few millimetres across: five petals, round (a
// forget-me-not) or pointed (a star), one fill and a dark eye; rr is its
// radius.
func (c *canvas) floret(r *rng, rr float64, star bool) {
	ph := r.rangef(0, 2*math.Pi)
	for k := 0; k < 5; k++ {
		a := ph + float64(k)*2*math.Pi/5 + r.sym(0.15)
		co, s := math.Cos(a), math.Sin(a)
		l := rr * r.rangef(0.85, 1.1)
		var pts []pt
		tension := 1.0
		if star {
			w := 0.26
			pts = []pt{{0, 0}, {0.45 * l, w * l * 0.6}, {l, 0}, {0.45 * l, -w * l * 0.6}}
			tension = 0.5
		} else {
			w := 0.42
			pts = []pt{{0, 0}, {0.3 * l, w * l}, {0.85 * l, w * l * 0.8}, {l, 0}, {0.85 * l, -w * l * 0.8}, {0.3 * l, -w * l}}
		}
		for i, p := range pts {
			pts[i] = pt{p.x*co - p.y*s, p.x*s + p.y*co}
		}
		c.smooth(pts, true, tension)
	}
	c.fill(c.tone(r.rangef(0.22, 0.42)))
	if rr > 0.05 && !c.ghost() {
		c.circle(0, 0, 0.35*rr)
		c.lift_(0.75)
	}
	c.circle(0, 0, 0.16*rr)
	c.eye(c.tone(0.05))
}

// lily is a star of six pointed, recurved petals seen at a tilt, squashed
// along y so the petals behind are short and the ones in front long; s is
// the petal length.
func (c *canvas) lily(r *rng, s float64) {
	c.push()
	c.scale(s, s)
	t0 := r.rangef(0.3, 0.42)
	for k := 0; k < 6; k++ {
		a := float64(k)*60 + 30 + r.sym(5)
		behind := math.Cos(a*rad) > 0 // pointing up the page (local +y after the 90° turn)
		c.push()
		c.rotate(a - 90)
		l := 1.0
		tone := t0 - 0.06
		if behind {
			l, tone = 0.7, t0-0.14
		}
		c.scale(l, l*0.9)
		c.petal(r, petalSpec{pointed: true, tone: tone, noHeart: true})
		c.pop()
	}
	for i := 0; i < 6; i++ {
		a := r.rangef(0, 2*math.Pi)
		d := r.rangef(0.35, 0.5)
		c.moveTo(pt{0, 0})
		c.curveTo(pt{0, d * 0.4}, pt{d * math.Cos(a) * 0.5, d * 0.6}, pt{d * math.Cos(a), d * 0.7 * math.Sin(a)})
		c.stroke(0.25, c.tone(0.1)*0.8)
		c.circle(d*math.Cos(a), d*0.7*math.Sin(a), 0.03)
		c.fill(c.tone(0.05) * 0.9)
	}
	c.pop()
}

// bud is a closed bud, base at the origin; s is its length.
func (c *canvas) bud(r *rng, s float64) {
	c.push()
	c.scale(s, s)
	bend := r.sym(0.1)
	half := func(v float64) float64 { return 0.3 * math.Pow(math.Sin(math.Pi*math.Pow(v, 0.6)), 0.8) }
	outline, _, _ := blade(func(v float64) pt { return pt{bend * v * v, v} }, 18, half, half, nil)
	t0 := r.rangef(0.3, 0.42)
	c.smooth(outline, true, 1)
	shape := c.define()
	c.fillShape(shape, c.tone(t0))
	c.clipShape(shape)
	c.mottle(r, -0.3, 0, 0.3, 1, 4, 0.1, t0-0.2, t0+0.2, 0)
	c.streak3(pt{-0.08, 0.05}, pt{-0.1, 0.35}, pt{-0.05, 0.65}, pt{bend * 0.8, 0.95}, 0.06, 0.005, func() { c.lift_(0.7) })
	c.strokeShape(shape, 1.4*c.unit(), c.tone(0.06)*0.3)
	c.unclip()
	// the calyx: three sepals at the base
	for k := -1; k <= 1; k++ {
		a := float64(k)*24 + r.sym(6)
		sy := 0.32
		if k == 0 {
			sy = 0.22
		}
		c.push()
		c.translate(float64(k)*0.05, -0.02)
		c.rotate(a)
		c.scale(0.06, sy)
		sh := func(v float64) float64 { return math.Sin(math.Pi * math.Pow(v, 0.6)) }
		sep, _, _ := blade(func(v float64) pt { return pt{-float64(k) * 0.4 * v * v, v} }, 8, sh, sh, nil)
		c.smooth(sep, true, 1)
		c.pop()
	}
	c.fill(c.tone(0.14) * 0.9)
	c.pop()
}

// ---------------------------------------------------------------- leaves

// leafSpec is what a node asks of its leaf; zero means sample it, and depth
// 0 with lobed false is an entire leaf.
type leafSpec struct {
	w, bend, depth float64
	lobed          bool
}

// leaf is a leaf, base at the origin, pointing +y, length 1: entire with a
// toothed margin, or lobed, with a darker half and pale veins.
func (c *canvas) leaf(r *rng, o leafSpec) {
	w := o.w
	if w == 0 {
		w = r.rangef(0.20, 0.27)
	}
	bend := o.bend
	if bend == 0 {
		bend = r.sym(0.25)
	}
	lobes := r.int(3, 5)
	depth := o.depth
	if o.lobed && depth == 0 {
		depth = r.rangef(0.3, 0.7)
	}
	t0 := r.rangef(0.26, 0.38)
	u := c.unit()
	fine := u > 0.6 && !c.ghost()
	spine := func(v float64) pt { return pt{bend*v*v - 0.3*bend*v, v} }
	tangent := func(v float64) (float64, float64) {
		a, b := spine(math.Max(0, v-0.01)), spine(math.Min(1, v+0.01))
		return norm(b.x-a.x, b.y-a.y)
	}
	envelope := func(v float64) float64 { return w * 2.3 * math.Pow(v, 0.55) * math.Pow(1-v, 0.95) }
	teeth := func(v float64) float64 { return 0.006 * (1 - math.Abs(2*math.Mod(v*9, 1)-1)) }
	type vein struct{ x0, y0, mx, my, ex, ey float64 }
	var veins []vein
	bodyw := 1.0
	if depth > 0 {
		bodyw = 1 - 0.75*depth
	}
	hb := func(v float64) float64 { return envelope(v) * bodyw }
	n := 16
	if u > 0.6 {
		n = 18
	}
	outline, _, _ := blade(spine, n, hb, hb, func(v float64, _ int) float64 {
		if depth > 0 {
			return 0
		}
		return teeth(v * 3)
	})
	shapes := [][]pt{outline}
	if depth > 0 {
		for side := -1.0; side <= 1; side += 2 {
			for k := 1; k <= lobes; k++ {
				off := 0.75
				if side > 0 {
					off = 0.25
				}
				v := 0.1 + 0.72*(float64(k)-off)/float64(lobes)
				p0 := spine(v)
				tx, ty := tangent(v)
				reach := envelope(math.Min(0.95, v+0.08)) * r.rangef(0.95, 1.15)
				ang := r.rangef(38, 58) * rad
				co, sn := math.Cos(ang), math.Sin(ang)*side
				dx, dy := tx*co-ty*sn, tx*sn+ty*co
				l := reach / math.Sin(ang) * 0.95
				lb := r.sym(0.25) - side*0.15
				ls := func(t float64) pt {
					return pt{p0.x + dx*l*t - dy*lb*l*t*t, p0.y + dy*l*t + dx*lb*l*t*t}
				}
				lwk := l * r.rangef(0.26, 0.3)
				lw := func(t float64) float64 { return lwk * math.Pow(math.Sin(math.Pi*math.Pow(t, 0.62)), 0.75) }
				kk := float64(k)
				lobe, _, _ := blade(ls, 7, lw, lw, func(t float64, _ int) float64 {
					if t > 0.2 {
						return teeth(t*1.4+kk) * l * 4
					}
					return 0
				})
				shapes = append(shapes, lobe)
				m, e := ls(0.45), ls(0.92)
				veins = append(veins, vein{p0.x, p0.y, m.x, m.y, e.x, e.y})
			}
		}
	}
	for _, sh := range shapes {
		c.smooth(sh, true, 0.8)
	}
	shape := c.define()
	c.fillShape(shape, c.tone(t0))
	c.clipShape(shape)
	// the darker half
	sd := -1.0
	if r.chance(0.5) {
		sd = 1
	}
	var hp []pt
	for i := 0; i <= 30; i++ {
		hp = append(hp, spine(float64(i)/30))
	}
	hp = append(hp, pt{sd * 2, 1}, pt{sd * 2, 0})
	c.poly(hp, true)
	c.fill(c.tone(0.12) * 0.28)
	nb, ns := 3, 0
	if fine {
		nb, ns = 5, 5
	}
	c.mottle(r, -w*2.5, 0, w*2.5, 1, nb, 0.11, t0-0.2, t0+0.22, ns)
	c.strokeShape(shape, 1.3*u, c.tone(0.06)*0.22)
	// midrib and veins, pale
	c.streak(spine, 10, 0.03, 0.003, func() { c.lift_(0.78) })
	for _, vn := range veins {
		op := r.rangef(0.5, 0.75)
		c.streak3(pt{vn.x0, vn.y0}, pt{vn.mx, vn.my}, pt{vn.mx + (vn.ex-vn.mx)*0.5, vn.my + (vn.ey-vn.my)*0.5}, pt{vn.ex, vn.ey},
			0.017, 0.002, func() { c.lift_(op) })
	}
	if len(veins) == 0 {
		for k := 1; k <= 7; k++ {
			v := (float64(k) - 0.3) / 8 * 0.9
			sg := -1.0
			if k%2 == 0 {
				sg = 1
			}
			p0 := spine(v)
			tx, ty := tangent(v)
			nx, ny := -ty*sg, tx*sg
			l := hb(v) * r.rangef(0.75, 0.95)
			op := r.rangef(0.45, 0.7)
			c.streak3(p0, pt{p0.x + nx*l*0.4, p0.y + ny*l*0.4},
				pt{p0.x + nx*l*0.75 + tx*l*0.3, p0.y + ny*l*0.75 + ty*l*0.3},
				pt{p0.x + nx*l*0.95 + tx*l*0.6, p0.y + ny*l*0.95 + ty*l*0.6},
				0.014, 0.002, func() { c.lift_(op) })
		}
	}
	c.unclip()
	if depth == 0 {
		op := 0.4
		if c.ghost() {
			op = 0.15
		}
		c.strokeShape(shape, 0.18, c.tone(0.05)*op)
	}
}

// leaflet is a small entire leaf, cheap, for stem nodes and sprays: +y, length 1.
func (c *canvas) leaflet(r *rng, bend float64) {
	w := r.rangef(0.16, 0.24)
	if bend == 0 {
		bend = r.sym(0.2)
	}
	t0 := r.rangef(0.2, 0.34)
	spine := func(v float64) pt { return pt{bend * v * v, v} }
	half := func(v float64) float64 { return w * 2.2 * math.Pow(v, 0.5) * math.Pow(1-v, 0.9) }
	outline, centre, nrm := blade(spine, 12, half, half, nil)
	c.smooth(outline, true, 1)
	shape := c.define()
	c.fillShape(shape, c.tone(t0))
	if c.unit() > 0.25 && !c.ghost() {
		c.clipShape(shape)
		sd := -1.0
		if r.chance(0.5) {
			sd = 1
		}
		hp := append([]pt{}, centre...)
		for i := len(centre) - 1; i >= 0; i-- {
			hp = append(hp, pt{centre[i].x + sd*nrm[i].x, centre[i].y + sd*nrm[i].y})
		}
		c.poly(hp, true)
		c.fill(c.tone(0.08) * 0.3)
		c.streak(spine, 10, 0.03, 0.003, func() { c.lift_(0.65) })
		c.unclip()
	}
}

// ---------------------------------------------------------------- stems and sprays

// stem is a tapered stem along pts (local cm), w0 wide at the base and w1 at
// the tip: a ribbon of that width however thin (story 219). florilegium
// strokes a stem under 0.7 bp as an even line; this canvas's strokes come
// out ten times their width, which made every thin stem, a branch, a
// sprig's, a tendril, thicker than the stem it grew from.
func (c *canvas) stem(pts []pt, w0, w1 float64) {
	if c.onStem != nil {
		c.onStem(pts, w0, w1)
	}
	c.smooth(ribbon(pts, func(t float64) float64 { return lerp(w0, w1, t) }), true, 1)
	c.fill(c.tone(0.07))
}

// stalk is the hairline stem of one flower of a spray, along a cubic: a
// ribbon thinner than the tip of any branch a spray sits on, which is 0.014
// cm and 0.0116 on the thinnest stem (story 219; it was a line of the
// canvas's, 1.2 mm wide).
const stalkW0, stalkW1 = 0.011, 0.007

func (c *canvas) stalk(p0, p1, p2, p3 pt) {
	c.stem(sample(bezier3(p0, p1, p2, p3), 6), stalkW0*c.pen, stalkW1*c.pen)
}

// branchPath is the path of a branch from a stem point s, whose stem runs
// along t, to a motif at b whose axis is a: it leaves along the stem (or
// against it, if the target lies behind), turned 28 to 48 degrees toward the
// target, and arrives along the motif's axis.
func branchPath(r *rng, s, t, b, a pt) []pt {
	dx, dy := b.x-s.x, b.y-s.y
	d := math.Hypot(dx, dy)
	if t.x*dx+t.y*dy < -0.3*d {
		t = pt{-t.x, -t.y}
	}
	turn := r.rangef(28, 48) * rad
	if t.x*dy-t.y*dx < 0 {
		turn = -turn
	}
	o := pt{t.x*math.Cos(turn) - t.y*math.Sin(turn), t.x*math.Sin(turn) + t.y*math.Cos(turn)}
	return sample(bezier3(s, pt{s.x + o.x*d*0.45, s.y + o.y*d*0.45}, pt{b.x - a.x*d*0.4, b.y - a.y*d*0.4}, b),
		max(6, int(d/0.3)))
}

// sprig is a short stem with leaflets either side and a bud at its tip,
// base at the origin, length l.
func (c *canvas) sprig(r *rng, l float64) {
	bend := r.sym(0.3)
	var pts []pt
	for i := 0; i <= 12; i++ {
		v := float64(i) / 12
		pts = append(pts, pt{bend * v * v * l, v * l})
	}
	c.stem(pts, 0.03*c.pen, 0.01*c.pen)
	side := 1.0
	for i := 2; i < 11; i += 2 {
		p := pts[i]
		tx, ty := norm(pts[i+1].x-pts[i-1].x, pts[i+1].y-pts[i-1].y)
		u := float64(i) / 12
		c.push()
		c.translate(p.x, p.y)
		c.rotate(deg(tx, ty) + side*r.rangef(35, 55) - 90)
		sc := l * (0.42 - 0.2*u) * r.rangef(0.85, 1.1)
		c.scale(sc, sc)
		c.leaflet(r.fork(), -side*0.2)
		c.pop()
		side = -side
	}
	tip := pts[len(pts)-1]
	c.push()
	c.translate(tip.x, tip.y)
	c.rotate(r.sym(15))
	c.bud(r.fork(), 0.3*l)
	c.pop()
}

// blossoms is a spray of two to four small flowers on stalks, with perhaps a bud.
func (c *canvas) blossoms(r *rng, s float64) {
	n := r.int(2, 4)
	for k := 1; k <= n; k++ {
		a := (float64(k)-float64(n+1)/2)*38 + r.sym(10)
		d := s * r.rangef(0.45, 0.8)
		if k > 1 {
			d *= r.rangef(0.85, 1.1)
		}
		x, y := d*math.Sin(a*rad), d*math.Cos(a*rad)
		c.stalk(pt{0, 0}, pt{0, d * 0.4}, pt{x * 0.6, y * 0.7}, pt{x, y})
		c.push()
		c.translate(x, y)
		c.blossom(r, s*r.rangef(0.38, 0.5))
		c.pop()
	}
	if r.chance(0.6) {
		c.push()
		c.rotate(r.sym(50))
		c.bud(r, 0.5*s)
		c.pop()
	}
}

// tendril is a curl of stem, from the origin, s across.
func (c *canvas) tendril(r *rng, s float64) {
	turns := r.rangef(1.2, 1.8)
	side := 1.0
	if r.chance(0.5) {
		side = -1
	}
	var pts []pt
	for i := 0; i <= 40; i++ {
		t := float64(i) / 40
		a := t * turns * 2 * math.Pi
		rr := s * (1 - 0.8*t)
		pts = append(pts, pt{side * (rr*math.Sin(a) + s*0.4*t), s - rr*math.Cos(a)})
	}
	c.stem(pts, 0.025*c.pen, 0.008*c.pen)
}
