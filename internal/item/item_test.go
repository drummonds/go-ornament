package item

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/internal/pid"
)

// root is an empty archive: a people tree with no items.
func root(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, p := range []string{"0/00", "0/01"} {
		if err := os.MkdirAll(filepath.Join(dir, "people", p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func open(t *testing.T, dir string) *Items {
	t.Helper()
	items, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// bag is a BagIt bag as bytestone-scan writes one, as the tar the scanner
// deposits: payload is data/<name> → bytes. tags, if given, replaces a
// tag file after the manifests are made (to corrupt one).
func bag(t *testing.T, id string, payload map[string][]byte, tags ...[2]string) []byte {
	t.Helper()
	names := make([]string, 0, len(payload))
	for n := range payload {
		names = append(names, n)
	}
	sort.Strings(names)
	var manifest strings.Builder
	var octets int
	for _, n := range names {
		fmt.Fprintf(&manifest, "%s  data/%s\n", sum(payload[n]), n)
		octets += len(payload[n])
	}
	files := []struct{ name, body string }{
		{"bagit.txt", "BagIt-Version: 1.0\nTag-File-Character-Encoding: UTF-8\n"},
		{"bag-info.txt", fmt.Sprintf("Bagging-Date: 2026-10-24\nExternal-Identifier: %s\nExternal-Description: Megginch\nBytestone-Batch: 20261024-1\nBytestone-Load: 1\nPayload-Oxum: %d.%d\n", id, octets, len(payload))},
		{"manifest-sha256.txt", manifest.String()},
	}
	var tagManifest strings.Builder
	for _, f := range files {
		fmt.Fprintf(&tagManifest, "%s  %s\n", sum([]byte(f.body)), f.name)
	}
	files = append(files, struct{ name, body string }{"tagmanifest-sha256.txt", tagManifest.String()})
	for _, tg := range tags {
		for i := range files {
			if files[i].name == tg[0] {
				files[i].body = tg[1]
			}
		}
	}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	write := func(name string, body []byte) {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range files {
		write(f.name, []byte(f.body))
	}
	for _, n := range names {
		write("data/"+n, payload[n])
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

var (
	front    = []byte("II*\x00the front of a print, as scanned")
	photo    = []byte("description: Megginch\nbatch: 20261024-1\nload: 1\n")
	photoTwo = []byte("description: Megginch again\nbatch: 20261031-1\nload: 2\n")
)

func reserve(t *testing.T, items *Items, home pid.ID) pid.ID {
	t.Helper()
	id, err := items.Reserve(home)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestReserveHandsOutTheNextIDUnderTheHomePerson(t *testing.T) {
	dir := root(t)
	items := open(t, dir)
	if id := reserve(t, items, 0); id != 0 {
		t.Errorf("first id %s, want 0", id)
	}
	if id := reserve(t, items, 1); id != 1 {
		t.Errorf("second id %s, want 1", id)
	}
	if _, err := os.Stat(filepath.Join(dir, "people/0/01/items/1.partial")); err != nil {
		t.Error("reservation not on disk:", err)
	}
	r, ok := items.Get(1)
	if !ok || r.Status != Reserved || r.Home != 1 || r.Item != 1 {
		t.Errorf("Get(1) = %+v, %v", r, ok)
	}
	if _, ok := items.Get(2); ok {
		t.Error("Get(2): an id never reserved is known")
	}
}

func TestDepositHoldsTheBagAndReceiptsItsChecksums(t *testing.T) {
	dir := root(t)
	items := open(t, dir)
	id := reserve(t, items, 0)
	r, err := items.Deposit(id, bytes.NewReader(bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photo})))
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != Held || r.Item != 0 || r.Home != 0 {
		t.Errorf("receipt %+v", r)
	}
	if r.Payload["data/front.tif"] != sum(front) || r.Payload["data/photo.yaml"] != sum(photo) || len(r.Payload) != 2 {
		t.Errorf("payload %v", r.Payload)
	}
	for _, f := range []string{"bagit.txt", "bag-info.txt", "manifest-sha256.txt", "tagmanifest-sha256.txt", "data/front.tif", "data/photo.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, "people/0/00/items/0", f)); err != nil {
			t.Error(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "people/0/00/items/0.partial")); !errors.Is(err, os.ErrNotExist) {
		t.Error("the partial directory remains")
	}
	if got, ok := items.Get(id); !ok || got.Status != Held || got.Payload["data/front.tif"] != sum(front) {
		t.Errorf("Get after deposit = %+v, %v", got, ok)
	}
}

func TestTheSameBagTwiceIsOneItem(t *testing.T) {
	items := open(t, root(t))
	id := reserve(t, items, 0)
	b := bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photo})
	if _, err := items.Deposit(id, bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
	r, err := items.Deposit(id, bytes.NewReader(b))
	if err != nil || r.Status != Held {
		t.Errorf("second deposit: %+v, %v", r, err)
	}
}

func TestAnotherBagForAHeldIDIsAConflict(t *testing.T) {
	items := open(t, root(t))
	id := reserve(t, items, 0)
	if _, err := items.Deposit(id, bytes.NewReader(bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photo}))); err != nil {
		t.Fatal(err)
	}
	_, err := items.Deposit(id, bytes.NewReader(bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photoTwo})))
	if !errors.Is(err, ErrConflict) {
		t.Errorf("got %v, want ErrConflict", err)
	}
}

func TestDepositNeedsAReservation(t *testing.T) {
	items := open(t, root(t))
	_, err := items.Deposit(5, bytes.NewReader(bag(t, "5", map[string][]byte{"front.tif": front})))
	if !errors.Is(err, ErrNotReserved) {
		t.Errorf("got %v, want ErrNotReserved", err)
	}
}

func TestABadBagIsRefusedAndTheReservationKept(t *testing.T) {
	cases := []struct {
		name string
		bag  func(t *testing.T) []byte
	}{
		{"payload checksum wrong", func(t *testing.T) []byte {
			good := map[string][]byte{"front.tif": front, "photo.yaml": photo}
			m := fmt.Sprintf("%s  data/front.tif\n%s  data/photo.yaml\n", sum([]byte("other")), sum(photo))
			return bag(t, "0", good, [2]string{"manifest-sha256.txt", m})
		}},
		{"payload file not in the manifest", func(t *testing.T) []byte {
			m := fmt.Sprintf("%s  data/front.tif\n", sum(front))
			return bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photo}, [2]string{"manifest-sha256.txt", m})
		}},
		{"tag file checksum wrong", func(t *testing.T) []byte {
			return bag(t, "0", map[string][]byte{"front.tif": front}, [2]string{"bagit.txt", "BagIt-Version: 0.97\n"})
		}},
		{"another item's id", func(t *testing.T) []byte {
			return bag(t, "7", map[string][]byte{"front.tif": front})
		}},
		{"no manifest", func(t *testing.T) []byte {
			var buf bytes.Buffer
			tw := tar.NewWriter(&buf)
			_ = tw.WriteHeader(&tar.Header{Name: "data/front.tif", Mode: 0o644, Size: int64(len(front)), Typeflag: tar.TypeReg})
			_, _ = tw.Write(front)
			_ = tw.Close()
			return buf.Bytes()
		}},
		{"path outside the bag", func(t *testing.T) []byte {
			var buf bytes.Buffer
			tw := tar.NewWriter(&buf)
			_ = tw.WriteHeader(&tar.Header{Name: "../escape", Mode: 0o644, Size: 1, Typeflag: tar.TypeReg})
			_, _ = tw.Write([]byte("x"))
			_ = tw.Close()
			return buf.Bytes()
		}},
		{"not a tar", func(t *testing.T) []byte { return []byte("plainly not a tar archive at all") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := root(t)
			items := open(t, dir)
			id := reserve(t, items, 0)
			_, err := items.Deposit(id, bytes.NewReader(c.bag(t)))
			var bad *BagError
			if !errors.As(err, &bad) {
				t.Fatalf("got %v, want a BagError", err)
			}
			if r, ok := items.Get(id); !ok || r.Status != Reserved {
				t.Errorf("after refusal Get = %+v, %v; want reserved", r, ok)
			}
			if _, err := os.Stat(filepath.Join(dir, "people/0/00/items/0")); !errors.Is(err, os.ErrNotExist) {
				t.Error("a refused bag is in place")
			}
			if _, err := os.Stat(filepath.Join(dir, "escape")); !errors.Is(err, os.ErrNotExist) {
				t.Error("the tar wrote outside the bag")
			}
		})
	}
}

