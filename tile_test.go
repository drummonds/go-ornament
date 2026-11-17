package ornament

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"
)

// The same seed draws the same tile, byte for byte.
func TestTileIsDeterministic(t *testing.T) {
	if !bytes.Equal(Tile(5), Tile(5)) {
		t.Error("two tiles from seed 5 differ")
	}
}

// Different seeds grow different centres, but the corners are the set's:
// identical on every tile, so any four tiles meeting complete the flower.
func TestTileVariesAtTheCentreNotTheCorners(t *testing.T) {
	a, b := Tile(5), Tile(6)
	if bytes.Equal(a, b) {
		t.Fatal("seeds 5 and 6 draw the same tile")
	}
	ca, cb := groups(t, a, "corner"), groups(t, b, "corner")
	if len(ca) != 4 || len(cb) != 4 {
		t.Fatalf("%d and %d corner groups, want 4", len(ca), len(cb))
	}
	for i := range ca {
		if ca[i] != cb[i] {
			t.Errorf("corner %d differs between seeds 5 and 6", i)
		}
	}
	if x, y := groups(t, a, "centre"), groups(t, b, "centre"); len(x) != 1 || len(y) != 1 {
		t.Fatalf("%d and %d centre groups, want 1", len(x), len(y))
	} else if x[0] == y[0] {
		t.Error("the centres of seeds 5 and 6 are the same")
	}
}

// A tile is a square, well-formed, in one ink like the margin, and no
// heavier than a photograph (about 30 KB gzipped).
func TestTileIsASquareInOneInk(t *testing.T) {
	svg := Tile(1)
	var doc svgDoc
	if err := xml.Unmarshal(svg, &doc); err != nil {
		t.Fatalf("not well-formed: %v", err)
	}
	f := strings.Fields(doc.ViewBox)
	if len(f) != 4 || f[2] != f[3] {
		t.Errorf("viewBox %q: not square", doc.ViewBox)
	}
	assertOneInk(t, svg)
	if len(svg) > 128<<10 {
		t.Errorf("%d bytes: too heavy for a tile", len(svg))
	}
}

// groups is the text of each <g class="name"> ... </g> in svg, in order.
func groups(t *testing.T, svg []byte, name string) []string {
	t.Helper()
	var out []string
	s := string(svg)
	open := `<g class="` + name + `">`
	for {
		i := strings.Index(s, open)
		if i < 0 {
			return out
		}
		s = s[i+len(open):]
		j := strings.Index(s, "</g>")
		if j < 0 {
			t.Fatalf("<g class=%q> never closed", name)
		}
		out = append(out, s[:j])
		s = s[j:]
	}
}

// assertOneInk fails unless every mark is currentColor, a lift (black) or none.
func assertOneInk(t *testing.T, svg []byte) {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader(svg))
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

// The frame is the tile without its centre (story 207): the set's four
// corners, as every tile has them, and nothing else.
func TestFrameIsTheTilesCornersAndNoCentre(t *testing.T) {
	frame := Frame()
	if !bytes.Equal(frame, Frame()) {
		t.Error("two frames differ")
	}
	cf, ct := groups(t, frame, "corner"), groups(t, Tile(5), "corner")
	if len(cf) != 4 {
		t.Fatalf("%d corner groups, want 4", len(cf))
	}
	for i := range cf {
		if cf[i] != ct[i] {
			t.Errorf("corner %d is not the tile's", i)
		}
	}
	if c := groups(t, frame, "centre"); len(c) != 0 {
		t.Errorf("%d centre groups, want none", len(c))
	}
	var doc svgDoc
	if err := xml.Unmarshal(frame, &doc); err != nil {
		t.Fatalf("not well-formed: %v", err)
	}
	assertOneInk(t, frame)
}
