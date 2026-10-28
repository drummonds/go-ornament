package kin

import (
	"encoding/json"
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/pid"
)

// A family: Malcolm (1) and Geraldine (2) married, parents of Victoria (0)
// and Jean (3). Jean married Hugh (4); their child is Ann (5). Ann married
// Bob (6). Zed (7) is tied to no one.
var ties = Ties{
	0: {Name: "Victoria", Parents: []pid.ID{1, 2}},
	1: {Name: "Malcolm", Spouses: []pid.ID{2}},
	2: {Name: "Geraldine"},
	3: {Name: "Jean", Parents: []pid.ID{1, 2}, Spouses: []pid.ID{4}},
	4: {Name: "Hugh"},
	5: {Name: "Ann", Parents: []pid.ID{3, 4}},
	6: {Name: "Bob", Spouses: []pid.ID{5}},
	7: {Name: "Zed"},
}

func chain(steps []Step) string {
	var parts []string
	for _, s := range steps {
		if s.Tie == "" {
			parts = append(parts, s.ID.String())
		} else {
			parts = append(parts, string(s.Tie)+" "+s.ID.String())
		}
	}
	return strings.Join(parts, ", ")
}

func TestChainIsTheShortestRunOfTies(t *testing.T) {
	for _, c := range []struct {
		from, to pid.ID
		want     string
		ok       bool
	}{
		{0, 0, "0", true},
		{0, 1, "0, child of 1", true},
		{1, 0, "1, parent of 0", true},
		{1, 2, "1, married to 2", true},
		{2, 1, "2, married to 1", true}, // a marriage recorded on one side holds from both
		{0, 3, "0, child of 1, parent of 3", true},
		{0, 6, "0, child of 1, parent of 3, parent of 5, married to 6", true},
		{6, 0, "6, married to 5, child of 3, child of 1, parent of 0", true},
		{0, 7, "", false},
		{0, 99, "", false},
		{99, 0, "", false},
	} {
		got, ok := Chain(ties, c.from, c.to)
		if ok != c.ok || chain(got) != c.want {
			t.Errorf("Chain(%s, %s) = %q, %v; want %q, %v", c.from, c.to, chain(got), ok, c.want, c.ok)
		}
	}
}

func TestTiesJSONKeysAreIDs(t *testing.T) {
	b, err := json.Marshal(Ties{1000: {Name: "A", Parents: []pid.ID{1}}})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"z8":{"name":"A","parents":["1"]}}`
	if string(b) != want {
		t.Errorf("json %s, want %s", b, want)
	}
	var back Ties
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back[1000].Name != "A" || back[1000].Parents[0] != 1 {
		t.Errorf("round trip %+v", back)
	}
}
