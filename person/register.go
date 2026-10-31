package person

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"git.bytestone.uk/hum3/life-weaver/pid"
)

// Register is every record in a directory, with the ties between them checked.
type Register struct {
	People []*Person // sorted by ID
	byID   map[pid.ID]*Person
}

// Load reads every person.yaml below dir, each in the person's own
// directory (pid.Dir), and checks each record against the others: every
// parent and spouse must be a record in the register.
func Load(dir string) (*Register, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() == recordFile {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var records []*Person
	for _, path := range paths {
		p, err := loadFile(dir, path)
		if err != nil {
			return nil, err
		}
		records = append(records, p)
	}
	return NewRegister(records)
}

// NewRegister is a register of records already in hand, each with its ID
// set, checked as Load checks a directory: no id twice, and every parent
// and spouse a record in the register. People is sorted by ID.
func NewRegister(records []*Person) (*Register, error) {
	reg := &Register{byID: map[pid.ID]*Person{}}
	for _, p := range records {
		if _, dup := reg.byID[p.ID]; dup {
			return nil, fmt.Errorf("duplicate id %s", p.ID)
		}
		reg.byID[p.ID] = p
		reg.People = append(reg.People, p)
	}
	sort.Slice(reg.People, func(i, j int) bool { return reg.People[i].ID < reg.People[j].ID })
	for _, p := range reg.People {
		for _, id := range p.Parents {
			if id == p.ID {
				return nil, fmt.Errorf("%s: is their own parent", p.ID)
			}
			if _, ok := reg.byID[id]; !ok {
				return nil, fmt.Errorf("%s: parent %s has no record", p.ID, id)
			}
		}
		for _, m := range p.Marriages {
			if m.Spouse == p.ID {
				return nil, fmt.Errorf("%s: married to themself", p.ID)
			}
			if _, ok := reg.byID[m.Spouse]; !ok {
				return nil, fmt.Errorf("%s: spouse %s has no record", p.ID, m.Spouse)
			}
		}
	}
	return reg, nil
}

// recordFile is the record's name in the person's directory.
const recordFile = "person.yaml"

// loadFile reads the record at path; its directory, relative to the
// register's root, must be the person's (pid.Dir).
func loadFile(root, path string) (*Person, error) {
	rel, err := filepath.Rel(root, filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	id, err := pid.ParseDir(filepath.ToSlash(rel))
	if err != nil {
		return nil, fmt.Errorf("%s: not a person's directory: %w", rel, err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	p := &Person{}
	if err := dec.Decode(p); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	p.ID = id
	p.Dir = filepath.Dir(path)
	if err := p.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return p, nil
}

func (p *Person) validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("no name")
	}
	for _, e := range []struct {
		what string
		d    Date
	}{{"born", p.Born.Date}, {"died", p.Died.Date}, {"buried", p.Buried.Date}} {
		if err := e.d.Validate(); err != nil {
			return fmt.Errorf("%s: %w", e.what, err)
		}
	}
	for _, m := range p.Marriages {
		if err := m.Date.Validate(); err != nil {
			return fmt.Errorf("marriage: %w", err)
		}
	}
	return nil
}

// Get finds a record by ID.
func (r *Register) Get(id pid.ID) (*Person, bool) {
	p, ok := r.byID[id]
	return p, ok
}

// Spouse is a marriage seen from one side.
type Spouse struct {
	Person   *Person
	Marriage Marriage
}

// Family is everyone a record ties to, derived from the parent and marriage
// links across the register: parents as listed, children and siblings in
// birth order, spouses in marriage order.
type Family struct {
	Parents  []*Person
	Siblings []*Person
	Children []*Person
	Spouses  []Spouse
}

// Family derives p's family from the register.
func (r *Register) Family(p *Person) Family {
	var f Family
	for _, id := range p.Parents {
		f.Parents = append(f.Parents, r.byID[id])
	}
	for _, q := range r.People {
		if q == p {
			continue
		}
		if hasParent(q, p.ID) {
			f.Children = append(f.Children, q)
		}
		if sharesParent(p, q) {
			f.Siblings = append(f.Siblings, q)
		}
		for _, m := range q.Marriages {
			if m.Spouse == p.ID {
				f.Spouses = append(f.Spouses, Spouse{Person: q, Marriage: m})
			}
		}
	}
	for _, m := range p.Marriages {
		f.Spouses = append(f.Spouses, Spouse{Person: r.byID[m.Spouse], Marriage: m})
	}
	byBirth(f.Children)
	byBirth(f.Siblings)
	sort.SliceStable(f.Spouses, func(i, j int) bool {
		return dateKey(f.Spouses[i].Marriage.Date) < dateKey(f.Spouses[j].Marriage.Date)
	})
	return f
}

func hasParent(p *Person, id pid.ID) bool {
	for _, q := range p.Parents {
		if q == id {
			return true
		}
	}
	return false
}

func sharesParent(a, b *Person) bool {
	for _, id := range a.Parents {
		if hasParent(b, id) {
			return true
		}
	}
	return false
}

func byBirth(ps []*Person) {
	sort.SliceStable(ps, func(i, j int) bool { return dateKey(ps[i].Born.Date) < dateKey(ps[j].Born.Date) })
}

// dateKey sorts ISO prefixes chronologically with unknown dates last.
func dateKey(d Date) string {
	if d == "" {
		return "9999"
	}
	return string(d)
}
