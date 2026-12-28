// Package ornament draws the floral margin of the front page (story 009):
// stems that branch, leaves on them and flowers of petals, as SVG paths in
// one ink, from a seed.
//
// The drawing is a port of florilegium (https://github.com/kevinraymond/florilegium),
// Copyright (c) 2026 Kevin Raymond, MIT License; its geometry (ink.lua,
// flora.lua) and its authored composition (authored.lua) are followed here,
// cut down to the margin: no footer under the text, no visitors, no accents
// in a second ink. Where florilegium paints a watercolour from a tone ramp,
// this port paints currentColor at an opacity for the tone and black for the
// white streaks lifted out, so the page reads the file as a luminance mask
// and colours it in its own ink, in light and dark alike.
//
// Permission is hereby granted, free of charge, to any person obtaining a
// copy of this software and associated documentation files (the "Software"),
// to deal in the Software without restriction, including without limitation
// the rights to use, copy, modify, merge, publish, distribute, sublicense,
// and/or sell copies of the Software, and to permit persons to whom the
// Software is furnished to do so, subject to the following conditions: the
// above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software. THE SOFTWARE IS PROVIDED
// "AS IS", WITHOUT WARRANTY OF ANY KIND.
package ornament

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------- random

// rng is mulberry32 (Tommy Ettinger, 2017, public domain): small and the
// same on every platform, so a seed draws the same ornament everywhere.
type rng struct{ s uint32 }

func newRNG(seed uint32) *rng { return &rng{s: seed} }

func (r *rng) u() float64 {
	r.s += 0x6D2B79F5
	t := r.s
	t = (t ^ (t >> 15)) * (t | 1)
	t ^= t + (t^(t>>7))*(t|61)
	return float64(t^(t>>14)) / 4294967296
}

func (r *rng) rangef(a, b float64) float64 { return a + (b-a)*r.u() }
func (r *rng) sym(a float64) float64       { return a * (2*r.u() - 1) }
func (r *rng) int(a, b int) int            { return a + int(math.Floor(float64(b-a+1)*r.u())) }
func (r *rng) chance(p float64) bool       { return r.u() < p }
func (r *rng) fork() *rng                  { return newRNG(uint32(math.Floor(r.u() * 4294967295))) }

// noise1 is 1-D gradient noise with a seeded gradient table, smooth, roughly in [-1,1].
func noise1(r *rng) func(float64) float64 {
	var g [256]float64
	for i := range g {
		g[i] = r.sym(1)
	}
	return func(x float64) float64 {
		i := math.Floor(x)
		f := x - i
		n := int(i) & 255
		a, b := g[n]*f, g[(n+1)&255]*(f-1)
		u := f * f * (3 - 2*f)
		return 2 * (a + (b-a)*u)
	}
}

// fbm1 is a fractal sum of oct octaves of noise1, each double frequency, half amplitude.
func fbm1(r *rng, oct int) func(float64) float64 {
	ns := make([]func(float64) float64, oct)
	for k := range ns {
		ns[k] = noise1(r)
	}
	return func(x float64) float64 {
		v, a, f := 0.0, 1.0, 1.0
		for k, n := range ns {
			v += a * n(x*f+17*float64(k+1))
			a *= 0.5
			f *= 2
		}
		return v
	}
}

// ---------------------------------------------------------------- geometry

type pt struct{ x, y float64 }

const rad = math.Pi / 180

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func norm(x, y float64) (float64, float64) {
	l := math.Hypot(x, y)
	if l < 1e-9 {
		return 0, 1
	}
	return x / l, y / l
}

func deg(x, y float64) float64 { return math.Atan2(y, x) / rad }

// arclen is the cumulative length along pts and the total.
func arclen(pts []pt) ([]float64, float64) {
	s := make([]float64, len(pts))
	acc := 0.0
	for i := 1; i < len(pts); i++ {
		acc += math.Hypot(pts[i].x-pts[i-1].x, pts[i].y-pts[i-1].y)
		s[i] = acc
	}
	return s, acc
}

func normals(pts []pt) []pt {
	n := len(pts)
	out := make([]pt, n)
	for i := range pts {
		a, b := pts[max(0, i-1)], pts[min(n-1, i+1)]
		dx, dy := b.x-a.x, b.y-a.y
		l := math.Hypot(dx, dy)
		if l < 1e-9 {
			l = 1
		}
		out[i] = pt{-dy / l, dx / l}
	}
	return out
}

