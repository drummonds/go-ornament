// Package archive is the archive service: the HTTP API through which the
// bytestone archive is read and written (docs/archive.md, stage 2). It
// reads the register: the people in it, matched by name, and a person's
// record. It takes deposits: an item id reserved under its home person,
// the bag put for it, and the receipt for either.
package archive

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	instance "git.bytestone.uk/hum3/life-weaver/archive"
	"git.bytestone.uk/hum3/life-weaver/internal/item"
	"git.bytestone.uk/hum3/life-weaver/names"
	"git.bytestone.uk/hum3/life-weaver/person"
	"git.bytestone.uk/hum3/life-weaver/pid"
)

// Service serves one archive instance: its loaded register and its items.
type Service struct {
	in      instance.Instance
	reg     *person.Register
	items   *item.Items
	version string
}

// New serves the instance in, its register reg and its items, as the
// life-weaver release version.
func New(in instance.Instance, reg *person.Register, items *item.Items, version string) *Service {
	return &Service{in: in, reg: reg, items: items, version: version}
}

// Entry is a person as the register lists them: enough to pick one by.
type Entry struct {
	ID      pid.ID       `json:"id"`
	Name    string       `json:"name"`
	Short   string       `json:"short,omitempty"`
	Summary string       `json:"summary,omitempty"`
	Born    person.Event `json:"born,omitzero"`
	Died    person.Event `json:"died,omitzero"`
}

// MaxPage is the most receipts GET /people/{id}/items answers at once,
// and the page it answers when the client sets no limit.
const MaxPage = 1000

// Handler routes the API:
//
//	GET /people[?q=words]     the register's entries, by id; with q, those the query finds (names.Match on name and short form)
//	GET /people/{id}          the person's record
//	GET /people/{id}/items[?limit=N][&after=ITEM]
//	                          the receipts of every item homed with the person, held and reserved alike, in item-id
//	                          order, those after ITEM, at most N (MaxPage, and the default); a Link rel="next" header
//	                          when more remain; 400 a limit under 1 or an after that is not an item id; 404 no person
//	POST /people/{id}/items   reserve the next item id, homed with the person: 201, the receipt (reserved)
//	PUT /items/{item}         deposit for a reserved id: a tar of the bag under bag/ and its renditions under
//	                          renditions/<recipe>/: 201 held, 200 if held already with the same checksums;
//	                          400 a bad bag, or a Refusal (renditions); 404 not reserved; 409 a Refusal
//	GET /items/{item}         the receipt: reserved, or held with the bag's manifest
//	GET /items/{item}/fixity  the item's checksums recomputed from disk: sound, or every failure by file (#87)
//	GET /version              {"version": ...}: the life-weaver release serving
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /version", s.serving)
	mux.HandleFunc("GET /people", s.people)
	mux.HandleFunc("GET /people/{id}", s.person)
	mux.HandleFunc("GET /people/{id}/items", s.homed)
	mux.HandleFunc("POST /people/{id}/items", s.reserve)
	mux.HandleFunc("PUT /items/{item}", s.deposit)
	mux.HandleFunc("GET /items/{item}", s.item)
	mux.HandleFunc("GET /items/{item}/fixity", s.fixity)
	return mux
}

// Refusal is the body of a 409, or of a 400 for renditions: why the
// archive will not hold the deposit.
type Refusal struct {
	// Status is "duplicate" (a picture in the bag is held already, as part
	// of DuplicateOf, homed with Home), "conflict" (the id holds a bag
	// with other checksums) or "renditions" (File is the rendition missing
	// or wrong, or the master with none).
	Status      string `json:"status"`
	DuplicateOf pid.ID `json:"duplicate_of,omitempty"`
	Home        pid.ID `json:"home,omitempty"`
	File        string `json:"file,omitempty"`
}

// serving says which release is serving and which instance it serves,
// so a client can tell production from a scratch or scale instance.
func (s *Service) serving(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{"version": s.version, "instance": map[string]any{"name": s.in.Name, "purpose": string(s.in.Purpose), "slot": s.in.Slot}})
}

