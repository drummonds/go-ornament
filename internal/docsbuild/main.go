// Command docsbuild writes the docs page: it runs each example for its
// picture, puts the picture and the example's source where index.md marks
// it, and has task-plus render the result into the docs directory.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	ornament "git.bytestone.uk/hum3/go-ornament"
	"git.bytestone.uk/hum3/go-ornament/internal/examples"
)

// A picture is one drawing on the page: its masks, the second (when there
// is one) in the second ink.
type picture struct {
	name  string
	masks [][]byte
}

// specimens are the pictures of each example, by the name index.md marks.
func specimens() map[string][]picture {
	var tiles []picture
	for i, t := range examples.Tiles() {
		tiles = append(tiles, picture{fmt.Sprintf("tile-%d", i+1), [][]byte{t}})
	}
	ink, second := examples.Initial()
	return map[string][]picture{
		"margin":  {{"margin", [][]byte{examples.Margin()}}},
		"tiles":   tiles,
		"frame":   {{"frame", [][]byte{examples.Frame()}}},
		"initial": {{"initial", [][]byte{ink, second}}},
		"vine":    {{"vine", [][]byte{examples.Vine()}}},
	}
}

// file is the name of a picture's i-th mask.
func (p picture) file(i int) string {
	if i == 0 {
		return p.name + ".svg"
	}
	return p.name + "-second.svg"
}

var viewBox = regexp.MustCompile(`viewBox="0 0 ([0-9.]+) ([0-9.]+)"`)

// html shows the picture's masks, one over another, each filled with its
// ink by the page's CSS.
func (p picture) html() (string, error) {
	box := viewBox.FindSubmatch(p.masks[0])
	if box == nil {
		return "", fmt.Errorf("%s: no viewBox", p.name)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="ornament %s" style="aspect-ratio: %s / %s">`, p.name, box[1], box[2])
	for i := range p.masks {
		class := "ink"
		if i > 0 {
			class = "ink second"
		}
		fmt.Fprintf(&b, `<div class="%s" style="mask-image: url(%s)"></div>`, class, p.file(i))
	}
	b.WriteString("</div>")
	return b.String(), nil
}

func row(pictures []picture) (string, error) {
	var b strings.Builder
	for _, p := range pictures {
		h, err := p.html()
		if err != nil {
			return "", err
		}
		b.WriteString(h + "\n")
	}
	return b.String(), nil
}

// specimen is an example's pictures beside its code.
func specimen(name string, pictures []picture) (string, error) {
	drawn, err := row(pictures)
	if err != nil {
		return "", err
	}
	code, err := examples.Source(name)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("<div class=\"specimen %s\">\n<div class=\"drawn\">\n%s</div>\n<div class=\"code\">\n\n```go\n%s```\n\n</div>\n</div>", name, drawn, code), nil
}

// comparison is an initial and a tile on the light ground and on the dark.
func comparison(all map[string][]picture) (string, error) {
	drawn, err := row([]picture{all["initial"][0], all["tiles"][0]})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("<div class=\"comparison\">\n<div class=\"light\">\n%s</div>\n<div class=\"dark\">\n%s</div>\n</div>", drawn, drawn), nil
}

func kinds() string {
	var b strings.Builder
	for _, k := range slices.Sorted(slices.Values(ornament.Kinds())) {
		fmt.Fprintf(&b, "- `%s`\n", k)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

var marker = regexp.MustCompile(`(?m)^<!-- (example: ([a-z]+)|kinds|comparison) -->$`)

// stray is a comment that looks meant as a mark and is not one.
var stray = regexp.MustCompile(`<!--\s*(?i:example|kinds|comparison)[^>]*-->`)

// expand puts the specimens, the motif kinds and the comparison where the
// prose marks them. Every example, the kinds and the comparison must be
// marked, and every mark known.
func expand(prose string, all map[string][]picture) (string, error) {
	var failed error
	used := map[string]bool{}
	out := marker.ReplaceAllStringFunc(prose, func(m string) string {
		sub := marker.FindStringSubmatch(m)
		var s string
		var err error
		switch {
		case sub[1] == "kinds":
			s = kinds()
		case sub[1] == "comparison":
			s, err = comparison(all)
		case all[sub[2]] == nil:
			err = fmt.Errorf("index.md marks an unknown example %q", sub[2])
		default:
			used[sub[2]] = true
			s, err = specimen(sub[2], all[sub[2]])
		}
		if err != nil {
			failed = err
		}
		return s
	})
	for _, m := range []string{"<!-- kinds -->", "<!-- comparison -->"} {
		if !strings.Contains(prose, m) && failed == nil {
			failed = fmt.Errorf("index.md lacks %s", m)
		}
	}
	if m := stray.FindString(out); m != "" && failed == nil {
		failed = fmt.Errorf("index.md has a mark that is not understood: %s", m)
	}
	for name := range all {
		if !used[name] && failed == nil {
			failed = fmt.Errorf("index.md does not mark the example %q", name)
		}
	}
	return out, failed
}

// write puts the pictures in dir and returns the page's markdown.
func write(index, dir string) (string, error) {
	prose, err := os.ReadFile(index)
	if err != nil {
		return "", err
	}
	all := specimens()
	page, err := expand(string(prose), all)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	for _, pictures := range all {
		for _, p := range pictures {
			for i, mask := range p.masks {
				if err := os.WriteFile(filepath.Join(dir, p.file(i)), mask, 0o644); err != nil {
					return "", err
				}
			}
		}
	}
	return page, nil
}

func taskPlus(dir string, args ...string) error {
	cmd := exec.Command("task-plus", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stdout, os.Stderr
	return cmd.Run()
}

// build writes the site into dir from the prose in index.
func build(index, dir string) error {
	page, err := write(index, dir)
	if err != nil {
		return err
	}
	// Rendered away from the repository: beside the root index.md,
	// md2html would take it for a page below a landing page.
	tmp, err := os.MkdirTemp("", "docsbuild")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := os.WriteFile(filepath.Join(tmp, "index.md"), []byte(page), 0o644); err != nil {
		return err
	}
	if err := taskPlus(tmp, "md2html", "--file", "index.md", "--dst", "out", "--project", "go-ornament", "--rebuild"); err != nil {
		return fmt.Errorf("task-plus md2html: %w", err)
	}
	html, err := os.ReadFile(filepath.Join(tmp, "out", "index.html"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), html, 0o644); err != nil {
		return err
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if err := taskPlus(tmp, "favicon", "--dir", ".", "--output", abs, "--text", "OR", "--color", "#2151bb"); err != nil {
		return fmt.Errorf("task-plus favicon: %w", err)
	}
	return nil
}

func main() {
	if err := build("index.md", "docs"); err != nil {
		fmt.Fprintln(os.Stderr, "docsbuild:", err)
		os.Exit(1)
	}
}
