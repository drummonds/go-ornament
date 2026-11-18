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