// ribbon is the outline of a band along pts, width(u) wide at fraction u of its length.
func ribbon(pts []pt, width func(float64) float64) []pt {
	nrm := normals(pts)
	s, l := arclen(pts)
	out := make([]pt, 0, 2*len(pts))
	right := make([]pt, len(pts))
	for i, p := range pts {
		u := 0.0
		if l > 0 {
			u = s[i] / l
		}
		w := width(u) / 2
		out = append(out, pt{p.x + nrm[i].x*w, p.y + nrm[i].y*w})
		right[i] = pt{p.x - nrm[i].x*w, p.y - nrm[i].y*w}
	}
	for _, r := range slices.Backward(right) {
		out = append(out, r)
	}
	return out
}

// catmull samples a Catmull-Rom spline through pts, per points a segment.
func catmull(pts []pt, per int) []pt {
	n := len(pts)
	var out []pt
	for i := 0; i < n-1; i++ {
		p0, p1, p2, p3 := pts[max(i-1, 0)], pts[i], pts[i+1], pts[min(i+2, n-1)]
		for k := range per {
			t := float64(k) / float64(per)
			t2, t3 := t*t, t*t*t
			c := func(a0, a1, a2, a3 float64) float64 {
				return 0.5 * (2*a1 + (-a0+a2)*t + (2*a0-5*a1+4*a2-a3)*t2 + (-a0+3*a1-3*a2+a3)*t3)
			}
			out = append(out, pt{c(p0.x, p1.x, p2.x, p3.x), c(p0.y, p1.y, p2.y, p3.y)})
		}
	}
	return append(out, pts[n-1])
}

// sample is f at n+1 points over [0,1].
func sample(f func(float64) pt, n int) []pt {
	out := make([]pt, n+1)
	for i := range out {
		out[i] = f(float64(i) / float64(n))
	}
	return out
}

func bezier3(p0, p1, p2, p3 pt) func(float64) pt {
	return func(v float64) pt {
		u := 1 - v
		a, b, c, d := u*u*u, 3*u*u*v, 3*u*v*v, v*v*v
		return pt{a*p0.x + b*p1.x + c*p2.x + d*p3.x, a*p0.y + b*p1.y + c*p2.y + d*p3.y}
	}
}

// blade is the outline of a leaf- or petal-shaped region about a spine:
// half-widths wl and wr either side, an edge wobble, n segments. It also
// returns the spine's samples and their normals.
func blade(spine func(float64) pt, n int, wl, wr func(float64) float64, edge func(v float64, side int) float64) (outline, centre, nrm []pt) {
	centre = sample(spine, n)
	nrm = normals(centre)
	left, right := make([]pt, n+1), make([]pt, n+1)
	for i := 0; i <= n; i++ {
		v := float64(i) / float64(n)
		el, er := 0.0, 0.0
		if edge != nil {
			el, er = edge(v, 1), edge(v, -1)
		}
		a, b := math.Max(0, wl(v)+el), math.Max(0, wr(v)+er)
		left[i] = pt{centre[i].x + nrm[i].x*a, centre[i].y + nrm[i].y*a}
		right[i] = pt{centre[i].x - nrm[i].x*b, centre[i].y - nrm[i].y*b}
	}
	outline = append(outline, left...)
	for i := n - 1; i >= 1; i-- {
		outline = append(outline, right[i])
	}
	return outline, centre, nrm
}

// blob is a rough closed shape about (x,y), n points, for washes.
func blob(r *rng, x, y, rx, ry, rough float64, n int) []pt {
	ph, ph2, rot := r.rangef(0, 2*math.Pi), r.rangef(0, 2*math.Pi), r.rangef(0, 2*math.Pi)
	out := make([]pt, n)
	for i := range out {
		a := 2 * math.Pi * float64(i) / float64(n)
		k := 1 + rough*(0.6*math.Sin(2*a+ph)+0.4*math.Sin(3*a+ph2)) + rough*0.5*r.sym(1)
		px, py := rx*k*math.Cos(a), ry*k*math.Sin(a)
		out[i] = pt{x + px*math.Cos(rot) - py*math.Sin(rot), y + px*math.Sin(rot) + py*math.Cos(rot)}
	}
	return out
}

// ---------------------------------------------------------------- the canvas

// affine is {a,b,c,d,e,f}: x' = a x + c y + e, y' = b x + d y + f.
type affine [6]float64

