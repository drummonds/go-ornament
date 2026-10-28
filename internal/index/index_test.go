package index

import (
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/pid"
)

var people = []Entry{
	{ID: 0, Name: "Victoria Alexandrina Drummond", Years: "1894–1978", Summary: "Marine engineer."},
	{ID: 1, Name: "Malcolm Drummond", Years: "1856–1924"},
	{ID: 2, Name: "Geraldine Drummond (née Tyssen-Amherst)"},
	{ID: 3, Name: "李白", Years: "701–762"},
	{ID: 4, Name: "J Smith"},
}

func nameList(es []Entry) string {
	var ns []string
	for _, e := range es {
		ns = append(ns, e.Name)
	}
	return strings.Join(ns, ",")
}

func TestShardsHoldEveryNameUnderEachOfItsKeys(t *testing.T) {
	s := Shards(people)
	for _, c := range []struct {
		key  string
		want string
	}{
		{"dr", "Geraldine Drummond (née Tyssen-Amherst),Malcolm Drummond,Victoria Alexandrina Drummond"}, // by name
		{"vi", "Victoria Alexandrina Drummond"},
		{"ne", "Geraldine Drummond (née Tyssen-Amherst)"}, // née, folded
		{"ty", "Geraldine Drummond (née Tyssen-Amherst)"},
		{"李", "李白"},
		{"白", "李白"},
		{"j", "J Smith"},
		{"sm", "J Smith"},
	} {
		if got := nameList(s[c.key]); got != c.want {
			t.Errorf("shard %q = %q, want %q", c.key, got, c.want)
		}
	}
	if _, ok := s["zz"]; ok {
		t.Error("a shard with no names")
	}
	if len(s) != 12 {
		t.Errorf("%d shards, want 12: %v", len(s), keys(s))
	}
}

func keys(s map[string][]Entry) []string {
	var ks []string
	for k := range s {
		ks = append(ks, k)
	}
	return ks
}

// Shard is where a query looks: the shard of the query's longest word, the
// most selective one.
func TestShardOfAQuery(t *testing.T) {
	for _, c := range []struct{ q, want string }{
		{"Victoria", "vi"},
		{"vi dru", "dr"},
		{"Drummond Vi", "dr"},
		{"d victoria", "vi"},
		{"李", "李"},
		{"", ""},
		{"  ", ""},
	} {
		if got := Shard(c.q); got != c.want {
			t.Errorf("Shard(%q) = %q, want %q", c.q, got, c.want)
		}
	}
}

func TestFindMatchesTheWholeQueryWithinAShard(t *testing.T) {
	s := Shards(people)
	for _, c := range []struct{ q, want string }{
		{"dru", "Geraldine Drummond (née Tyssen-Amherst),Malcolm Drummond,Victoria Alexandrina Drummond"},
		{"dru vict", "Victoria Alexandrina Drummond"},
		{"Drummond Amherst", "Geraldine Drummond (née Tyssen-Amherst)"},
		{"drummond smith", ""},
		{"白", "李白"},
	} {
		if got := nameList(Find(s[Shard(c.q)], c.q)); got != c.want {
			t.Errorf("Find(%q) = %q, want %q", c.q, got, c.want)
		}
	}
}

func TestEntryJSON(t *testing.T) {
	e := Entry{ID: pid.ID(1000), Name: "A", Years: "1900–"}
	const want = `{"id":"z8","name":"A","years":"1900–"}`
	if got := jsonOf(t, e); got != want {
		t.Errorf("json %s, want %s", got, want)
	}
}

func TestShortFormIsIndexedAndMatchedToo(t *testing.T) {
	s := Shards([]Entry{{ID: 9, Name: "Victoria Drummond", Short: "Vicky"}})
	if got := nameList(s["vi"]); got != "Victoria Drummond" {
		t.Errorf("shard vi = %q", got)
	}
	if got := nameList(Find(s[Shard("vicky dru")], "vicky dru")); got != "Victoria Drummond" {
		t.Errorf("Find(vicky dru) = %q, want the name whose short form it is", got)
	}
}
