// Package person is the record of a life: who they were, when and where
// they were born and died, who their family were, and what we hold about
// them (photographs, writings, links). Records are YAML files named by
// their ID; a Register is a directory of them with the family ties
// resolved.
package person

import "git.bytestone.uk/hum3/life-weaver/internal/pid"

// Event is a dated, placed moment in a life.
type Event struct {
	Date  Date   `yaml:"date" json:"date,omitempty"`
	Place string `yaml:"place" json:"place,omitempty"`
}

// Marriage is recorded on one spouse's record and shown on both.
type Marriage struct {
	Spouse pid.ID `yaml:"spouse" json:"spouse"`
	Date   Date   `yaml:"date" json:"date,omitempty"`
	Place  string `yaml:"place" json:"place,omitempty"`
}

// Photo is a picture we may publish, with its credit.
type Photo struct {
	File    string `yaml:"file" json:"file,omitempty"`
	Caption string `yaml:"caption" json:"caption,omitempty"`
	Credit  string `yaml:"credit" json:"credit,omitempty"`
}

// Album is a titled set of photographs.
type Album struct {
	Title  string  `yaml:"title" json:"title,omitempty"`
	Photos []Photo `yaml:"photos" json:"photos,omitempty"`
}

// Resource is a document about the person that the site publishes: a
// Markdown file becomes a page, a directory (a web page with its own
// index.html and assets) is published as it is, anything else is offered
// for download.
type Resource struct {
	Title string `yaml:"title" json:"title,omitempty"`
	File  string `yaml:"file" json:"file,omitempty"`
	Note  string `yaml:"note" json:"note,omitempty"`
}

// Link is a page elsewhere about the person.
type Link struct {
	Title string `yaml:"title" json:"title,omitempty"`
	URL   string `yaml:"url" json:"url,omitempty"`
}

// Person is one record. File paths are relative to Dir, the person's
// directory in the archive, which holds the record and everything of theirs.
type Person struct {
	ID        pid.ID     `yaml:"-" json:"id"`
	Dir       string     `yaml:"-" json:"-"`
	Name      string     `yaml:"name" json:"name"`
	Short     string     `yaml:"short" json:"short,omitempty"`
	Summary   string     `yaml:"summary" json:"summary,omitempty"`
	Portrait  string     `yaml:"portrait" json:"portrait,omitempty"` // a file under files/, shown at the head of the page
	Born      Event      `yaml:"born" json:"born,omitzero"`
	Died      Event      `yaml:"died" json:"died,omitzero"`
	Buried    Event      `yaml:"buried" json:"buried,omitzero"`
	Parents   []pid.ID   `yaml:"parents" json:"parents,omitempty"`
	Marriages []Marriage `yaml:"marriages" json:"marriages,omitempty"`
	Bio       string     `yaml:"bio" json:"bio,omitempty"`
	Albums    []Album    `yaml:"albums" json:"albums,omitempty"`
	Resources []Resource `yaml:"resources" json:"resources,omitempty"`
	Links     []Link     `yaml:"links" json:"links,omitempty"`
	Sources   []string   `yaml:"sources" json:"sources,omitempty"`
}

// Label is the name to link by: the short name if given, else the full one.
func (p *Person) Label() string {
	if p.Short != "" {
		return p.Short
	}
	return p.Name
}

// Years is the compact span, "1894–1978", "1894–" or "–1978"; "" if neither is known.
func (p *Person) Years() string {
	b, d := p.Born.Date.Year(), p.Died.Date.Year()
	if b == "" && d == "" {
		return ""
	}
	return b + "–" + d
}

// Lifespan is the span in prose: "14 October 1894 – 25 December 1978",
// "born 14 October 1894" or "died 1956".
func (p *Person) Lifespan() string {
	b, d := p.Born.Date.Format(), p.Died.Date.Format()
	switch {
	case b != "" && d != "":
		return b + " – " + d
	case b != "":
		return "born " + b
	case d != "":
		return "died " + d
	}
	return ""
}