// then is A followed by B.
func (a affine) then(b affine) affine {
	return affine{
		b[0]*a[0] + b[2]*a[1], b[1]*a[0] + b[3]*a[1],
		b[0]*a[2] + b[2]*a[3], b[1]*a[2] + b[3]*a[3],
		b[0]*a[4] + b[2]*a[5] + b[4], b[1]*a[4] + b[3]*a[5] + b[5],
	}
}

// Layers, painted in this order whatever the order of drawing, as in
// florilegium's grow.lua: ghosts behind everything, blooms on top.
const (
	lyGhost = iota
	lyStem
	lyLeaf
	lyAiry
	lyBloom
	nLayers
)

// bpPerCM converts florilegium's absolute stroke widths (big points) to the
// local centimetres; mm is what the SVG is written in.
const (
	bpPerCM = 72 / 2.54
	mmPerBP = 25.4 / 72
)

// canvas writes SVG paths. A drawing is made in a local frame (centimetres,
// y up) under an affine transform to the page (centimetres, y up); the page
// is written in millimetres with y down, height mm tall.
type canvas struct {
	t      affine
	stack  []affine
	height float64 // page height, cm
	layers [nLayers][]string
	cur    int
	path   []string
	cx, cy int // the current point, tenths of a millimetre
	sx, sy int // the current subpath's start
	defs   []string
	clips  int
	lift   float64                        // paler: tone t -> t + (1-t)*lift, for ghosts
	pen    float64                        // how many times the margin's width a motif's own stem (a sprig's, a tendril, a spray's stalks) is drawn
	onStem func(pts []pt, w0, w1 float64) // told of every stem drawn, for the tests
	// second is set for a drawing in two inks: a flower's eye and stamens
	// are then lifted out of the first and painted in the second, a file of
	// its own (svgSecond) that the page masks in copper.
	second  bool
	accents []string
}

func newCanvas(height float64) *canvas {
	return &canvas{t: affine{1, 0, 0, 1, 0, 0}, height: height, pen: 1}
}

func (c *canvas) layer(n int) int { old := c.cur; c.cur = n; return old }
func (c *canvas) push()           { c.stack = append(c.stack, c.t) }
func (c *canvas) pop()            { c.t = c.stack[len(c.stack)-1]; c.stack = c.stack[:len(c.stack)-1] }
func (c *canvas) translate(x, y float64) {
	c.t = affine{1, 0, 0, 1, x, y}.then(c.t)
}
func (c *canvas) rotate(d float64) {
	s, co := math.Sincos(d * rad)
	c.t = affine{co, s, -s, co, 0, 0}.then(c.t)
}
func (c *canvas) scale(sx, sy float64) { c.t = affine{sx, 0, 0, sy, 0, 0}.then(c.t) }

// unit is how many page centimetres one local unit covers.
func (c *canvas) unit() float64 { return math.Sqrt(math.Abs(c.t[0]*c.t[3] - c.t[1]*c.t[2])) }

// ghost reports whether we are drawing a pale ghost, which gets no fine detail.
func (c *canvas) ghost() bool { return c.lift > 0.3 }

// tone is the opacity of ink for florilegium's tone t: 0 the darkest stroke,
// 1 the palest wash.
func (c *canvas) tone(t float64) float64 {
	t += (1 - t) * c.lift
	return math.Max(0.04, math.Min(1, 1-0.9*t))
}

// tenth formats a length in tenths of a millimetre, the SVG's precision,
// as millimetres.
func tenth(v int) string {
	if v == 0 {
		return "0"
	}
	s := strconv.Itoa(v)
	if v%10 == 0 {
		return s[:len(s)-1]
	}
	if v > -10 && v < 10 {
		if v < 0 {
			return "-." + s[1:]
		}
		return "." + s
	}
	return s[:len(s)-1] + "." + s[len(s)-1:]
}

// num formats a length in millimetres to a tenth.
func num(v float64) string { return tenth(int(math.Round(v * 10))) }

// p maps a local point to the SVG's coordinates, in tenths of a millimetre.
func (c *canvas) p(q pt) (int, int) {
	x := c.t[0]*q.x + c.t[2]*q.y + c.t[4]
	y := c.t[1]*q.x + c.t[3]*q.y + c.t[5]
	return int(math.Round(x * 100)), int(math.Round((c.height - y) * 100))
}

