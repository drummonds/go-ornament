package site

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"

	"git.bytestone.uk/hum3/life-weaver/internal/index"
	"git.bytestone.uk/hum3/life-weaver/internal/kin"
	"git.bytestone.uk/hum3/life-weaver/person"
)

// frontPage is the front of the site: the featured life with their
// family as a small tree, the count of lives, the slogan and the search,
// which kinship.wasm runs over the name shards (index.Dir) and the ties
// (kin.File) the build writes beside the page.
type frontPage struct {
	Featured *person.Person // nil when the register is empty
	Portrait string         // the featured portrait as the person page publishes it, relative to the root; "" for none
	Lives    string         // the count of records, with thousands separators
	Tree     []treeRow
}

// treeRow is one generation of the tree.
type treeRow struct {
	Title  string
	People []treeCard
}

// treeCard is one person in the tree; Role is "" above and below, and on
// the featured life's own row "self", "sibling" or "spouse".
type treeCard struct {
	P    *person.Person
	Role string
}

// Feature is the life the front page opens with: the best-recorded, one
// with a portrait and a bio, and among those the one with the most kin
// (parents, spouses, siblings, children); when no one is written up, the
// person with the most kin. The lowest id breaks a tie. nil for an empty
// register.
func Feature(reg *person.Register) *person.Person {
	var best *person.Person
	bestWritten, bestKin := false, -1
	for _, p := range reg.People { // in id order, so the first best found keeps the tie
		written := p.Portrait != "" && p.Bio != ""
		kin := kinCount(reg.Family(p))
		switch {
		case best == nil, written && !bestWritten, written == bestWritten && kin > bestKin:
			best, bestWritten, bestKin = p, written, kin
		}
	}
	return best
}

func kinCount(f person.Family) int {
	return len(f.Parents) + len(f.Spouses) + len(f.Siblings) + len(f.Children)
}

// thousands writes n with thousands separators: 3940 is "3,940".
func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func front(reg *person.Register) frontPage {
	page := frontPage{Lives: thousands(len(reg.People))}
	p := Feature(reg)
	if p == nil {
		return page
	}
	page.Featured, page.Tree = p, tree(reg, p)
	if p.Portrait != "" {
		page.Portrait = p.ID.String() + "/" + filepath.Base(p.Portrait)
	}
	return page
}

// tree draws p's family a generation a row: grandparents, parents, p
// among their siblings in birth order with spouses after, children. An
// empty row is left out.
func tree(reg *person.Register, p *person.Person) []treeRow {
	f := reg.Family(p)
	var grand []treeCard
	for _, parent := range f.Parents {
		grand = append(grand, cards(reg.Family(parent).Parents, "")...)
	}
	own := make([]treeCard, 0, 1+len(f.Siblings)+len(f.Spouses))
	placed := false
	for _, s := range f.Siblings { // sorted by birth already
		if !placed && birth(p) <= birth(s) {
			own = append(own, treeCard{P: p, Role: "self"})
			placed = true
		}
		own = append(own, treeCard{P: s, Role: "sibling"})
	}
	if !placed {
		own = append(own, treeCard{P: p, Role: "self"})
	}
	for _, s := range f.Spouses {
		own = append(own, treeCard{P: s.Person, Role: "spouse"})
	}
	var rows []treeRow
	for _, row := range []treeRow{
		{"Grandparents", grand},
		{"Parents", cards(f.Parents, "")},
		{p.Label(), own},
		{"Children", cards(f.Children, "")},
	} {
		if len(row.People) > 0 {
			rows = append(rows, row)
		}
	}
	return rows
}

func cards(ps []*person.Person, role string) []treeCard {
	out := make([]treeCard, 0, len(ps))
	for _, p := range ps {
		out = append(out, treeCard{P: p, Role: role})
	}
	return out
}

// birth sorts ISO date prefixes chronologically, unknown last.
func birth(p *person.Person) string {
	if p.Born.Date == "" {
		return "9999"
	}
	return string(p.Born.Date)
}

// writeSearch writes what kinship.wasm reads: the name shards and the ties.
func writeSearch(reg *person.Register, out string) error {
	entries := make([]index.Entry, 0, len(reg.People))
	ties := make(kin.Ties, len(reg.People))
	for _, p := range reg.People {
		entries = append(entries, index.Entry{ID: p.ID, Name: p.Name, Short: p.Short, Years: p.Years(), Summary: p.Summary})
		k := kin.Person{Name: p.Label(), Years: p.Years(), Parents: p.Parents}
		for _, m := range p.Marriages {
			k.Spouses = append(k.Spouses, m.Spouse)
		}
		ties[p.ID] = k
	}
	dir := filepath.Join(out, index.Dir)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for key, shard := range index.Shards(entries) {
		if err := writeJSON(filepath.Join(dir, key+".json"), shard); err != nil {
			return err
		}
	}
	return writeJSON(filepath.Join(out, kin.File), ties)
}

func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
