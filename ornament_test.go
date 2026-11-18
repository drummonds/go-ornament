package ornament

import (
	"bytes"
	"encoding/xml"
	"math"
	"strings"
	"testing"
)

// The same seed draws the same ornament, byte for byte: the build is
// reproducible and a fixture can pin it.
func TestMarginIsDeterministic(t *testing.T) {
	if !bytes.Equal(Margin(7), Margin(7)) {
		t.Error("two drawings from seed 7 differ")
	}
}

// A different seed draws a different ornament of the same kind.
func TestMarginVariesWithSeed(t *testing.T) {
	a, b := Margin(7), Margin(8)
	if bytes.Equal(a, b) {
		t.Error("seeds 7 and 8 draw the same ornament")
	}
	if ratio := float64(len(a)) / float64(len(b)); ratio < 0.5 || ratio > 2 {
		t.Errorf("seed 7 is %d bytes and seed 8 %d: not the same kind of drawing", len(a), len(b))
	}
}

// svgDoc is as much of the SVG as the tests read.
type svgDoc struct {
	XMLName xml.Name `xml:"svg"`
	NS      string   `xml:"xmlns,attr"`
	ViewBox string   `xml:"viewBox,attr"`
}

// The drawing is well-formed SVG with a viewBox, so CSS can size it, and it
// is a drawing of some substance: hundreds of paths, not a placeholder.
func TestMarginIsSVG(t *testing.T) {
	svg := Margin(1)
	var doc svgDoc
	if err := xml.Unmarshal(svg, &doc); err != nil {
		t.Fatalf("not well-formed: %v", err)
	}
	if doc.NS != "http://www.w3.org/2000/svg" {
		t.Errorf("xmlns %q", doc.NS)
	}
	if doc.ViewBox == "" {
		t.Error("no viewBox")
	}
	if n := bytes.Count(svg, []byte("<path ")); n < 200 {
		t.Errorf("%d paths, want hundreds", n)
	}
	if len(svg) > 600<<10 {
		t.Errorf("%d bytes: too heavy for a decoration", len(svg))
	}
}

// One ink: every mark is in currentColor, in tones by opacity, or a lift
// (black, which the page's luminance mask reads as less ink). So the page
// colours the drawing, in light and dark alike.
func TestMarginIsDrawnInOneInk(t *testing.T) {
	dec := xml.NewDecoder(bytes.NewReader(Margin(3)))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		for _, a := range el.Attr {
			if a.Name.Local != "fill" && a.Name.Local != "stroke" {
				continue
			}
			switch a.Value {
			case "currentColor", "#000", "none":
			default:
				t.Fatalf("<%s %s=%q>: not the ink", el.Name.Local, a.Name.Local, a.Value)
			}
		}
	}
}

// The notice travels with the port.
func TestMarginCarriesTheLicence(t *testing.T) {
	if !strings.Contains(string(Margin(1)), "Kevin Raymond") {
		t.Error("the drawing does not credit florilegium")
	}
}

// A branch leaves its stem no wider than the stem is where it really
// leaves, the first point of the grown stem at or past the fraction asked
// for, and narrows to its motif (story 219). florilegium's 0.035 cm where
// the stem is wider than that.
func TestABranchIsNoWiderThanItsStem(t *testing.T) {
	capped, full := 0, 0
	for _, b := range branches {
		st := stems[b.stem]
		_, _, frac := where(catmull(st.pts, 5), b.at)
		if frac < b.at || frac > 1 {
			t.Fatalf("the branch asked for at %g leaves at %g", b.at, frac)
		}
		parent := lerp(st.w0, st.w1, frac)
		w0, w1 := branchWidth(st, frac)
		switch {
		case parent >= 0.035 && w0 != 0.035:
			t.Errorf("the %s's branch leaves stem %d, %g wide there, %g wide; want 0.035", b.motif, b.stem, parent, w0)
		case parent < 0.035 && w0 != parent:
			t.Errorf("the %s's branch leaves stem %d, %g wide there, %g wide; want the stem's width", b.motif, b.stem, parent, w0)
		}
		if math.Abs(w1-0.4*w0) > 1e-12 {
			t.Errorf("the %s's branch narrows from %g to %g; want two fifths", b.motif, w0, w1)
		}
		if parent < 0.035 {
			capped++
		} else {
			full++
		}
	}
	if capped == 0 || full == 0 {
		t.Fatalf("%d branches capped, %d not: the composition should have both", capped, full)
	}
}