// rel appends the deltas to the current point as path arguments; a minus
// sign is separator enough.
func (c *canvas) rel(cmd string, pts ...pt) {
	var b strings.Builder
	b.WriteString(cmd)
	for i, q := range pts {
		x, y := c.p(q)
		dx, dy := tenth(x-c.cx), tenth(y-c.cy)
		if i > 0 && dx[0] != '-' {
			b.WriteByte(' ')
		}
		b.WriteString(dx)
		if dy[0] != '-' {
			b.WriteByte(' ')
		}
		b.WriteString(dy)
		if i == len(pts)-1 {
			c.cx, c.cy = x, y
		}
	}
	c.path = append(c.path, b.String())
}

func (c *canvas) moveTo(q pt) {
	x, y := c.p(q)
	c.cx, c.cy = x, y
	c.sx, c.sy = x, y
	c.path = append(c.path, "M"+tenth(x)+" "+tenth(y))
}
func (c *canvas) lineTo(q pt)        { c.rel("l", q) }
func (c *canvas) curveTo(a, b, q pt) { c.rel("c", a, b, q) }
func (c *canvas) closePath() {
	c.path = append(c.path, "Z")
	c.cx, c.cy = c.sx, c.sy
}

func (c *canvas) poly(pts []pt, closed bool) {
	c.moveTo(pts[0])
	for _, q := range pts[1:] {
		c.lineTo(q)
	}
	if closed {
		c.closePath()
	}
}

// smooth is a Catmull-Rom curve through pts as cubic Béziers.
func (c *canvas) smooth(pts []pt, closed bool, tension float64) {
	n := len(pts)
	if n < 3 {
		c.poly(pts, closed)
		return
	}
	k := tension / 6
	at := func(i int) pt {
		if closed {
			return pts[((i%n)+n)%n]
		}
		return pts[max(0, min(n-1, i))]
	}
	c.moveTo(pts[0])
	last := n - 1
	if closed {
		last = n
	}
	for i := 0; i < last; i++ {
		p0, p1, p2, p3 := at(i-1), at(i), at(i+1), at(i+2)
		c.curveTo(pt{p1.x + (p2.x-p0.x)*k, p1.y + (p2.y-p0.y)*k}, pt{p2.x - (p3.x-p1.x)*k, p2.y - (p3.y-p1.y)*k}, p2)
	}
	if closed {
		c.closePath()
	}
}

func (c *canvas) circle(x, y, r float64) {
	k := 0.5523 * r
	c.moveTo(pt{x + r, y})
	c.curveTo(pt{x + r, y + k}, pt{x + k, y + r}, pt{x, y + r})
	c.curveTo(pt{x - k, y + r}, pt{x - r, y + k}, pt{x - r, y})
	c.curveTo(pt{x - r, y - k}, pt{x - k, y - r}, pt{x, y - r})
	c.curveTo(pt{x + k, y - r}, pt{x + r, y - k}, pt{x + r, y})
	c.closePath()
}

// taper is a ribbon along one cubic Bézier, w0 wide at the start, w1 at the end.
func (c *canvas) taper(p0, p1, p2, p3 pt, w0, w1 float64) {
	nrm := func(dx, dy float64) pt {
		l := math.Hypot(dx, dy)
		if l < 1e-9 {
			return pt{}
		}
		return pt{-dy / l, dx / l}
	}
	n0, n1, n2, n3 := nrm(p1.x-p0.x, p1.y-p0.y), nrm(p2.x-p0.x, p2.y-p0.y), nrm(p3.x-p1.x, p3.y-p1.y), nrm(p3.x-p2.x, p3.y-p2.y)
	h0, h1, h2, h3 := w0/2, (2*w0+w1)/6, (w0+2*w1)/6, w1/2
	off := func(p, n pt, h float64) pt { return pt{p.x + n.x*h, p.y + n.y*h} }
	c.moveTo(off(p0, n0, h0))
	c.curveTo(off(p1, n1, h1), off(p2, n2, h2), off(p3, n3, h3))
	c.lineTo(off(p3, n3, -h3))
	c.curveTo(off(p2, n2, -h2), off(p1, n1, -h1), off(p0, n0, -h0))
	c.closePath()
}

func (c *canvas) take() string {
	d := strings.Join(c.path, "")
	c.path = c.path[:0]
	return d
}

func (c *canvas) put(s string) { c.layers[c.cur] = append(c.layers[c.cur], s) }

// opacity formats an opacity to a hundredth, without its leading nought.
func opacity(v float64) string {
	s := strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
	if s == "0" {
		return s // not "": SVG reads an empty opacity as opaque
	}
	return strings.TrimPrefix(s, "0")
}

