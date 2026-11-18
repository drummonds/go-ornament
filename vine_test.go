package ornament

import (
	"bytes"
	"encoding/xml"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func vine() Vine {
	return Vine{Width: 10, Height: 8,
		Stems:  []Stem{{Pts: []Pt{{5, 1}, {5, 3}, {3, 5}}, W0: 0.07, W1: 0.03}, {Pts: []Pt{{3, 5}, {7, 5}}, W0: 0.03, W1: 0.03}},
		Motifs: []Motif{{"flower", 5, 1, 90, 1.2}, {"leaf", 3, 5, 60, 1.0}, {"bud", 7, 5, 270, 0.6}, {"sprig", 5, 3, 90, 1.0}, {"blossoms", 7, 1, 90, 0.6}}}
}

// The same vine and seed draw the same bytes; another seed grows it differently.
func TestGrowIsDeterministic(t *testing.T) {
	if !bytes.Equal(Grow(vine(), 3), Grow(vine(), 3)) {
		t.Error("the same vine and seed drew differently")
	}
	if bytes.Equal(Grow(vine(), 3), Grow(vine(), 4)) {
		t.Error("seeds 3 and 4 drew the same vine")
	}
}

// The drawing is well-formed SVG of the page's size, in the same mask as
// the margin: white ink, with stems and motifs on it. A kind the flora
// lacks is left out, not an error.
func TestGrowIsSVGOfTheVine(t *testing.T) {
	svg := Grow(vine(), 1)
	var doc svgDoc
	if err := xml.Unmarshal(svg, &doc); err != nil {
		t.Fatalf("not well-formed: %v", err)
	}
	if doc.ViewBox != "0 0 100 80" {
		t.Errorf("viewBox = %q, want 0 0 100 80 (mm)", doc.ViewBox)
	}
	if !strings.Contains(string(svg), `style="color:#fff"`) {
		t.Error("not in the margin's white ink")
	}
	bare := Grow(Vine{Width: 10, Height: 8}, 1)
	if len(svg) < 2*len(bare) {
		t.Errorf("a vine of five motifs is %d bytes against %d empty: nothing grew", len(svg), len(bare))
	}
	odd := vine()
	odd.Motifs = append(odd.Motifs, Motif{Kind: "cabbage", X: 1, Y: 1, Angle: 90, Size: 1})
	if !bytes.Equal(Grow(odd, 1), svg) {
		t.Error("an unknown kind changed the drawing")
	}
}

// extent is how far the one filled path of svg reaches down the page, mm.
func extent(t *testing.T, svg []byte) float64 {
	t.Helper()
	m := regexp.MustCompile(`<path fill-opacity="[^"]*" d="M([-\d.]+) ([-\d.]+)([^"]*)"/>`).FindSubmatch(svg)
	if m == nil {
		t.Fatalf("no filled path in:\n%s", svg)
	}
	y, _ := strconv.ParseFloat(string(m[2]), 64)
	lo, hi := y, y
	for _, cmd := range regexp.MustCompile(`[lc][^lcZ]*`).FindAllString(string(m[3]), -1) {
		nums := regexp.MustCompile(`-?\d*\.?\d+`).FindAllString(cmd[1:], -1)
		dy, _ := strconv.ParseFloat(nums[len(nums)-1], 64) // the last pair is the move to the next point
		y += dy
		lo, hi = math.Min(lo, y), math.Max(hi, y)
	}
	return hi - lo
}

// A stem is drawn as wide as it is said to be, however thin: a level
// stem's ink reaches no further down the page than its width, and it is a
// filled ribbon, never a line of the canvas's (story 219: a thin stem was
// stroked ten times its width, thicker than the stem it grew from).
func TestAStemIsDrawnAtItsWidth(t *testing.T) {
	for _, w := range []float64{0.2, 0.05, 0.02, 0.01} { // cm, the last three under florilegium's 0.7 bp
		v := Vine{Width: 6, Height: 2, Stems: []Stem{{Pts: []Pt{{1, 1}, {2, 1}, {3, 1}, {4, 1}, {5, 1}}, W0: w, W1: w}}}
		svg := Grow(v, 1)
		if bytes.Contains(svg, []byte("stroke-width")) {
			t.Errorf("a stem %g cm wide is drawn as a line:\n%s", w, svg)
			continue
		}
		if got, want := extent(t, svg), w*10; got > want+0.25 { // mm; the path is written to a tenth
			t.Errorf("a stem %g mm wide is drawn %g mm deep", want, got)
		}
	}
}

// The pen thickens the stems the motifs bring, a tendril's and a sprig's,
// and nothing else.
func TestThePenThickensAMotifsStem(t *testing.T) {
	tendril := Vine{Width: 4, Height: 4, Motifs: []Motif{{Kind: "tendril", X: 2, Y: 1, Angle: 90, Size: 1}}}
	once, twice := tendril, tendril
	twice.Pen = 2
	if bytes.Equal(Grow(once, 1), Grow(twice, 1)) {
		t.Error("the pen does not change a tendril")
	}
	stem := Vine{Width: 4, Height: 4, Stems: []Stem{{Pts: []Pt{{1, 1}, {2, 2}, {3, 1}}, W0: 0.1, W1: 0.05}}}
	once, twice = stem, stem
	twice.Pen = 2
	if !bytes.Equal(Grow(once, 1), Grow(twice, 1)) {
		t.Error("the pen changes a stem given its own widths")
	}
}
