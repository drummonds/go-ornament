package main

import (
	"bytes"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	ornament "git.bytestone.uk/hum3/go-ornament"
	"git.bytestone.uk/hum3/go-ornament/internal/examples"
)

const index = "../../index.md"

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func page(t *testing.T) string {
	t.Helper()
	p, err := write(index, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEveryPictureIsShownBesideItsCode(t *testing.T) {
	p := page(t)
	for name, pictures := range specimens() {
		code, err := examples.Source(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(code, "package ") || !strings.Contains(p, "```go\n"+code+"```") {
			t.Errorf("%s: its source is not on the page", name)
		}
		for _, pic := range pictures {
			for i := range pic.masks {
				if !strings.Contains(p, "url("+pic.file(i)+")") {
					t.Errorf("%s is not shown", pic.file(i))
				}
			}
		}
	}
}

func TestMotifKindsAreListedSorted(t *testing.T) {
	var got []string
	for line := range strings.Lines(kinds()) {
		got = append(got, strings.Trim(line, "- `\n"))
	}
	want := ornament.Kinds()
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("kinds = %v, want %v", got, want)
	}
	if !strings.Contains(page(t), kinds()) {
		t.Error("the page does not list them")
	}
}

func TestTheInitialsSecondInkIsCopper(t *testing.T) {
	p := page(t)
	for _, want := range []string{
		`class="ink second" style="mask-image: url(initial-second.svg)"`,
		".ornament .second { background-color: var(--second); }",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}

func TestBothSchemesCarryTheirColours(t *testing.T) {
	p := page(t)
	light := "--ground: #fefdfb; --text: #0f1953; --draw: #2151bb; --second: #b4662f;"
	dark := "--ground: #070d25; --text: #d8e6f9; --draw: #99c0f8; --second: #eea471;"
	for _, want := range []string{
		":root, .light { " + light,
		"@media (prefers-color-scheme: dark) {\n  :root { " + dark,
		".dark { " + dark,
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}

func TestTheComparisonShowsBothSchemes(t *testing.T) {
	c, err := comparison(specimens())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`class="light"`, `class="dark"`} {
		if !strings.Contains(c, want) {
			t.Errorf("no %s", want)
		}
	}
	for _, mask := range []string{"url(initial.svg)", "url(tile-1.svg)"} {
		if strings.Count(c, mask) != 2 {
			t.Errorf("%s is not shown in both", mask)
		}
	}
}

func TestAnUnknownOrMissingMarkFails(t *testing.T) {
	prose := read(t, index)
	for name, bad := range map[string]string{
		"unknown":       prose + "\n<!-- example: nothing -->\n",
		"missing":       strings.Replace(prose, "<!-- example: frame -->", "", 1),
		"no kinds":      strings.Replace(prose, "<!-- kinds -->", "", 1),
		"no comparison": strings.Replace(prose, "<!-- comparison -->", "", 1),
		"malformed":     prose + "\n<!-- example: Frame -->\n",
	} {
		if _, err := expand(bad, specimens()); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// snapshot is every file the build wrote, by name.
func snapshot(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, e := range entries {
		files[e.Name()] = []byte(read(t, filepath.Join(dir, e.Name())))
	}
	return files
}

func TestBuildWritesTheSameSiteTwice(t *testing.T) {
	if _, err := exec.LookPath("task-plus"); err != nil {
		t.Skip("task-plus is not on PATH")
	}
	var sites [2]map[string][]byte
	for i := range sites {
		dir := t.TempDir()
		if err := build(index, dir); err != nil {
			t.Fatal(err)
		}
		sites[i] = snapshot(t, dir)
	}
	for _, name := range []string{"index.html", "favicon.svg", "margin.svg", "initial-second.svg"} {
		if sites[0][name] == nil {
			t.Errorf("%s is not written", name)
		}
	}
	for name, b := range sites[0] {
		if !bytes.Equal(b, sites[1][name]) {
			t.Errorf("%s differs between builds", name)
		}
	}
	out := string(sites[0]["index.html"])
	code, err := examples.Source("vine")
	if err != nil {
		t.Fatal(err)
	}
	// the renderer escapes quotes as &quot; where html.EscapeString has &#34;
	if !strings.Contains(html.UnescapeString(out), code) {
		t.Error("the rendered page lacks the vine's code")
	}
	if !strings.Contains(out, `href="favicon.svg"`) || strings.Contains(out, "../") {
		t.Error("the page's links leave the site")
	}
}
