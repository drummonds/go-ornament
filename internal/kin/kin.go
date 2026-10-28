// Package kin is kinship between two people: the chain of parent, child
// and marriage ties that joins them. The builder writes the ties of the
// whole register (kin.json) and the page (kinship.wasm) finds the chain
// from a chosen person to the featured life; both use this package.
package kin

import (
	"sort"

	"git.bytestone.uk/hum3/life-weaver/pid"
)

// File is where the ties live under the site root.
const File = "kin.json"

// Person is one person's ties as the record states them: parents, and
// the spouses recorded on this side. The other side of a marriage and
// children are derived, as in the register.
type Person struct {
	Name    string   `json:"name"`
	Years   string   `json:"years,omitempty"`
	Parents []pid.ID `json:"parents,omitempty"`
	Spouses []pid.ID `json:"spouses,omitempty"`
}

// Ties is everyone's ties, by id.
type Ties map[pid.ID]Person

// Tie is how one person stands to the next in a chain.
type Tie string

const (
	ChildOf   Tie = "child of"
	ParentOf  Tie = "parent of"
	MarriedTo Tie = "married to"
)

// Step is one person in a chain and the Tie the person before stands in
// to them: "Victoria, child of Malcolm, parent of Jean". The first step
// has no tie.
type Step struct {
	ID  pid.ID
	Tie Tie
}

type edge struct {
	to  pid.ID
	tie Tie
}

// Chain is the shortest run of ties from one person to another, found
// breadth-first; false when they are not connected or either is unknown.
// Where runs are equally short the first found wins: parents as recorded,
// then spouses, then children, in id order.
func Chain(ties Ties, from, to pid.ID) ([]Step, bool) {
	if _, ok := ties[from]; !ok {
		return nil, false
	}
	if _, ok := ties[to]; !ok {
		return nil, false
	}
	adj := adjacency(ties)
	prev := map[pid.ID]Step{from: {ID: from}}
	queue := []pid.ID{from}
	for _, found := prev[to]; len(queue) > 0 && !found; _, found = prev[to] {
		id := queue[0]
		queue = queue[1:]
		for _, e := range adj[id] {
			if _, seen := prev[e.to]; seen {
				continue
			}
			prev[e.to] = Step{ID: id, Tie: e.tie}
			queue = append(queue, e.to)
		}
	}
	if _, ok := prev[to]; !ok {
		return nil, false
	}
	var chain []Step
	for id := to; id != from; {
		p := prev[id]
		chain = append(chain, Step{ID: id, Tie: p.Tie})
		id = p.ID
	}
	chain = append(chain, Step{ID: from})
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain, true
}

// adjacency is every tie from each person's side: parents as recorded,
// spouses (recorded on either side), then children, both in id order.
func adjacency(ties Ties) map[pid.ID][]edge {
	ids := make([]pid.ID, 0, len(ties))
	for id := range ties {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	adj := map[pid.ID][]edge{}
	for _, id := range ids {
		for _, p := range ties[id].Parents {
			adj[id] = append(adj[id], edge{p, ChildOf})
		}
	}
	for _, id := range ids {
		for _, s := range ties[id].Spouses {
			adj[id] = append(adj[id], edge{s, MarriedTo})
			adj[s] = append(adj[s], edge{id, MarriedTo})
		}
	}
	for _, id := range ids {
		for _, p := range ties[id].Parents {
			adj[p] = append(adj[p], edge{id, ParentOf})
		}
	}
	return adj
}