// drawn is a stem as the canvas was asked to draw it.
type drawn struct {
	pts    []pt
	w0, w1 float64
}

// stemsOf is every stem a drawing asks the canvas for, in order.
func stemsOf(draw func(c *canvas)) []drawn {
	c := newCanvas(height)
	var out []drawn
	c.onStem = func(pts []pt, w0, w1 float64) { out = append(out, drawn{pts, w0, w1}) }
	draw(c)
	return out
}

// In the margin as drawn, no stem leaves another wider than that one is
// there: each branch against the main stem it leaves, and the stalks of a
// spray against the thinnest branch tip (story 219). The main stems are
// the first three drawn.
func TestTheMarginsStemsNarrowAsTheyDivide(t *testing.T) {
	for seed := uint32(1); seed <= 3; seed++ {
		var all []drawn
		margin(seed, func(pts []pt, w0, w1 float64) { all = append(all, drawn{pts, w0, w1}) })
		mains := all[:len(stems)]
		branches, tip := 0, math.Inf(1)
		for _, d := range all[len(stems):] {
			if d.w1 > d.w0 {
				t.Errorf("seed %d: a stem widens, %g to %g", seed, d.w0, d.w1)
			}
			for _, m := range mains {
				s, tot := arclen(m.pts)
				for i, p := range m.pts {
					if i == 0 || math.Hypot(p.x-d.pts[0].x, p.y-d.pts[0].y) > 1e-9 {
						continue
					}
					branches++
					tip = math.Min(tip, d.w1)
					if parent := lerp(m.w0, m.w1, s[i]/tot); d.w0 > parent+1e-12 {
						t.Errorf("seed %d: a branch leaves %g cm wide a stem %g wide there", seed, d.w0, parent)
					}
				}
			}
		}
		stalks := 0
		for _, d := range all[len(stems):] {
			if d.w0 != stalkW0 {
				continue
			}
			stalks++
			if d.w0 > tip {
				t.Errorf("seed %d: a stalk %g cm wide; the thinnest branch tip is %g", seed, d.w0, tip)
			}
		}
		if stalks == 0 {
			t.Fatalf("seed %d: no stalk drawn", seed)
		}
		if branches < len(branchesOf()) {
			t.Fatalf("seed %d: %d stems found leaving a main stem, want the %d branches", seed, branches, len(branchesOf()))
		}
	}
}

func branchesOf() []branchTo { return branches }

// The stems the motifs bring are ribbons of florilegium's widths times the
// pen: a tendril 0.025 to 0.008 cm, a sprig's 0.03 to 0.01, and the stalks
// of a spray and of a pair of bells hairlines of 0.011 to 0.007, under any
// branch's tip; never a line of the canvas's, which is ten times its width.
func TestAMotifsStemsAreItsWidthTimesThePen(t *testing.T) {
	for _, pen := range []float64{1, 1.8} {
		for _, c := range []struct {
			motif    string
			w0, w1   float64
			atLeast  int
			hairline bool
		}{
			{"tendril", 0.025, 0.008, 1, false},
			{"sprig", 0.03, 0.01, 1, false},
			{"blossoms", 0.011, 0.007, 2, true},
			{"bells", 0.011, 0.007, 1, true},
		} {
			var svg []byte
			got := stemsOf(func(cv *canvas) {
				cv.pen = pen
				cv.translate(3, 3)
				motifs[c.motif].draw(cv, newRNG(5), 1)
				svg = cv.svg(width)
			})
			if len(got) < c.atLeast {
				t.Errorf("%s: %d stems drawn, want at least %d", c.motif, len(got), c.atLeast)
			}
			for _, d := range got {
				if math.Abs(d.w0-c.w0*pen) > 1e-12 || math.Abs(d.w1-c.w1*pen) > 1e-12 {
					t.Errorf("%s at pen %g: a stem %g to %g, want %g to %g", c.motif, pen, d.w0, d.w1, c.w0*pen, c.w1*pen)
				}
				if c.hairline && pen == 1 && d.w0 > 0.014 {
					t.Errorf("%s: a stalk %g cm wide, wider than a branch's tip", c.motif, d.w0)
				}
			}
			if c.motif == "tendril" && bytes.Contains(svg, []byte("stroke-width")) {
				t.Errorf("a tendril is drawn with a line:\n%s", svg)
			}
		}
	}
}
