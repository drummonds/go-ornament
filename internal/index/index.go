// Package index is the static search index: every name sharded by the
// Key (names.Key) of each of its words, one JSON file per shard, so a
// page fetches the one shard a query's longest word names and matches
// the whole query within it. The builder writes the shards and the page
// (kinship.wasm) reads them; both use this package, so they agree.
package index

import (
	"sort"
	"strings"

	"git.bytestone.uk/hum3/life-weaver/names"
	"git.bytestone.uk/hum3/life-weaver/pid"
)

// Dir is where the shards live under the site root, Dir/<key>.json.
const Dir = "names"

// Entry is one person as the index holds them: enough to list a match.
type Entry struct {
	ID      pid.ID `json:"id"`
	Name    string `json:"name"`
	Short   string `json:"short,omitempty"`
	Years   string `json:"years,omitempty"`
	Summary string `json:"summary,omitempty"`
}

// searched is the text a query is matched against: the name and the short form.
func (e Entry) searched() string { return e.Name + " " + e.Short }

// Shards sorts the entries into their shards: each under the Key of every
// word of its name and short form, each shard in folded-name order.
func Shards(entries []Entry) map[string][]Entry {
	shards := map[string][]Entry{}
	for _, e := range entries {
		for _, k := range names.Keys(e.searched()) {
			shards[k] = append(shards[k], e)
		}
	}
	for _, s := range shards {
		sort.SliceStable(s, func(i, j int) bool {
			a, b := names.Fold(s[i].Name), names.Fold(s[j].Name)
			return a < b || a == b && s[i].ID < s[j].ID
		})
	}
	return shards
}

// Shard is where a query looks: the Key of its longest word, the most
// selective; the first of equals. "" for an empty query.
func Shard(query string) string {
	var longest string
	for _, w := range strings.Fields(names.Fold(query)) {
		if len([]rune(w)) > len([]rune(longest)) {
			longest = w
		}
	}
	return names.Key(longest)
}

// Find is the entries of a shard the whole query matches (names.Match
// against name and short form).
func Find(shard []Entry, query string) []Entry {
	var found []Entry
	for _, e := range shard {
		if names.Match(e.searched(), query) {
			found = append(found, e)
		}
	}
	return found
}
