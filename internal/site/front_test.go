package site

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/internal/index"
	"git.bytestone.uk/hum3/life-weaver/internal/kin"
	"git.bytestone.uk/hum3/life-weaver/person"
)

// The front page opens with the featured life: Ada, the fixture's
// best-recorded person (portrait and bio), with her portrait, lifespan and
// summary, linked to her page, and her family as a tree a generation a row.
func TestFrontPageFeaturesALife(t *testing.T) {
	out := build(t)
	idx := read(t, filepath.Join(out, "index.html"))
	wantAll(t, "index.html", idx,
		`class="featured"`, `data-featured="0"`,
		`<h1><a href="0/">Ada Example</a></h1>`,
		`src="0/photo.jpg"`, "14 October 1894", "An example engineer.",
		`class="tree"`,
		"<h3>Grandparents</h3>", `href="6/"`, "Grace", "1830–1901",
		"<h3>Parents</h3>", `href="1/"`, "Malcolm Example", `href="2/"`, "Geraldine",
		"<h3>Ada</h3>", `class="self"`, `class="sibling"`, `href="3/"`, "Jean", `class="spouse"`, `href="4/"`, "Hugh",
		"<h3>Children</h3>", `href="5/"`, "Ann Other",
	)
	// a generation a row, in order
	for i, row := range []string{"Grandparents", "Parents", "Ada", "Children"} {
		if n := strings.Count(idx, "<h3>"+row+"</h3>"); n != 1 {
			t.Errorf("%d %s rows, want 1", n, row)
		}
		if i > 0 && strings.Index(idx, "<h3>"+row+"</h3>") < strings.Index(idx, "<h3>"+[]string{"Grandparents", "Parents", "Ada", "Children"}[i-1]+"</h3>") {
			t.Errorf("%s row out of order", row)
		}
	}
	if strings.Index(idx, `class="self"`) > strings.Index(idx, `class="sibling"`) {
		t.Error("Jean (1896) before Ada (1894): the row is in birth order")
	}
	if strings.Contains(idx, `class="people"`) {
		t.Error("index.html still lists everyone; the search box replaces the list")
	}
}

func TestFrontPageCountsLivesAndOffersSearch(t *testing.T) {
	out := build(t)
	idx := read(t, filepath.Join(out, "index.html"))
	wantAll(t, "index.html", idx,
		"<strong>7</strong> lives", `class="slogan"`,
		`<input type="search" id="q"`, `id="results"`, `<dialog id="kinship"`,
		`src="wasm_exec.js"`, `kinship.wasm`,
	)
	for _, asset := range []string{"kin.json", "names/ad.json", "names/ex.json", "names/ot.json", "names/hu.json"} {
		if _, err := os.Stat(filepath.Join(out, asset)); err != nil {
			t.Errorf("%s missing", asset)
		}
	}
}

