package site

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/person"
)

func build(t *testing.T) string {
	t.Helper()
	out, _ := buildLogged(t)
	return out
}

// buildLogged builds the fixture site and returns what the build reported.
func buildLogged(t *testing.T) (string, string) {
	t.Helper()
	reg, err := person.Load("testdata/site/people")
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	var log bytes.Buffer
	if err := Build(reg, out, &log); err != nil {
		t.Fatal(err)
	}
	return out, log.String()
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantAll(t *testing.T, name, body string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(body, w) {
			t.Errorf("%s lacks %q", name, w)
		}
	}
}

func TestBuildIndex(t *testing.T) {
	out := build(t)
	idx := read(t, filepath.Join(out, "index.html"))
	wantAll(t, "index.html", idx, `href="0/"`, `href="1/"`, "Ada Example", "1894", "1978")
	for _, asset := range []string{"style.css", "favicon.svg"} {
		if _, err := os.Stat(filepath.Join(out, asset)); err != nil {
			t.Errorf("%s missing", asset)
		}
	}
	wantAll(t, "index.html", idx, `<link rel="icon" href="favicon.svg">`)
}

func TestBuildPersonPage(t *testing.T) {
	out := build(t)
	page := read(t, filepath.Join(out, "0", "index.html"))
	wantAll(t, "0/index.html", page,
		"<title>Ada Example</title>",
		"14 October 1894", "Errol",
		"25 December 1978", "Burgess Hill",
		"Example Castle",
		`href="../1/"`, "Malcolm Example",
		"<strong>engineer</strong>",
		`href="talk/"`, "Talk script",
		`href="talk.pdf"`, "Slides",
		`src="photo.jpg"`, "Ada as a baby", "© Example Family",
		`<img class="portrait" src="photo.jpg"`,
		`href="https://en.wikipedia.org/wiki/Example"`,
		"A book.",
	)
	if strings.Contains(page, `class="family"`) {
		t.Error("0/index.html has a Family section; the facts panel already lists the family")
	}
	father := read(t, filepath.Join(out, "1", "index.html"))
	wantAll(t, "1/index.html", father, `href="../0/"`, ">Ada<") // the facts panel uses the short form
	if strings.Contains(father, `class="portrait"`) {
		t.Error("1/index.html has a portrait though the record names none")
	}
}

