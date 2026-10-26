package archive

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/internal/item"
	"git.bytestone.uk/hum3/life-weaver/pid"
)

// serveWithItems serves the fixture with items reserved: n of them homed
// with person 0, and one with person 1 reserved after the first of 0's.
func serveWithItems(t *testing.T, n int) (string, []pid.ID) {
	t.Helper()
	srv, root := serveWritable(t)
	items, err := item.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	var ids []pid.ID
	for i := 0; i < n; i++ {
		id, err := items.Reserve(0)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
		if i == 0 {
			if _, err := items.Reserve(1); err != nil {
				t.Fatal(err)
			}
		}
	}
	srv.Close()
	srv, _ = serveAt(t, root)
	return srv.URL, ids
}

func listItems(t *testing.T, url, path string) ([]item.Receipt, *http.Response) {
	t.Helper()
	var got []item.Receipt
	resp := do(t, nil, http.MethodGet, url+path, nil, &got)
	return got, resp
}

func TestPersonItemsAreTheReceiptsHomedWithThePersonInIDOrder(t *testing.T) {
	url, ids := serveWithItems(t, 2) // person 0: items 0 and 2; person 1: item 1
	got, resp := listItems(t, url, "/people/0/items")
	if resp.StatusCode != http.StatusOK || len(got) != 2 {
		t.Fatalf("%d, %+v", resp.StatusCode, got)
	}
	for i, r := range got {
		if r.Item != ids[i] || r.Home != 0 || r.Status != item.Reserved {
			t.Errorf("receipt %d: %+v", i, r)
		}
	}
	if link := resp.Header.Get("Link"); link != "" {
		t.Errorf("Link %q on a whole listing", link)
	}
	got, _ = listItems(t, url, "/people/1/items")
	if len(got) != 1 || got[0].Item != 1 {
		t.Errorf("person 1: %+v", got)
	}
}

func TestPersonItemsHeldCarryThePayload(t *testing.T) {
	srv, _ := serveWritable(t)
	var receipt item.Receipt
	do(t, srv, http.MethodPost, "/people/0/items", nil, &receipt)
	do(t, srv, http.MethodPut, "/items/"+receipt.Item.String(), bag(t, receipt.Item.String(), map[string][]byte{"front.tif": front}), nil)
	got, _ := listItems(t, srv.URL, "/people/0/items")
	if len(got) != 1 || got[0].Status != item.Held || got[0].Payload["data/front.tif"] == "" {
		t.Errorf("%+v", got)
	}
}

func TestPersonItemsNoneIsAnEmptyArray(t *testing.T) {
	srv := serve(t)
	resp, err := http.Get(srv.URL + "/people/0/items")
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

func TestPersonItemsPagesByAfterAndLimit(t *testing.T) {
	url, ids := serveWithItems(t, 3) // person 0: items 0, 2, 3
	got, resp := listItems(t, url, "/people/0/items?limit=2")
	if len(got) != 2 || got[0].Item != ids[0] || got[1].Item != ids[1] {
		t.Fatalf("first page %+v", got)
	}
	want := fmt.Sprintf(`</people/0/items?after=%s&limit=2>; rel="next"`, ids[1])
	if link := resp.Header.Get("Link"); link != want {
		t.Errorf("Link %q, want %q", link, want)
	}
	got, resp = listItems(t, url, fmt.Sprintf("/people/0/items?limit=2&after=%s", ids[1]))
	if len(got) != 1 || got[0].Item != ids[2] {
		t.Errorf("second page %+v", got)
	}
	if link := resp.Header.Get("Link"); link != "" {
		t.Errorf("Link %q on the last page", link)
	}
}

func TestPersonItemsPageIsAtMostMaxPage(t *testing.T) {
	url, ids := serveWithItems(t, MaxPage+1)
	for _, q := range []string{"", "?limit=5000"} {
		got, resp := listItems(t, url, "/people/0/items"+q)
		if len(got) != MaxPage {
			t.Fatalf("%q: %d receipts, want %d", q, len(got), MaxPage)
		}
		want := fmt.Sprintf(`</people/0/items?after=%s&limit=%d>; rel="next"`, ids[MaxPage-1], MaxPage)
		if link := resp.Header.Get("Link"); link != want {
			t.Errorf("%q: Link %q, want %q", q, link, want)
		}
	}
	got, resp := listItems(t, url, fmt.Sprintf("/people/0/items?after=%s", ids[MaxPage-1]))
	if len(got) != 1 || got[0].Item != ids[MaxPage] || resp.Header.Get("Link") != "" {
		t.Errorf("last page: %d receipts, Link %q", len(got), resp.Header.Get("Link"))
	}
}

func TestPersonItemsRefusals(t *testing.T) {
	srv := serve(t)
	cases := map[string]int{
		"/people/9/items":          http.StatusNotFound,
		"/people/u/items":          http.StatusBadRequest,
		"/people/0/items?limit=0":  http.StatusBadRequest,
		"/people/0/items?limit=-1": http.StatusBadRequest,
		"/people/0/items?limit=x":  http.StatusBadRequest,
		"/people/0/items?after=u":  http.StatusBadRequest,
	}
	for path, want := range cases {
		if resp := get(t, srv, path, nil); resp.StatusCode != want {
			t.Errorf("%s: %d, want %d", path, resp.StatusCode, want)
		}
	}
}
