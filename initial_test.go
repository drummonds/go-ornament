package ornament

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

func initial(t *testing.T, letter rune, seed uint32) []byte {
	t.Helper()
	svg, ok := Initial(letter, seed)
	if !ok {
		t.Fatalf("no initial for %q", letter)
	}
	return svg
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
		if _, ok := Initial(c.letter, 1); ok != c.want {
			t.Errorf("Initial(%q) drawn = %v, want %v", c.letter, ok, c.want)
		}
	}
}

// A square tile, well formed, in the one ink the page's mask reads, with
// the port's notice.
func TestInitialIsATileInOneInk(t *testing.T) {
	for _, letter := range "AOTÉ" {
		svg := initial(t, letter, 7)
		if !strings.Contains(string(svg), `viewBox="0 0 40 40"`) {
			t.Errorf("%q: not a tile 40 mm square", letter)
		}
		if !strings.Contains(string(svg), "Kevin Raymond") {
			t.Errorf("%q: the drawing does not credit florilegium", letter)
		}
		dec := xml.NewDecoder(bytes.NewReader(svg))
		for {
			tok, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("%q: %v", letter, err)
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
					t.Fatalf("%q: <%s %s=%q>: not the ink", letter, el.Name.Local, a.Name.Local, a.Value)
				}
			}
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
