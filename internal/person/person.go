// Package person is the record of a life: who they were, when and where
// they were born and died, who their family were, and what we hold about
// them (photographs, writings, links). Records are YAML files named by
// their ID; a Register is a directory of them with the family ties
// resolved.
package person

import "git.bytestone.uk/hum3/life-weaver/internal/pid"

// Event is a dated, placed moment in a life.
type Event struct {
	Date  Date   `yaml:"date"`
	Place string `yaml:"place"`
}

// Marriage is recorded on one spouse's record and shown on both.
type Marriage struct {
	Spouse pid.ID `yaml:"spouse"`
	Date   Date   `yaml:"date"`
	Place  string `yaml:"place"`
}

// Photo is a picture we may publish, with its credit.
type Photo struct {
	File    string `yaml:"file"`
	Caption string `yaml:"caption"`
	Credit  string `yaml:"credit"`
}

// Album is a titled set of photographs.
type Album struct {
	Title  string  `yaml:"title"`
	Photos []Photo `yaml:"photos"`
}

// Resource is a document about the person that the site publishes: a
// Markdown file becomes a page, a directory (a web page with its own
// index.html and assets) is published as it is, anything else is offered
// for download.
type Resource struct {
	Title string `yaml:"title"`
	File  string `yaml:"file"`
	Note  string `yaml:"note"`
}

// Link is a page elsewhere about the person.
type Link struct {
	Title string `yaml:"title"`
	URL   string `yaml:"url"`
}

// Person is one record. File paths are relative to Dir, the person's
// directory in the archive, which holds the record and everything of theirs.
type Person struct {
	ID        pid.ID     `yaml:"-"`
	Dir       string     `yaml:"-"`
	Name      string     `yaml:"name"`
	Short     string     `yaml:"short"`
	Summary   string     `yaml:"summary"`
	Born      Event      `yaml:"born"`
	Died      Event      `yaml:"died"`
	Buried    Event      `yaml:"buried"`
	Parents   []pid.ID   `yaml:"parents"`
	Marriages []Marriage `yaml:"marriages"`
	Bio       string     `yaml:"bio"`
	Albums    []Album    `yaml:"albums"`
	Resources []Resource `yaml:"resources"`
	Links     []Link     `yaml:"links"`
	Sources   []string   `yaml:"sources"`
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