func TestThousands(t *testing.T) {
	for _, c := range []struct {
		n    int
		want string
	}{{1, "1"}, {6, "6"}, {1234567, "1,234,567"}, {20000000000, "20,000,000,000"}} {
		if got := thousands(c.n); got != c.want {
			t.Errorf("thousands(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

// The shards hold everyone under each word of their name, as index.Shards
// lays them out, with years and summary to list a match by.
func TestFrontPageWritesTheNameShards(t *testing.T) {
	out := build(t)
	var ex []index.Entry
	if err := json.Unmarshal([]byte(read(t, filepath.Join(out, "names", "ex.json"))), &ex); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range ex {
		got = append(got, e.Name)
	}
	if want := "Ada Example,Geraldine Example,Grace Example,Jean Example,Malcolm Example"; strings.Join(got, ",") != want {
		t.Errorf("names/ex.json = %v, want %s", got, want)
	}
	if ex[0].ID != 0 || ex[0].Years != "1894–1978" || ex[0].Summary != "An example engineer." || ex[0].Short != "Ada" {
		t.Errorf("Ada's entry %+v", ex[0])
	}
}

// kin.json holds everyone's recorded ties, from which the page finds the chain to the featured life.
func TestFrontPageWritesTheTies(t *testing.T) {
	out := build(t)
	var ties kin.Ties
	if err := json.Unmarshal([]byte(read(t, filepath.Join(out, "kin.json"))), &ties); err != nil {
		t.Fatal(err)
	}
	if len(ties) != 7 {
		t.Errorf("%d people in kin.json, want 7", len(ties))
	}
	if ada := ties[0]; ada.Name != "Ada" || ada.Years != "1894–1978" || len(ada.Parents) != 2 || len(ada.Spouses) != 1 || ada.Spouses[0] != 4 {
		t.Errorf("Ada's ties %+v", ada)
	}
	chain, ok := kin.Chain(ties, 5, 2) // Ann to her grandmother
	if !ok || len(chain) != 3 {
		t.Errorf("chain Ann → Geraldine = %+v, %v", chain, ok)
	}
}

// Feature picks the life the front page opens with: written up (a
// portrait and a bio) with the most kin, else the most kin, then the lowest id.
func TestFeature(t *testing.T) {
	for _, c := range []struct {
		name    string
		records map[string]string
		want    string
	}{
		{"written up beats connected", map[string]string{
			"0/00": "name: A\n",
			"0/01": "name: B\nbio: a life\nportrait: files/b.jpg\n",
			"0/02": "name: C\nparents: [0]\n",
			"0/03": "name: D\nparents: [0]\n",
		}, "1"},
		{"a bio without a portrait is not written up", map[string]string{
			"0/00": "name: A\n",
			"0/01": "name: B\nbio: a life\n",
			"0/02": "name: C\nparents: [0]\n",
		}, "0"},
		{"most kin among the written up", map[string]string{
			"0/00": "name: A\nbio: a life\nportrait: files/a.jpg\n",
			"0/01": "name: B\nbio: a life\nportrait: files/b.jpg\n",
			"0/02": "name: C\nparents: [1]\n",
		}, "1"},
		{"most kin when no one is written up", map[string]string{
			"0/00": "name: A\n",
			"0/01": "name: B\n",
			"0/02": "name: C\nparents: [0, 1]\n",
			"0/03": "name: D\nparents: [0, 1]\n",
		}, "2"}, // A and B have two children each; C and D have two parents and a sibling: three ties. C, the lower id of those
		{"lowest id of equals", map[string]string{
			"0/00": "name: A\n",
			"0/01": "name: B\n",
		}, "0"},
	} {
		people := filepath.Join(t.TempDir(), "people")
		for dir, yaml := range c.records {
			if err := os.MkdirAll(filepath.Join(people, dir), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(people, dir, "person.yaml"), []byte(yaml), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		reg, err := person.Load(people)
		if err != nil {
			t.Fatal(err)
		}
		if got := Feature(reg); got.ID.String() != c.want {
			t.Errorf("%s: Feature() = %s (%s), want %s", c.name, got.ID, got.Name, c.want)
		}
	}
}

// The build writes the floral margin (story 009) beside the front page, and
// the front page's stylesheet places it down both sides on wide screens, in
// the link ink, and not in print. The body carries the class the stylesheet
// hangs it on, so only the front page is decorated.
func TestFrontPageHasFloralMargins(t *testing.T) {
	out := build(t)
	svg := read(t, filepath.Join(out, "margin.svg"))
	wantAll(t, "margin.svg", svg, "<svg", "viewBox", "<path ")
	idx := read(t, filepath.Join(out, "index.html"))
	wantAll(t, "index.html", idx, `<body class="front">`)
	css := read(t, filepath.Join(out, "style.css"))
	wantAll(t, "style.css", css, "url(margin.svg)", "@media (min-width: 70rem)", "@media print", "var(--link)")
	person := read(t, filepath.Join(out, "0", "index.html"))
	if strings.Contains(person, `<body class="front">`) {
		t.Error("a person page is decorated; the front page only")
	}
}
