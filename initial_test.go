package ornament

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"regexp"
	"strings"
	"testing"
)

func initial(t *testing.T, letter rune, seed uint32) []byte {
	t.Helper()
	ink, second, ok := Initial(letter, seed)
	if !ok {
		t.Fatalf("no initial for %q", letter)
	}
	return append(ink, second...)
}

// The same letter and seed draw the same bytes; another seed grows the
// vine another way, and another letter is another drawing.
func TestInitialIsDeterministic(t *testing.T) {
	a := initial(t, 'H', 1)
	if !bytes.Equal(a, initial(t, 'H', 1)) {
		t.Error("the same letter and seed drew different bytes")
	}
	if bytes.Equal(a, initial(t, 'H', 2)) {
		t.Error("two seeds drew the same initial")
	}
	if bytes.Equal(a, initial(t, 'B', 1)) {
		t.Error("two letters drew the same initial")
	}
}

// Which letters have an initial: those the font has an outline for.
func TestInitialNeedsAnOutline(t *testing.T) {
	for _, c := range []struct {
		letter rune
		want   bool
	}{
		{'A', true}, {'Z', true}, {'É', true}, {'Ø', true}, {'Þ', true},
		{'Ж', false}, // no Cyrillic in the face
		{'王', false},
		{' ', false}, // a glyph with no outline
	} {
		if _, _, ok := Initial(c.letter, 1); ok != c.want {
			t.Errorf("Initial(%q) drawn = %v, want %v", c.letter, ok, c.want)
		}
	}
}

// Two square tiles the same size, the drawing and its second ink, each
// well formed, every mark the ink or a lift so the page can colour it, with
// the port's notice.
func TestInitialIsTwoMasks(t *testing.T) {
	for _, letter := range "AZÉØÞ" {
		ink, second, ok := Initial(letter, 7)
		if !ok {
			t.Fatalf("no initial for %q", letter)
		}
		for name, svg := range map[string][]byte{"ink": ink, "second": second} {
			if !strings.Contains(string(svg), `viewBox="0 0 40 40"`) {
				t.Errorf("%q %s: not a tile 40 mm square", letter, name)
			}
			if !strings.Contains(string(svg), "Kevin Raymond") {
				t.Errorf("%q %s: the drawing does not credit florilegium", letter, name)
			}
			dec := xml.NewDecoder(bytes.NewReader(svg))
			for {
				tok, err := dec.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatalf("%q %s: %v", letter, name, err)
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
						t.Fatalf("%q %s: <%s %s=%q>: not the ink", letter, name, el.Name.Local, a.Name.Local, a.Value)
					}
				}
			}
		}
	}
}

// The second ink is a dash, not a rule: a flower has its eye and stamens
// in it or in the first ink, by the seed, and across a few tiles both
// happen. A blossom in it has two marks, its stamens and its eye, a floret
// its eye; every mark is lifted out of the first ink, the same path in
// black, so the inks do not mix.
func TestInitialSecondInkIsADash(t *testing.T) {
	marks := regexp.MustCompile(`<path d="([^"]+)"/>`)
	copper, plain := 0, 0
	for _, letter := range "HOMAS" {
		for seed := uint32(0); seed < 4; seed++ {
			want := 0
			for _, b := range weave(letter, seed).blooms {
				switch {
				case !b.copper:
					plain++
				case b.blossom:
					copper++
					want += 2
				default:
					copper++
					want++
				}
			}
			ink, second, _ := Initial(letter, seed)
			found := marks.FindAllSubmatch(second, -1)
			if len(found) != want {
				t.Errorf("%q seed %d: %d marks in the second ink, want %d", letter, seed, len(found), want)
			}
			for _, m := range found {
				if !bytes.Contains(ink, []byte(`<path fill="#000" d="`+string(m[1])+`"/>`)) {
					t.Errorf("%q seed %d: a mark of the second ink is not lifted out of the first: %s", letter, seed, m[1])
				}
			}
		}
	}
	if copper == 0 || plain == 0 {
		t.Errorf("%d flowers with copper and %d without: want some of each", copper, plain)
	}
}

// bounds is the box round a weaving's letter.
func bounds(v *weaving) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, c := range v.letter {
		for _, p := range c.poly {
			x0, y0, x1, y1 = math.Min(x0, p.x), math.Min(y0, p.y), math.Max(x1, p.x), math.Max(y1, p.y)
		}
	}
	return
}

