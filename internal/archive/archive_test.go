package archive

import (
	"encoding/json"
	instance "git.bytestone.uk/hum3/life-weaver/archive"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/internal/item"
	"git.bytestone.uk/hum3/life-weaver/person"
)

func serve(t *testing.T) *httptest.Server {
	t.Helper()
	srv, _ := serveWritable(t)
	return srv
}

// serveWritable serves a copy of the fixture archive, so a test may
// deposit into it; it returns the copy's root.
func serveWritable(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata")); err != nil {
		t.Fatal(err)
	}
	return serveAt(t, root)
}

// serveAt serves the archive at root.
func serveAt(t *testing.T, root string) (*httptest.Server, string) {
	t.Helper()
	reg, err := person.Load(filepath.Join(root, "people"))
	if err != nil {
		t.Fatal(err)
	}
	items, err := item.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(instance.Instance{Name: "fixture", Purpose: instance.Scratch, Slot: 1}, reg, items, "v9.9.9-test").Handler())
	t.Cleanup(srv.Close)
	return srv, root
}

func get(t *testing.T, srv *httptest.Server, path string, v any) *http.Response {
	t.Helper()
	resp, err := http.Get(srv.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if v != nil && resp.StatusCode == http.StatusOK {
		if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("%s: Content-Type %q", path, ct)
		}
		if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	return resp
}

func TestPeopleListsTheRegisterByID(t *testing.T) {
	srv := serve(t)
	var got []Entry
	get(t, srv, "/people", &got)
	if len(got) != 4 {
		t.Fatalf("got %d people, want 4", len(got))
	}
	ada := got[0]
	if ada.ID.String() != "0" || ada.Name != "Ada Example" || ada.Short != "Ada" || ada.Born.Date != "1894-10-14" || ada.Born.Place != "Errol" || ada.Died.Date != "1978-12-25" {
		t.Errorf("first entry %+v", ada)
	}
	if got[3].Name != "Jean Example" {
		t.Errorf("last entry %+v", got[3])
	}
}

// TestPeopleMatchesEveryWordOfQAgainstNameOrShort: names.Match over the
// name and short form, so a query folds as a name does and each of its
// words is a prefix of a word of the name.
func TestPeopleMatchesEveryWordOfQAgainstNameOrShort(t *testing.T) {
	srv := serve(t)
	cases := []struct {
		q    string
		want []string
	}{
		{"example", []string{"Ada Example", "Malcolm Example", "Geraldine Example", "Jean Example"}},
		{"ex", []string{"Ada Example", "Malcolm Example", "Geraldine Example", "Jean Example"}},
		{"éxample", []string{"Ada Example", "Malcolm Example", "Geraldine Example", "Jean Example"}},
		{"xample", nil}, // a prefix, not a substring
		{"ADA", []string{"Ada Example"}},
		{"malcolm example", []string{"Malcolm Example"}},
		{"example malcolm", []string{"Malcolm Example"}},
		{"malcolm geraldine", nil},
		{"nobody", nil},
	}
	for _, c := range cases {
		var got []Entry
		get(t, srv, "/people?q="+strings.ReplaceAll(c.q, " ", "+"), &got)
		var names []string
		for _, e := range got {
			names = append(names, e.Name)
		}
		if strings.Join(names, ",") != strings.Join(c.want, ",") {
			t.Errorf("q=%q: got %v, want %v", c.q, names, c.want)
		}
	}
}

func TestPeopleWithNoMatchIsAnEmptyArray(t *testing.T) {
	srv := serve(t)
	resp, err := http.Get(srv.URL + "/people?q=nobody")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var body [16]byte
	n, _ := resp.Body.Read(body[:])
	if got := strings.TrimSpace(string(body[:n])); got != "[]" {
		t.Errorf("body %q, want []", got)
	}
}

func TestPersonIsTheRecord(t *testing.T) {
	srv := serve(t)
	var got map[string]any
	get(t, srv, "/people/0", &got)
	if got["id"] != "0" || got["name"] != "Ada Example" || got["summary"] != "An example engineer." {
		t.Errorf("record %v", got)
	}
	parents, _ := got["parents"].([]any)
	if len(parents) != 2 || parents[0] != "1" || parents[1] != "2" {
		t.Errorf("parents %v", got["parents"])
	}
	born, _ := got["born"].(map[string]any)
	if born["date"] != "1894-10-14" {
		t.Errorf("born %v", got["born"])
	}
	for _, key := range []string{"Dir", "dir", "Name"} {
		if _, ok := got[key]; ok {
			t.Errorf("record has key %q", key)
		}
	}
}

func TestPersonUnknownIs404AndBadIDIs400(t *testing.T) {
	srv := serve(t)
	if resp := get(t, srv, "/people/9", nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("/people/9: %d", resp.StatusCode)
	}
	if resp := get(t, srv, "/people/x!y", nil); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("/people/x!y: %d", resp.StatusCode)
	}
	if resp := get(t, srv, "/nothing", nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("/nothing: %d", resp.StatusCode)
	}
}

func TestOnlyGET(t *testing.T) {
	srv := serve(t)
	resp, err := http.Post(srv.URL+"/people", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST /people: %d", resp.StatusCode)
	}
}

// #70: /version says which release is serving and which archive
// instance it serves, so a client can tell production from a scratch
// or scale instance.
func TestVersionSaysWhichReleaseAndInstanceIsServing(t *testing.T) {
	srv := serve(t)
	var got struct {
		Version  string `json:"version"`
		Instance struct {
			Name    string `json:"name"`
			Purpose string `json:"purpose"`
			Slot    int    `json:"slot"`
		} `json:"instance"`
	}
	if resp := get(t, srv, "/version", &got); resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if got.Version != "v9.9.9-test" || got.Instance.Name != "fixture" || got.Instance.Purpose != "scratch" || got.Instance.Slot != 1 {
		t.Errorf("version %+v", got)
	}
}