func TestAPictureAlreadyHeldIsADuplicateOfItsItem(t *testing.T) {
	items := open(t, root(t))
	first := reserve(t, items, 0)
	if _, err := items.Deposit(first, bytes.NewReader(bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photo}))); err != nil {
		t.Fatal(err)
	}
	// the same print scanned into another relative's box: same bytes, another record
	second := reserve(t, items, 1)
	_, err := items.Deposit(second, bytes.NewReader(bag(t, "1", map[string][]byte{"front.tif": front, "photo.yaml": photoTwo})))
	var dup *DuplicateError
	if !errors.As(err, &dup) {
		t.Fatalf("got %v, want a DuplicateError", err)
	}
	if dup.Of != first || dup.Home != 0 || dup.File != "data/front.tif" {
		t.Errorf("duplicate %+v", dup)
	}
	if r, _ := items.Get(second); r.Status != Reserved {
		t.Errorf("the duplicate's id is %s, want reserved", r.Status)
	}
}

func TestTheRecordIsNotAPicture(t *testing.T) {
	// two items whose photo.yaml happens to match are two items
	items := open(t, root(t))
	first := reserve(t, items, 0)
	if _, err := items.Deposit(first, bytes.NewReader(bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photo}))); err != nil {
		t.Fatal(err)
	}
	second := reserve(t, items, 0)
	if _, err := items.Deposit(second, bytes.NewReader(bag(t, "1", map[string][]byte{"front.tif": []byte("II*\x00another print"), "photo.yaml": photo}))); err != nil {
		t.Errorf("got %v, want held", err)
	}
}

func TestOpenFindsWhatIsHeldAndReserved(t *testing.T) {
	dir := root(t)
	items := open(t, dir)
	first := reserve(t, items, 0)
	if _, err := items.Deposit(first, bytes.NewReader(bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photo}))); err != nil {
		t.Fatal(err)
	}
	reserve(t, items, 1) // 1, left reserved
	again := open(t, dir)
	if r, ok := again.Get(0); !ok || r.Status != Held || r.Home != 0 || r.Payload["data/front.tif"] != sum(front) {
		t.Errorf("Get(0) = %+v, %v", r, ok)
	}
	if r, ok := again.Get(1); !ok || r.Status != Reserved || r.Home != 1 {
		t.Errorf("Get(1) = %+v, %v", r, ok)
	}
	if id := reserve(t, again, 0); id != 2 {
		t.Errorf("next id %s, want 2", id)
	}
	_, err := again.Deposit(2, bytes.NewReader(bag(t, "2", map[string][]byte{"front.tif": front, "photo.yaml": photoTwo})))
	var dup *DuplicateError
	if !errors.As(err, &dup) || dup.Of != 0 {
		t.Errorf("after reopening, a held picture is not found: %v", err)
	}
}