// The letters are one size and centred: the flat-footed capitals stand on
// one baseline and rise to one height, the M's, whatever their width; each
// is centred across the tile, and the capitals' height is centred up it. An
// accent rises above that height and does not shrink its letter.
func TestInitialLettersAreOneSizeAndCentred(t *testing.T) {
	const S = tileSide
	_, foot, _, head := bounds(weave('M', 1))
	if mid := (foot + head) / 2; math.Abs(mid-S/2) > 0.01*S {
		t.Errorf("the M's middle is %.3f up a tile of %g", mid, S)
	}
	for _, letter := range "HTBEIMNLFKDPRZ" {
		x0, y0, x1, y1 := bounds(weave(letter, 1))
		if math.Abs(y0-foot) > 0.01*S || math.Abs(y1-head) > 0.01*S {
			t.Errorf("%q stands from %.3f to %.3f; the M from %.3f to %.3f", letter, y0, y1, foot, head)
		}
		if mid := (x0 + x1) / 2; math.Abs(mid-S/2) > 1e-9 {
			t.Errorf("%q is centred on %.3f across a tile of %g", letter, mid, S)
		}
	}
	_, y0, _, y1 := bounds(weave('E', 1))
	_, a0, _, a1 := bounds(weave('É', 1))
	if math.Abs(a0-y0) > 1e-9 || a1 <= y1 {
		t.Errorf("É stands from %.3f to %.3f; E from %.3f to %.3f: want the same foot and the accent above", a0, a1, y0, y1)
	}
	// the wide, the tailed and the tall all stand inside the frame: a letter
	// whose accents or tail would pass it is moved, at its size
	m := 0.07 * S
	for _, letter := range "ÆŒWMQÅǗǺẤẾỖĢȘŅ" {
		x0, y0, x1, y1 := bounds(weave(letter, 1))
		if x0 < m-1e-9 || y0 < m-1e-9 || x1 > S-m+1e-9 || y1 > S-m+1e-9 {
			t.Errorf("%q reaches %.2f,%.2f to %.2f,%.2f: outside the frame", letter, x0, y0, x1, y1)
		}
	}
	_, u0, _, u1 := bounds(weave('U', 1))
	_, v0, _, v1 := bounds(weave('Ǘ', 1))
	if v0 >= u0 || v1 > S-m+1e-9 || math.Abs((v1-v0)-(u1-u0)) < 0.1 {
		t.Errorf("Ǘ stands from %.3f to %.3f and U from %.3f to %.3f: want it lowered to fit, its accents kept", v0, v1, u0, u1)
	}
}

// seat moves a letter's span to stand between the frame's edges, as little
// as will do, and says when it is too long to.
func TestSeat(t *testing.T) {
	for _, c := range []struct {
		lo, hi, from, to float64
		shift            float64
		ok               bool
	}{
		{1, 3, 0.28, 3.72, 0, true},           // inside: left alone
		{0.23, 3, 0.28, 3.72, 0.05, true},     // a tail below: raised
		{1.02, 4.07, 0.28, 3.72, -0.35, true}, // accents above: lowered
		{0.1, 3.9, 0.28, 3.72, 0, false},      // longer than the frame: no seat
	} {
		shift, ok := seat(c.lo, c.hi, c.from, c.to)
		if ok != c.ok || (ok && math.Abs(shift-c.shift) > 1e-9) {
			t.Errorf("seat(%g, %g, %g, %g) = %g, %v; want %g, %v", c.lo, c.hi, c.from, c.to, shift, ok, c.shift, c.ok)
		}
	}
}

// The vine passes over the letter and under it in turn: of the stretches
// where it lies on the letter, neighbours never agree.
func TestInitialVineGoesOverAndUnderInTurn(t *testing.T) {
	woven := 0
	for _, letter := range "HBOM" {
		for seed := uint32(1); seed <= 8; seed++ {
			v := weave(letter, seed)
			if len(v.runs) < 2 {
				continue
			}
			woven++
			for i := 1; i < len(v.runs); i++ {
				if v.runs[i].over == v.runs[i-1].over {
					t.Errorf("%q seed %d: crossings %d and %d both pass over=%v", letter, seed, i-1, i, v.runs[i].over)
				}
			}
			for _, rn := range v.runs {
				if !v.inside(v.vine[rn.from]) || !v.inside(v.vine[rn.to]) {
					t.Errorf("%q seed %d: a crossing %d to %d that is not on the letter", letter, seed, rn.from, rn.to)
				}
			}
		}
	}
	if woven == 0 {
		t.Fatal("no vine crosses its letter twice")
	}
}

// Nothing but the vine is drawn across the letter: a flower's centre and
// every point found for a leaf's midrib lie off the outline. Every letter
// has a gap that takes a flower.
func TestInitialFlowersAndLeavesKeepOffTheLetter(t *testing.T) {
	for _, letter := range "HOBAIW" {
		for seed := uint32(1); seed <= 4; seed++ {
			v := weave(letter, seed)
			if len(v.blooms) == 0 {
				t.Errorf("%q seed %d: no flower in any gap", letter, seed)
			}
			if len(v.blooms) > 4 {
				t.Errorf("%q seed %d: %d flowers, more than four", letter, seed, len(v.blooms))
			}
			for _, b := range v.blooms {
				if v.inside(b.at) {
					t.Errorf("%q seed %d: a flower at %v is on the letter", letter, seed, b.at)
				}
			}
			for _, l := range v.leaves {
				for _, p := range l.rib {
					if v.inside(p) {
						t.Errorf("%q seed %d: a leaf reaches %v on the letter", letter, seed, p)
					}
				}
			}
		}
	}
}

// An opacity is written so the page reads it as that opacity: one that
// rounds to nothing is "0", not the empty string, which SVG reads as
// opaque and which lifted a blotch of the ground clean out of some tiles.
func TestOpacityIsNeverEmpty(t *testing.T) {
	for v, want := range map[float64]string{0: "0", 0.004: "0", 0.006: ".01", 0.5: ".5", 1: "1"} {
		if got := opacity(v); got != want {
			t.Errorf("opacity(%g) = %q, want %q", v, got, want)
		}
	}
	for _, letter := range "BHÉ" {
		for seed := uint32(1); seed <= 6; seed++ {
			if bytes.Contains(initial(t, letter, seed), []byte(`opacity=""`)) {
				t.Errorf("%q seed %d: a mark with an empty opacity", letter, seed)
			}
		}
	}
}