// homed answers one page of the person's items.
func (s *Service) homed(w http.ResponseWriter, r *http.Request) {
	home, err := pid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	limit := MaxPage
	if q := r.FormValue("limit"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 1 {
			http.Error(w, "limit: a whole number of items, 1 or more", http.StatusBadRequest)
			return
		}
		limit = min(n, MaxPage)
	}
	var after pid.ID
	skip := false
	if q := r.FormValue("after"); q != "" {
		if after, err = pid.Parse(q); err != nil {
			http.Error(w, "after: "+err.Error(), http.StatusBadRequest)
			return
		}
		skip = true
	}
	if _, ok := s.reg.Get(home); !ok {
		http.Error(w, "no person "+home.String(), http.StatusNotFound)
		return
	}
	page := []item.Receipt{}
	for _, rc := range s.items.Homed(home) {
		if skip && rc.Item <= after {
			continue
		}
		if len(page) == limit {
			w.Header().Set("Link", fmt.Sprintf(`</people/%s/items?after=%s&limit=%d>; rel="next"`, home, page[limit-1].Item, limit))
			break
		}
		page = append(page, rc)
	}
	writeJSON(w, page)
}

func (s *Service) reserve(w http.ResponseWriter, r *http.Request) {
	home, err := pid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, ok := s.reg.Get(home); !ok {
		http.Error(w, "no person "+home.String(), http.StatusNotFound)
		return
	}
	id, err := s.items.Reserve(home)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	receipt, _ := s.items.Get(id)
	w.Header().Set("Location", "/items/"+id.String())
	writeJSONStatus(w, http.StatusCreated, receipt)
}

func (s *Service) deposit(w http.ResponseWriter, r *http.Request) {
	id, err := pid.Parse(r.PathValue("item"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	before, known := s.items.Get(id)
	receipt, err := s.items.Deposit(id, r.Body)
	var dup *item.DuplicateError
	var bad *item.BagError
	var missing *item.RenditionError
	switch {
	case err == nil:
		status := http.StatusCreated
		if known && before.Status == item.Held {
			status = http.StatusOK
		}
		writeJSONStatus(w, status, receipt)
	case errors.Is(err, item.ErrNotReserved):
		http.Error(w, "no item "+id.String()+" reserved", http.StatusNotFound)
	case errors.Is(err, item.ErrConflict):
		writeJSONStatus(w, http.StatusConflict, Refusal{Status: "conflict"})
	case errors.As(err, &dup):
		writeJSONStatus(w, http.StatusConflict, Refusal{Status: "duplicate", DuplicateOf: dup.Of, Home: dup.Home, File: dup.File})
	case errors.As(err, &missing):
		writeJSONStatus(w, http.StatusBadRequest, Refusal{Status: "renditions", File: missing.File})
	case errors.As(err, &bad):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Service) item(w http.ResponseWriter, r *http.Request) {
	id, err := pid.Parse(r.PathValue("item"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	receipt, ok := s.items.Get(id)
	if !ok {
		http.Error(w, "no item "+id.String(), http.StatusNotFound)
		return
	}
	writeJSON(w, receipt)
}

// fixity recomputes the item's checksums from the bag on disk, which
// reads every byte of it: a client asks it to verify, not to look up.
func (s *Service) fixity(w http.ResponseWriter, r *http.Request) {
	id, err := pid.Parse(r.PathValue("item"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	f, ok := s.items.Fixity(id)
	if !ok {
		http.Error(w, "no item "+id.String(), http.StatusNotFound)
		return
	}
	writeJSON(w, f)
}

func (s *Service) people(w http.ResponseWriter, r *http.Request) {
	q := r.FormValue("q")
	entries := []Entry{}
	for _, p := range s.reg.People {
		if !names.Match(p.Name+" "+p.Short, q) {
			continue
		}
		entries = append(entries, Entry{ID: p.ID, Name: p.Name, Short: p.Short, Summary: p.Summary, Born: p.Born, Died: p.Died})
	}
	writeJSON(w, entries)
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

func writeJSON(w http.ResponseWriter, v any) { writeJSONStatus(w, http.StatusOK, v) }

func writeJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
