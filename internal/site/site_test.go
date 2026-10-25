package site

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/internal/person"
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
	for _, f := range []string{"0/items/0/tiny.jpg", "0/items/0/recipe.yaml", "0/items/0/front.tif", "0/items/2"} {
		if _, err := os.Stat(filepath.Join(out, f)); err == nil {
			t.Errorf("%s published; only thumb and display should be", f)
		}
	}
}
