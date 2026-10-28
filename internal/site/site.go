// Package site renders a Register as a static site: the front page at /
// (the featured life, the search), a page per person at /<id>/, and under it the person's photographs, documents
// (Markdown documents rendered as pages at /<id>/<name>/) and a page per
// held item (/<id>/items/<item>/) with its renditions.
package site

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"git.bytestone.uk/hum3/life-weaver/person"
)

//go:embed templates
var files embed.FS

var tmpl = template.Must(template.ParseFS(files, "templates/*.html"))

var md = goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Typographer))

// Build writes the site for reg into out. File paths in the records are
// resolved against each person's directory. What the build leaves off a
// page, an item with no renditions, it reports on log.
func Build(reg *person.Register, out string, log io.Writer) error {
	if log == nil {
		log = io.Discard
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for _, name := range []string{"style.css", "favicon.svg"} {
		b, _ := files.ReadFile("templates/" + name)
		if err := os.WriteFile(filepath.Join(out, name), b, 0o644); err != nil {
			return err
		}
	}
	if err := render(filepath.Join(out, "index.html"), "index.html", front(reg)); err != nil {
		return err
	}
	if err := writeSearch(reg, out); err != nil {
		return err
	}
	for _, p := range reg.People {
		if err := buildPerson(reg, p, filepath.Join(out, p.ID.String()), log); err != nil {
			return fmt.Errorf("%s: %w", p.ID, err)
		}
	}
	return nil
}

type personPage struct {
	P         *person.Person
	Family    person.Family
	Portrait  string // the published portrait, relative to the page; "" for none
	Bio       template.HTML
	Albums    []albumView
	Items     []itemView
	Resources []resourceView
	Sources   []template.HTML
}

type albumView struct {
	Title  string
	Photos []photoView
}

type photoView struct {
	Src, Caption, Credit string
}

type resourceView struct {
	Title, Href, Kind, Note string
}

type documentPage struct {
	Title string
	P     *person.Person
	Body  template.HTML
}

type itemPage struct {
	P    *person.Person
	Item itemView
}

func buildPerson(reg *person.Register, p *person.Person, dir string, log io.Writer) error {
	root := p.Dir
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	page := personPage{P: p, Family: reg.Family(p)}
	if p.Portrait != "" {
		name, err := publish(root, p.Portrait, dir)
		if err != nil {
			return err
		}
		page.Portrait = name
	}
	bio, err := markdown(p.Bio)
	if err != nil {
		return err
	}
	page.Bio = bio
	for _, s := range p.Sources {
		h, err := markdown(s)
		if err != nil {
			return err
		}
		page.Sources = append(page.Sources, h)
	}
	for _, a := range p.Albums {
		av := albumView{Title: a.Title}
		for _, ph := range a.Photos {
			name, err := publish(root, ph.File, dir)
			if err != nil {
				return err
			}
			av.Photos = append(av.Photos, photoView{Src: name, Caption: ph.Caption, Credit: ph.Credit})
		}
		page.Albums = append(page.Albums, av)
	}
	items, skipped, err := heldItems(root, dir)
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.SupersededBy == nil {
			page.Items = append(page.Items, it)
		}
		if err := render(filepath.Join(dir, "items", it.ID.String(), "index.html"), "item.html", itemPage{P: p, Item: it}); err != nil {
			return fmt.Errorf("item %s: %w", it.ID, err)
		}
	}
	for _, id := range skipped {
		_, _ = fmt.Fprintf(log, "%s: item %s has no renditions; left off the page\n", p.ID, id)
	}
	for _, r := range p.Resources {
		rv := resourceView{Title: r.Title, Note: r.Note}
		info, err := os.Stat(filepath.Join(root, r.File))
		if err != nil {
			return err
		}
		if info.IsDir() {
			name, err := publishDir(root, r.File, dir)
			if err != nil {
				return err
			}
			rv.Href, rv.Kind = name+"/", "web page"
		} else if strings.EqualFold(filepath.Ext(r.File), ".md") {
			slug := strings.TrimSuffix(filepath.Base(r.File), filepath.Ext(r.File))
			if err := buildDocument(p, r, filepath.Join(root, r.File), filepath.Join(dir, slug)); err != nil {
				return err
			}
			rv.Href, rv.Kind = slug+"/", "web page"
		} else {
			name, err := publish(root, r.File, dir)
			if err != nil {
				return err
			}
			rv.Href, rv.Kind = name, kind(name)
		}
		page.Resources = append(page.Resources, rv)
	}
	return render(filepath.Join(dir, "index.html"), "person.html", page)
}

func buildDocument(p *person.Person, r person.Resource, src, dir string) error {
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	body, err := markdown(string(raw))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return render(filepath.Join(dir, "index.html"), "document.html", documentPage{Title: r.Title, P: p, Body: body})
}

var kinds = map[string]string{
	".pdf": "PDF", ".pptx": "PowerPoint", ".docx": "Word", ".html": "web page",
	".jpg": "photograph", ".jpeg": "photograph", ".png": "image", ".mp4": "video",
}

func kind(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	if k, ok := kinds[ext]; ok {
		return k
	}
	return strings.ToUpper(strings.TrimPrefix(ext, "."))
}

// publish copies root/file into dir under its own base name and returns that name.
func publish(root, file, dir string) (string, error) {
	name := filepath.Base(file)
	b, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		return "", err
	}
	return name, os.WriteFile(filepath.Join(dir, name), b, 0o644)
}

// publishDir copies the directory root/file, a web page with its own
// index.html and assets, into dir under its base name and returns that name.
func publishDir(root, file, dir string) (string, error) {
	name := filepath.Base(file)
	dst := filepath.Join(dir, name)
	if err := os.RemoveAll(dst); err != nil {
		return "", err
	}
	return name, os.CopyFS(dst, os.DirFS(filepath.Join(root, file)))
}

func markdown(src string) (template.HTML, error) {
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}

func render(path, name string, data any) error {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
