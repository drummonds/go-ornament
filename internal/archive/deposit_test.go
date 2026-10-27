package archive

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/internal/item"
)

// bag is the tar bytestone-scan deposits: the bag for item id under bag/
// with payload data/<name> → bytes, manifests correct, and each master's
// renditions under renditions/<recipe>/. withRenditions false leaves the
// renditions out.
func bag(t *testing.T, id string, payload map[string][]byte) []byte {
	return deposit(t, id, payload, true)
}

func deposit(t *testing.T, id string, payload map[string][]byte, withRenditions bool) []byte {
	t.Helper()
	sum := func(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
	names := make([]string, 0, len(payload))
	for n := range payload {
		names = append(names, n)
	}
	sort.Strings(names)
	var manifest bytes.Buffer
	for _, n := range names {
		fmt.Fprintf(&manifest, "%s  data/%s\n", sum(payload[n]), n)
	}
	files := []struct{ name, body string }{
		{"bag/bagit.txt", "BagIt-Version: 1.0\nTag-File-Character-Encoding: UTF-8\n"},
		{"bag/bag-info.txt", "External-Identifier: " + id + "\n"},
		{"bag/manifest-sha256.txt", manifest.String()},
	}
	for _, n := range names {
		files = append(files, struct{ name, body string }{"bag/data/" + n, string(payload[n])})
		if withRenditions && strings.HasSuffix(n, ".tif") {
			for _, r := range []string{"display.jpg", "thumb.jpg", "tiny.jpg"} {
				files = append(files, struct{ name, body string }{"renditions/3/" + r, r + " of " + n})
			}
			files = append(files, struct{ name, body string }{"renditions/3/recipe.yaml", "version: 3\nmaster: " + sum(payload[n]) + "\n"})
		}
	}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, f := range files {
		if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o644, Size: int64(len(f.body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(f.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// do sends the request to srv, or to the full URL path when srv is nil.
func do(t *testing.T, srv *httptest.Server, method, path string, body []byte, v any) *http.Response {
	t.Helper()
	if srv != nil {
		path = srv.URL + path
	}
	req, err := http.NewRequest(method, path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-tar")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if v != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, v); err != nil {
			t.Fatalf("%s %s: %v in %q", method, path, err, raw)
		}
	}
	return resp
}

var front = []byte("II*\x00the front of a print")

func TestReserveGivesAnItemIDUnderTheHomePerson(t *testing.T) {
	srv, dir := serveWritable(t)
	var r item.Receipt
	if resp := do(t, srv, "POST", "/people/1/items", nil, &r); resp.StatusCode != http.StatusCreated {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if r.Item != 0 || r.Home != 1 || r.Status != item.Reserved {
		t.Errorf("receipt %+v", r)
	}
	if _, err := os.Stat(filepath.Join(dir, "people/0/01/items/0.partial")); err != nil {
		t.Error(err)
	}
	if resp := do(t, srv, "POST", "/people/9/items", nil, nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("unknown person: %d", resp.StatusCode)
	}
	if resp := do(t, srv, "POST", "/people/x!y/items", nil, nil); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("bad id: %d", resp.StatusCode)
	}
}

func TestDepositAnswersAReceipt(t *testing.T) {
	srv, _ := serveWritable(t)
	do(t, srv, "POST", "/people/0/items", nil, nil)
	b := bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": []byte("a: 1\n")})
	var r item.Receipt
	if resp := do(t, srv, "PUT", "/items/0", b, &r); resp.StatusCode != http.StatusCreated {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if r.Status != item.Held || r.Item != 0 || r.Home != 0 || len(r.Payload) != 2 || r.Payload["data/front.tif"] == "" {
		t.Errorf("receipt %+v", r)
	}
	// the same bag again: held, not created anew
	var again item.Receipt
	if resp := do(t, srv, "PUT", "/items/0", b, &again); resp.StatusCode != http.StatusOK || again.Status != item.Held {
		t.Errorf("second deposit: %d %+v", resp.StatusCode, again)
	}
	var got item.Receipt
	if resp := do(t, srv, "GET", "/items/0", nil, &got); resp.StatusCode != http.StatusOK || got.Payload["data/front.tif"] != r.Payload["data/front.tif"] {
		t.Errorf("GET /items/0: %d %+v", resp.StatusCode, got)
	}
	if resp := do(t, srv, "GET", "/items/1", nil, nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET /items/1: %d", resp.StatusCode)
	}
}

func TestDepositRefusals(t *testing.T) {
	srv, _ := serveWritable(t)
	do(t, srv, "POST", "/people/0/items", nil, nil) // 0
	do(t, srv, "POST", "/people/1/items", nil, nil) // 1
	do(t, srv, "POST", "/people/0/items", nil, nil) // 2
	if resp := do(t, srv, "PUT", "/items/0", bag(t, "0", map[string][]byte{"front.tif": front}), nil); resp.StatusCode != http.StatusCreated {
		t.Fatalf("first deposit %d", resp.StatusCode)
	}
	var dup Refusal
	resp := do(t, srv, "PUT", "/items/1", bag(t, "1", map[string][]byte{"front.tif": front}), &dup)
	if resp.StatusCode != http.StatusConflict || dup.Status != "duplicate" || dup.DuplicateOf != 0 || dup.Home != 0 || dup.File != "data/front.tif" {
		t.Errorf("duplicate: %d %+v", resp.StatusCode, dup)
	}
	var conflict Refusal
	resp = do(t, srv, "PUT", "/items/0", bag(t, "0", map[string][]byte{"front.tif": []byte("other")}), &conflict)
	if resp.StatusCode != http.StatusConflict || conflict.Status != "conflict" {
		t.Errorf("conflict: %d %+v", resp.StatusCode, conflict)
	}
	if resp := do(t, srv, "PUT", "/items/2", bag(t, "0", map[string][]byte{"front.tif": []byte("another")}), nil); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong id in the bag: %d", resp.StatusCode)
	}
	if resp := do(t, srv, "PUT", "/items/2", []byte("not a tar"), nil); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("not a tar: %d", resp.StatusCode)
	}
	var bare Refusal
	resp = do(t, srv, "PUT", "/items/2", deposit(t, "2", map[string][]byte{"front.tif": []byte("another")}, false), &bare)
	if resp.StatusCode != http.StatusBadRequest || bare.Status != "renditions" || bare.File != "renditions/" {
		t.Errorf("no renditions: %d %+v", resp.StatusCode, bare)
	}
	if resp := do(t, srv, "PUT", "/items/7", bag(t, "7", map[string][]byte{"front.tif": []byte("x")}), nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("not reserved: %d", resp.StatusCode)
	}
	if resp := do(t, srv, "PUT", "/items/x!y", nil, nil); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("bad id: %d", resp.StatusCode)
	}
	var still item.Receipt
	if do(t, srv, "GET", "/items/1", nil, &still); still.Status != item.Reserved {
		t.Errorf("after refusal item 1 is %s", still.Status)
	}
}

// A page's receipt says so: kind is page for a bag holding page.yaml,
// photo otherwise, and absent while reserved (#72).
func TestTheReceiptNamesTheKind(t *testing.T) {
	srv, _ := serveWritable(t)
	var reserved map[string]any
	do(t, srv, "POST", "/people/0/items", nil, &reserved)
	if _, has := reserved["kind"]; has {
		t.Errorf("reserved receipt carries a kind: %v", reserved)
	}
	var r item.Receipt
	b := bag(t, "0", map[string][]byte{"page.tif": []byte("II*\x00a page as emailed"), "page.yaml": []byte("sender: A relative\n")})
	if resp := do(t, srv, "PUT", "/items/0", b, &r); resp.StatusCode != http.StatusCreated || r.Kind != item.Page {
		t.Errorf("page: %d %+v", resp.StatusCode, r)
	}
	do(t, srv, "POST", "/people/0/items", nil, nil)
	if resp := do(t, srv, "PUT", "/items/1", bag(t, "1", map[string][]byte{"front.tif": front, "photo.yaml": []byte("a: 1\n")}), &r); resp.StatusCode != http.StatusCreated || r.Kind != item.Photo {
		t.Errorf("photo: %d %+v", resp.StatusCode, r)
	}
}