// A portrait the record names but the archive lacks fails the build, like any file.
func TestBuildMissingPortrait(t *testing.T) {
	people := filepath.Join(t.TempDir(), "people")
	if err := os.MkdirAll(filepath.Join(people, "0/00"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(people, "0/00/person.yaml"), []byte("name: A\nportrait: files/face.jpg\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reg, err := person.Load(people)
	if err != nil {
		t.Fatal(err)
	}
	err = Build(reg, t.TempDir(), io.Discard)
	if err == nil || !strings.Contains(err.Error(), "face.jpg") {
		t.Errorf("Build() error = %v, want one naming the missing portrait", err)
	}
}

func TestBuildCopiesFiles(t *testing.T) {
	out := build(t)
	for _, f := range []struct{ src, dst string }{
		{"testdata/site/people/0/00/files/talk.pdf", "0/talk.pdf"},
		{"testdata/site/people/0/00/files/photo.jpg", "0/photo.jpg"},
	} {
		src, _ := os.ReadFile(f.src)
		dst, err := os.ReadFile(filepath.Join(out, f.dst))
		if err != nil {
			t.Errorf("%s: %v", f.dst, err)
			continue
		}
		if !bytes.Equal(src, dst) {
			t.Errorf("%s differs from %s", f.dst, f.src)
		}
	}
}

func TestBuildRendersMarkdownResource(t *testing.T) {
	out := build(t)
	talk := read(t, filepath.Join(out, "0", "talk", "index.html"))
	wantAll(t, "0/talk/index.html", talk, "<title>Talk script</title>", "<h2", "Welcome", `href="../"`, "Ada Example")
}

func TestBuildPublishesDirectoryResource(t *testing.T) {
	out := build(t)
	page := read(t, filepath.Join(out, "0", "index.html"))
	wantAll(t, "0/index.html", page, `href="deck/"`, "Deck", "in the browser")
	for _, f := range []string{"0/deck/index.html", "0/deck/images/x.png"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

func TestBuildTwiceIntoSameDir(t *testing.T) {
	reg, err := person.Load("testdata/site/people")
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	for i := 0; i < 2; i++ {
		if err := Build(reg, out, io.Discard); err != nil {
			t.Fatalf("build %d: %v", i+1, err)
		}
	}
}

func TestBuildMissingFile(t *testing.T) {
	dir := t.TempDir()
	people := filepath.Join(dir, "people")
	if err := os.MkdirAll(people, 0o755); err != nil {
		t.Fatal(err)
	}
	record := "name: A\nresources: [{title: X, file: files/none.pdf}]\n"
	if err := os.MkdirAll(filepath.Join(people, "0/00"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(people, "0/00/person.yaml"), []byte(record), 0o644); err != nil {
		t.Fatal(err)
	}
	reg, err := person.Load(people)
	if err != nil {
		t.Fatal(err)
	}
	err = Build(reg, t.TempDir(), io.Discard)
	if err == nil || !strings.Contains(err.Error(), "none.pdf") {
		t.Errorf("Build() error = %v, want one naming the missing file", err)
	}
}

// The person page shows the held items from their renditions (#40), laid
// out like an album, each linking to the item's own page (#50).
func TestBuildShowsHeldItems(t *testing.T) {
	out, log := buildLogged(t)
	page := read(t, filepath.Join(out, "0", "index.html"))
	wantAll(t, "0/index.html", page,
		`<section class="items">`,
		`href="items/0/"`, `src="items/0/thumb.jpg"`,
		"Four wardens at the railings", "© Example Family, CC BY 4.0",
		`href="items/1/"`, `src="items/1/thumb.jpg"`,
		"Megginch, the lawn", // no description: the caption is what the back says
	)
	for _, back := range []string{"items/0/back/", "items/1/back/"} {
		if strings.Contains(page, back) {
			t.Errorf("0/index.html shows %s: the back belongs on the item page", back)
		}
	}
	if strings.Contains(page, "items/2/") || strings.Contains(page, "No renditions yet") {
		t.Error("0/index.html shows item 2, which has no renditions")
	}
	if i0, i1 := strings.Index(page, "items/0/thumb.jpg"), strings.Index(page, "items/1/thumb.jpg"); i0 > i1 {
		t.Error("0/index.html lists item 1 before item 0: newest should be last")
	}
	if albums, items := strings.Index(page, `<section class="album">`), strings.Index(page, `<section class="items">`); albums > items {
		t.Error("0/index.html puts the items before the albums")
	}
	if !strings.Contains(log, "item 2") {
		t.Errorf("build log %q does not name the skipped item 2", log)
	}
	if strings.Contains(log, "item 0") || strings.Contains(log, "item 1") {
		t.Errorf("build log %q names an item that was shown", log)
	}
	father := read(t, filepath.Join(out, "1", "index.html"))
	if strings.Contains(father, `class="items"`) {
		t.Error("1/index.html has an items section though the person has no items")
	}
}

// The item page holds the front, the back and everything the photo record says (#50).
func TestBuildItemPage(t *testing.T) {
	out := build(t)
	page := read(t, filepath.Join(out, "0", "items", "0", "index.html"))
	wantAll(t, "0/items/0/index.html", page,
		"<title>Four wardens at the railings</title>",
		`href="../../"`, "Ada Example",
		`src="display.jpg"`, `src="back/display.jpg"`,
		"Lady Strange Envelope", "© Example Family, CC BY 4.0", "20261024-1",
		"Date taken", "1939", "about",
		"Photographer", "A. Example", "a relative",
		"ARP 1939", "the back of the print",
		"Item <code>0</code>",
	)
	frontOnly := read(t, filepath.Join(out, "0", "items", "1", "index.html"))
	wantAll(t, "0/items/1/index.html", frontOnly, "<title>Megginch, the lawn</title>", `src="display.jpg"`)
	if strings.Contains(frontOnly, "back/display.jpg") {
		t.Error("0/items/1/index.html shows a back for item 1, which has none")
	}
	if _, err := os.Stat(filepath.Join(out, "0", "items", "2")); err == nil {
		t.Error("0/items/2 built though the item has no renditions")
	}
}

// The latest recipe's renditions are the ones published, copied byte for byte.
func TestBuildPublishesTheLatestRecipe(t *testing.T) {
	out := build(t)
	for _, f := range []struct{ src, dst string }{
		{"testdata/site/people/0/00/renditions/0/2/thumb.jpg", "0/items/0/thumb.jpg"},
		{"testdata/site/people/0/00/renditions/0/2/display.jpg", "0/items/0/display.jpg"},
		{"testdata/site/people/0/00/renditions/0/2/back/thumb.jpg", "0/items/0/back/thumb.jpg"},
		{"testdata/site/people/0/00/renditions/0/2/back/display.jpg", "0/items/0/back/display.jpg"},
		{"testdata/site/people/0/00/renditions/1/1/thumb.jpg", "0/items/1/thumb.jpg"},
	} {
		src, _ := os.ReadFile(f.src)
		dst, err := os.ReadFile(filepath.Join(out, f.dst))
		if err != nil {
			t.Errorf("%s: %v", f.dst, err)
			continue
		}
		if !bytes.Equal(src, dst) {
			t.Errorf("%s differs from %s", f.dst, f.src)
		}
	}
	for _, f := range []string{"0/items/0/recipe.yaml", "0/items/0/back/recipe.yaml", "0/items/2"} {
		if _, err := os.Stat(filepath.Join(out, f)); err == nil {
			t.Errorf("%s published; the recipe is the archive's", f)
		}
	}
}

// The item page lists each side's copies: the master from the bag, named
// by the recipe's sha256 in the payload manifest, with its ppi from
// photo.yaml, and the display, thumbnail and tiny renditions, each with
// its pixel and file size and a link (#58).
func TestBuildItemPageListsCopies(t *testing.T) {
	out := build(t)
	page := read(t, filepath.Join(out, "0", "items", "0", "index.html"))
	wantAll(t, "0/items/0/index.html", page,
		`<table class="copies">`,
		`<th>Master</th>`, `<th>Display</th>`, `<th>Thumbnail</th>`, `<th>Tiny</th>`,
		`<a href="front.tif" download>TIFF</a>`, `4 × 3`, `600 ppi`, `300 B`,
		`<a href="display.jpg">JPEG</a>`, `24 × 16`, `290 B`,
		`<a href="thumb.jpg">JPEG</a>`, `12 × 8`,
		`<a href="tiny.jpg">JPEG</a>`, `6 × 4`,
		`<a href="back.tif" download>TIFF</a>`, `3 × 2`, `300 ppi`, `282 B`,
		`<a href="back/display.jpg">JPEG</a>`, `<a href="back/thumb.jpg">JPEG</a>`, `<a href="back/tiny.jpg">JPEG</a>`,
	)
	frontOnly := read(t, filepath.Join(out, "0", "items", "1", "index.html"))
	wantAll(t, "0/items/1/index.html", frontOnly, `<a href="front.tif" download>TIFF</a>`, `4 × 3`)
	for _, absent := range []string{"ppi", "back.tif", "back/"} {
		if strings.Contains(frontOnly, absent) {
			t.Errorf("0/items/1/index.html holds %q: the record gives no master_ppi and the item has no back", absent)
		}
	}
}

// The masters and every rendition but the recipe are published beside
// the item page, byte for byte (#58).
func TestBuildPublishesTheMasters(t *testing.T) {
	out := build(t)
	for _, f := range []struct{ src, dst string }{
		{"testdata/site/people/0/00/items/0/data/front.tif", "0/items/0/front.tif"},
		{"testdata/site/people/0/00/items/0/data/back.tif", "0/items/0/back.tif"},
		{"testdata/site/people/0/00/renditions/0/2/tiny.jpg", "0/items/0/tiny.jpg"},
		{"testdata/site/people/0/00/renditions/0/2/back/tiny.jpg", "0/items/0/back/tiny.jpg"},
		{"testdata/site/people/0/00/items/1/data/front.tif", "0/items/1/front.tif"},
	} {
		src, _ := os.ReadFile(f.src)
		dst, err := os.ReadFile(filepath.Join(out, f.dst))
		if err != nil {
			t.Errorf("%s: %v", f.dst, err)
			continue
		}
		if !bytes.Equal(src, dst) {
			t.Errorf("%s differs from %s", f.dst, f.src)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "0", "items", "1", "back.tif")); err == nil {
		t.Error("0/items/1/back.tif published though item 1 has no back renditions")
	}
}

// File sizes read as people say them: bytes, then kB and MB to three figures.
func TestFileSize(t *testing.T) {
	for _, c := range []struct {
		n    int64
		want string
	}{{290, "290 B"}, {999, "999 B"}, {8512, "8.5 kB"}, {264359, "264 kB"}, {3136832, "3.1 MB"}, {72834222, "73 MB"}} {
		if got := fileSize(c.n); got != c.want {
			t.Errorf("fileSize(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

// The gallery lists photos first and pages after them, and leaves off a
// copy that a later scan supersedes; the copy's page is still built (#72).
func TestBuildListsPagesAfterPhotosAndLeavesOutSupersededCopies(t *testing.T) {
	out := build(t)
	page := read(t, filepath.Join(out, "0", "index.html"))
	wantAll(t, "0/index.html", page, `href="items/3/"`, `src="items/3/thumb.jpg"`, "Page received from Geraldine Example", `href="items/5/"`)
	if strings.Contains(page, "items/4/") {
		t.Error("0/index.html shows item 4, which item 5 supersedes")
	}
	order := []string{"items/0/thumb.jpg", "items/1/thumb.jpg", "items/5/thumb.jpg", "items/3/thumb.jpg"}
	for i := 1; i < len(order); i++ {
		if strings.Index(page, order[i-1]) > strings.Index(page, order[i]) {
			t.Errorf("0/index.html lists %s before %s; want photos 0, 1, 5 then page 3", order[i], order[i-1])
		}
	}
	if _, err := os.Stat(filepath.Join(out, "0", "items", "4", "index.html")); err != nil {
		t.Error("the superseded copy's page is not built:", err)
	}
}

// A page's item page shows the file as sent and what page.yaml says, and
// links the photos cut from it (#72).
func TestBuildPageItemPage(t *testing.T) {
	out := build(t)
	page := read(t, filepath.Join(out, "0", "items", "3", "index.html"))
	wantAll(t, "0/items/3/index.html", page,
		"<title>Page received from Geraldine Example</title>",
		`src="display.jpg"`, "<figcaption>Page</figcaption>",
		`<a href="page.jpg" download>JPEG</a>`, `24 × 16`, `300 ppi`,
		"<th>Sent by</th>", "Geraldine Example",
		"<th>Received</th>", "2026-10-27",
		"<th>Device</th>", "office copier",
		"<th>As sent</th>", "JPEG at 300 ppi",
		"<th>Photos cut from it</th>", `<a href="../4/">4</a>`,
		"20261027-1",
	)
	for _, absent := range []string{"Front", "Back", "What the back says"} {
		if strings.Contains(page, absent) {
			t.Errorf("0/items/3/index.html says %q: a page has no sides", absent)
		}
	}
}

// A photo cut from a page says so and where; a superseded copy and the
// scan that supersedes it name each other (#72).
func TestBuildItemPageLinksPageAndSupersession(t *testing.T) {
	out := build(t)
	copy := read(t, filepath.Join(out, "0", "items", "4", "index.html"))
	wantAll(t, "0/items/4/index.html", copy,
		"<th>Cut from</th>", `page <a href="../3/">3</a>`, "12–86 mm across, 20–74 mm down",
		"<th>Superseded by</th>", `<a href="../5/">5</a>`,
	)
	scan := read(t, filepath.Join(out, "0", "items", "5", "index.html"))
	wantAll(t, "0/items/5/index.html", scan, "<th>Supersedes</th>", `<a href="../4/">4</a>`)
	for _, absent := range []string{"Cut from", "Superseded by"} {
		if strings.Contains(scan, absent) {
			t.Errorf("0/items/5/index.html says %q", absent)
		}
	}
	plain := read(t, filepath.Join(out, "0", "items", "0", "index.html"))
	for _, absent := range []string{"Cut from", "Supersede"} {
		if strings.Contains(plain, absent) {
			t.Errorf("0/items/0/index.html says %q though item 0 is a plain scan", absent)
		}
	}
}
