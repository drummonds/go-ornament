package archive

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"testing"
	"time"

	instance "git.bytestone.uk/hum3/life-weaver/archive"
	"git.bytestone.uk/hum3/life-weaver/person"
)

// How GET /people?q= performs, and the two tests of it
// (docs/stories/008-search-performance.md).
//
// TestSearchAnswersWithinBudget is the release gate: every shape of query
// over a register of gateSize people answers within searchBudget. It runs
// with the rest of the tests, so task check and tp release run it, and is
// skipped by -short.
//
// BenchmarkSearch is the ladder: the same queries at each rung of
// scales, to see how the cost grows with the register and where it
// passes the budget. Benchmarks do not run with go test ./...; task perf
// runs this one.

// searchBudget is what answering adequately means for a search: a
// client typing a name (bytestone-scan finding a batch's home person)
// sees the matches at once. The budget is for one query, the service
// otherwise idle, on the machine releasing.
const searchBudget = 100 * time.Millisecond

// gateSize is the register the gate searches: the order of the first
// loads (the sandboxes are thousands), and well under where the ladder
// says the budget is passed.
const gateSize = 10_000

// scales are the ladder's rungs.
var scales = []int{1_000, 10_000, 100_000, 1_000_000}

// queries are the shapes a search comes in: finding one person among
// many, finding none, finding many (a short prefix, so the answer is
// long), and the whole register (no query), which clients also list.
var queries = []struct {
	name, q string
}{
	{"one", "vict dru"},
	{"none", "zzqx"},
	{"many", "ma"},
	{"list", ""},
}

// searchHandler serves a search-only service over reg: no items, which
// GET /people never reads.
func searchHandler(reg *person.Register) http.Handler {
	return New(instance.Instance{Name: "synthetic", Purpose: instance.Scale, Slot: 9}, reg, nil, "v0.0.0-perf").Handler()
}

// search is one GET /people?q=, timed; the entries answered.
func search(tb testing.TB, h http.Handler, q string) ([]Entry, time.Duration) {
	tb.Helper()
	path := "/people"
	if q != "" {
		path += "?q=" + url.QueryEscape(q)
	}
	w := httptest.NewRecorder()
	start := time.Now()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	took := time.Since(start)
	if w.Code != http.StatusOK {
		tb.Fatalf("GET %s: %d %s", path, w.Code, w.Body)
	}
	var entries []Entry
	if err := json.Unmarshal(w.Body.Bytes(), &entries); err != nil {
		tb.Fatalf("GET %s: %v", path, err)
	}
	return entries, took
}

// median of n timed searches, after one to warm.
func median(tb testing.TB, h http.Handler, q string, n int) time.Duration {
	tb.Helper()
	search(tb, h, q)
	took := make([]time.Duration, n)
	for i := range took {
		_, took[i] = search(tb, h, q)
	}
	sort.Slice(took, func(i, j int) bool { return took[i] < took[j] })
	return took[n/2]
}

func TestSearchAnswersWithinBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("a timed test over a synthetic register")
	}
	reg := synthetic(t, gateSize)
	h := searchHandler(reg)
	if found, _ := search(t, h, "vict dru"); len(found) != 1 || found[0].ID != reg.People[gateSize-1].ID {
		t.Fatalf("vict dru found %v, want Victoria Drummond alone", found)
	}
	for _, c := range queries {
		took := median(t, h, c.q, 5)
		t.Logf("%s: %v over %d people", c.name, took, gateSize)
		if took > searchBudget {
			t.Errorf("%s (q=%q): %v over %d people, budget %v", c.name, c.q, took, gateSize, searchBudget)
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	for _, n := range scales {
		reg := synthetic(b, n)
		h := searchHandler(reg)
		for _, c := range queries {
			b.Run(fmt.Sprintf("people=%d/%s", n, c.name), func(b *testing.B) {
				for b.Loop() {
					search(b, h, c.q)
				}
			})
		}
	}
}
