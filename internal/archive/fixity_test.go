package archive

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/internal/item"
)

// #87: GET /items/{item}/fixity recomputes a held item's checksums from
// the bag on disk and answers with every failure by file, so a client
// learns what the files are now rather than what the manifest said when
// the service started. A reserved id answers reserved, not sound; an id
// never given out is 404.
func TestFixityRecomputesTheBagsChecksums(t *testing.T) {
	srv, dir := serveWritable(t)
	var r item.Receipt
	do(t, srv, "POST", "/people/1/items", nil, &r)
	if resp := do(t, srv, "PUT", "/items/0", bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": []byte("batch: 1\n")}), &r); resp.StatusCode != http.StatusCreated {
		t.Fatalf("deposit: %d", resp.StatusCode)
	}
	var f item.Fixity
	if resp := do(t, srv, "GET", "/items/0/fixity", nil, &f); resp.StatusCode != http.StatusOK {
		t.Fatalf("fixity: %d", resp.StatusCode)
	}
	if !f.Sound || f.Status != item.Held || f.Home != 1 || f.Checked != 2 || len(f.Failures) != 0 || len(f.Payload) != 2 {
		t.Errorf("a whole bag: %+v, want sound, 2 files checked (the test bag has no tag manifest), the payload manifest", f)
	}

	if err := os.WriteFile(filepath.Join(dir, "people/0/01/items/0/data/front.tif"), []byte("II*\x00rot"), 0o644); err != nil {
		t.Fatal(err)
	}
	do(t, srv, "GET", "/items/0/fixity", nil, &f)
	if f.Sound || len(f.Failures) != 1 || f.Failures[0].File != "data/front.tif" {
		t.Errorf("a rotten master: %+v, want one failure on data/front.tif", f)
	}

	do(t, srv, "POST", "/people/1/items", nil, &r)
	do(t, srv, "GET", "/items/1/fixity", nil, &f)
	if f.Sound || f.Status != item.Reserved {
		t.Errorf("a reserved id: %+v, want reserved, not sound", f)
	}
	if resp := do(t, srv, "GET", "/items/7/fixity", nil, nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("an id never given out: %d, want 404", resp.StatusCode)
	}
	if resp := do(t, srv, "GET", "/items/x!/fixity", nil, nil); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("an id that does not parse: %d, want 400", resp.StatusCode)
	}
}