// fill paints the current path in ink (the group's currentColor) at opacity op.
func (c *canvas) fill(op float64) {
	c.put(fmt.Sprintf(`<path fill-opacity="%s" d="%s"/>`, opacity(op), c.take()))
}

// lift paints the current path as a streak lifted out of the ink: black,
// which the page's luminance mask reads as less ink.
func (c *canvas) lift_(op float64) {
	c.put(fmt.Sprintf(`<path fill="#000" fill-opacity="%s" d="%s"/>`, opacity(op), c.take()))
}

// stroke paints the current path as a line w big points wide, in ink at opacity op.
func (c *canvas) stroke(w, op float64) {
	c.put(fmt.Sprintf(`<path fill="none" stroke="currentColor" stroke-width="%s" stroke-opacity="%s" d="%s"/>`,
		num(w*mmPerBP*10), opacity(op), c.take()))
}

// eye paints the current path, the eye of a flower or a stamen: in the
// second ink where the drawing has one, lifted clean out of the first so
// the two do not mix; else in the first at opacity op.
func (c *canvas) eye(op float64) {
	if !c.second {
		c.fill(op)
		return
	}
	d := c.take()
	c.put(fmt.Sprintf(`<path fill="#000" d="%s"/>`, d))
	c.accents = append(c.accents, fmt.Sprintf(`<path d="%s"/>`, d))
}

// liftShape lifts the ink under a shape, so what is painted in it next is
// its own tone and nothing beneath shows through.
func (c *canvas) liftShape(id string, op float64) {
	c.put(fmt.Sprintf(`<use href="#%s" fill="#000" fill-opacity="%s"/>`, id, opacity(op)))
}

// define keeps the current path as a shape to paint more than once: an
// outline that is filled, then clipped to, then restroked.
func (c *canvas) define() string {
	id := fmt.Sprintf("p%d", len(c.defs)+1)
	c.defs = append(c.defs, fmt.Sprintf(`<path id="%s" d="%s"/>`, id, c.take()))
	return id
}

func (c *canvas) fillShape(id string, op float64) {
	c.put(fmt.Sprintf(`<use href="#%s" fill-opacity="%s"/>`, id, opacity(op)))
}

func (c *canvas) strokeShape(id string, w, op float64) {
	c.put(fmt.Sprintf(`<use href="#%s" fill="none" stroke="currentColor" stroke-width="%s" stroke-opacity="%s"/>`,
		id, num(w*mmPerBP*10), opacity(op)))
}

// clipShape restricts painting to the shape until unclip.
func (c *canvas) clipShape(id string) {
	c.clips++
	cid := fmt.Sprintf("c%d", c.clips)
	c.put(fmt.Sprintf(`<clipPath id="%s"><use href="#%s"/></clipPath><g clip-path="url(#%s)">`, cid, id, cid))
}

func (c *canvas) unclip() { c.put("</g>") }

// flood paints the whole of the current clip.
func (c *canvas) flood(op, x0, y0, x1, y1 float64) {
	c.poly([]pt{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}, true)
	c.fill(op)
}

// svgSecond is the drawing's marks in the second ink, the same size as svg:
// a mask of its own, which the page colours copper.
func (c *canvas) svgSecond(width float64) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" style="color:#fff">`, num(width*10), num(c.height*10))
	b.WriteString(notice)
	b.WriteString(`<g fill="currentColor">` + "\n")
	for _, s := range c.accents {
		b.WriteString(s)
		b.WriteByte('\n')
	}
	b.WriteString("</g>\n</svg>\n")
	return []byte(b.String())
}

const notice = "\n<!-- An ornament of life-weaver, a port of florilegium, Copyright (c) 2026 Kevin Raymond, MIT License. One ink: currentColor for the washes, black for the streaks lifted out; the page reads it as a luminance mask. -->\n"

// svg is the drawing, the layers in order, width and height in centimetres.
func (c *canvas) svg(width float64) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" style="color:#fff">`, num(width*10), num(c.height*10))
	b.WriteString(notice)
	b.WriteString("<defs>\n")
	for _, d := range c.defs {
		b.WriteString(d)
		b.WriteByte('\n')
	}
	b.WriteString("</defs>\n")
	b.WriteString(`<g fill="currentColor" stroke-linecap="round" stroke-linejoin="round">` + "\n")
	for _, l := range c.layers {
		for _, s := range l {
			b.WriteString(s)
			b.WriteByte('\n')
		}
	}
	b.WriteString("</g>\n</svg>\n")
	return []byte(b.String())
}
