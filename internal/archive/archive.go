// Package archive is the archive service: the HTTP API through which the
// bytestone archive is read, and in time written (docs/archive.md, stage
// 2). This slice reads the register: the people in it, matched by name,
// and a person's record.
package archive

import (
	"encoding/json"
	"net/http"
	"strings"

	"git.bytestone.uk/hum3/life-weaver/internal/person"
	"git.bytestone.uk/hum3/life-weaver/internal/pid"
)

// Service serves one loaded register.
type Service struct{ reg *person.Register }

// New serves reg.
func New(reg *person.Register) *Service { return &Service{reg: reg} }

// Entry is a person as the register lists them: enough to pick one by.
type Entry struct {
	ID      pid.ID       `json:"id"`
	Name    string       `json:"name"`
	Short   string       `json:"short,omitempty"`
	Summary string       `json:"summary,omitempty"`
	Born    person.Event `json:"born,omitzero"`
	Died    person.Event `json:"died,omitzero"`
}

// Handler routes the API:
//
//	GET /people[?q=words]   the register's entries, by id; with q, those whose name or short form holds every word
//	GET /people/{id}        the person's record
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /people", s.people)
	mux.HandleFunc("GET /people/{id}", s.person)
	return mux
}

func (s *Service) people(w http.ResponseWriter, r *http.Request) {
	words := strings.Fields(strings.ToLower(r.FormValue("q")))
	entries := []Entry{}
	for _, p := range s.reg.People {
		if !matches(p, words) {
			continue
		}
		entries = append(entries, Entry{ID: p.ID, Name: p.Name, Short: p.Short, Summary: p.Summary, Born: p.Born, Died: p.Died})
	}
	writeJSON(w, entries)
}

// matches is whether every word is in the person's name or short form,
// case-insensitively; no words match everyone.
func matches(p *person.Person, words []string) bool {
	name, short := strings.ToLower(p.Name), strings.ToLower(p.Short)
	for _, w := range words {
		if !strings.Contains(name, w) && !strings.Contains(short, w) {
			return false
		}
	}
	return true
}

func (s *Service) person(w http.ResponseWriter, r *http.Request) {
	id, err := pid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p, ok := s.reg.Get(id)
	if !ok {
		http.Error(w, "no person "+id.String(), http.StatusNotFound)
		return
	}
	writeJSON(w, p)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
