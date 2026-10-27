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

	"git.bytestone.uk/hum3/life-weaver/pid"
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

// file is one entry of a deposit tar.
type file struct{ name, body string }

// bagFiles is a BagIt bag as bytestone-scan writes one, relative to the
// bag's directory: payload is data/<name> → bytes. tags, if given,
// replaces a tag file after the manifests are made (to corrupt one).
func bagFiles(t *testing.T, id string, payload map[string][]byte, tags ...[2]string) []file {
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
	files := []file{
		{"bagit.txt", "BagIt-Version: 1.0\nTag-File-Character-Encoding: UTF-8\n"},
		{"bag-info.txt", fmt.Sprintf("Bagging-Date: 2026-10-24\nExternal-Identifier: %s\nExternal-Description: Megginch\nBytestone-Batch: 20261024-1\nBytestone-Load: 1\nPayload-Oxum: %d.%d\n", id, octets, len(payload))},
		{"manifest-sha256.txt", manifest.String()},
	}
	var tagManifest strings.Builder
	for _, f := range files {
		fmt.Fprintf(&tagManifest, "%s  %s\n", sum([]byte(f.body)), f.name)
	}
	files = append(files, file{"tagmanifest-sha256.txt", tagManifest.String()})
	for _, tg := range tags {
		for i := range files {
			if files[i].name == tg[0] {
				files[i].body = tg[1]
			}
		}
	}
	for _, n := range names {
		files = append(files, file{"data/" + n, string(payload[n])})
	}
	return files
}

// recipe is the recipe version the test scanner develops at.
const recipe = "3"

// renditionFiles is one master's renditions as the scanner makes them,
// under dir (renditions/<recipe>/, or its back/): the three JPEGs and the
// recipe naming the master.
func renditionFiles(dir string, master []byte) []file {
	return []file{
		{dir + "display.jpg", "\xff\xd8display of " + string(master)},
		{dir + "thumb.jpg", "\xff\xd8thumb of " + string(master)},
		{dir + "tiny.jpg", "\xff\xd8tiny of " + string(master)},
		{dir + "recipe.yaml", fmt.Sprintf("version: %s\nmaster: %s\nskew: 0.3\n", recipe, sum(master))},
	}
}

// renditions is the renditions/ part of a whole deposit for payload: the
// front's at renditions/<recipe>/, the back's (a picture named back.*)
// under back/.
func renditions(payload map[string][]byte) []file {
	var files []file
	for name, body := range payload {
		if !picture(name) {
			continue
		}
		dir := "renditions/" + recipe + "/"
		if strings.HasPrefix(name, "back.") {
			dir += "back/"
		}
		files = append(files, renditionFiles(dir, body)...)
	}
	return files
}

// under prefixes every file's name with dir.
func under(dir string, files []file) []file {
	out := make([]file, len(files))
	for i, f := range files {
		out[i] = file{dir + f.name, f.body}
	}
	return out
}

// tarOf is a tar of files, in order.
func tarOf(t *testing.T, files ...[]file) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, fs := range files {
		for _, f := range fs {
			if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o644, Size: int64(len(f.body)), Typeflag: tar.TypeReg}); err != nil {
				t.Fatal(err)
			}
			if _, err := tw.Write([]byte(f.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// bag is a whole deposit as bytestone-scan sends one: the bag for item id
// under bag/ and every master's renditions under renditions/<recipe>/.
func bag(t *testing.T, id string, payload map[string][]byte, tags ...[2]string) []byte {
	t.Helper()
	return tarOf(t, under("bag/", bagFiles(t, id, payload, tags...)), renditions(payload))
}

var (
	front    = []byte("II*\x00the front of a print, as scanned")
	back     = []byte("II*\x00the back of the print, what is written there")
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
			return tarOf(t, []file{{"bag/data/front.tif", string(front)}}, renditions(map[string][]byte{"front.tif": front}))
		}},
		{"the bag at the root, not under bag/", func(t *testing.T) []byte {
			payload := map[string][]byte{"front.tif": front}
			return tarOf(t, bagFiles(t, "0", payload), renditions(payload))
		}},
		{"path outside the deposit", func(t *testing.T) []byte {
			return tarOf(t, []file{{"../escape", "x"}})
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
				t.Error("the tar wrote outside the deposit")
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

func TestADepositPlacesTheRenditionsBesideTheBag(t *testing.T) {
	dir := root(t)
	items := open(t, dir)
	id := reserve(t, items, 0)
	payload := map[string][]byte{"front.tif": front, "back.tif": back, "photo.yaml": photo}
	r, err := items.Deposit(id, bytes.NewReader(bag(t, "0", payload)))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Payload) != 3 {
		t.Errorf("payload %v", r.Payload)
	}
	for _, f := range []string{"display.jpg", "thumb.jpg", "tiny.jpg", "recipe.yaml", "back/display.jpg", "back/thumb.jpg", "back/tiny.jpg", "back/recipe.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, "people/0/00/renditions/0", recipe, f)); err != nil {
			t.Error(err)
		}
	}
	got, err := os.ReadFile(filepath.Join(dir, "people/0/00/renditions/0", recipe, "back/display.jpg"))
	if err != nil || string(got) != "\xff\xd8display of "+string(back) {
		t.Errorf("back/display.jpg = %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "people/0/00/items/0/renditions")); !errors.Is(err, os.ErrNotExist) {
		t.Error("the renditions are inside the bag")
	}
	if _, err := os.Stat(filepath.Join(dir, "people/0/00/items/0/bag")); !errors.Is(err, os.ErrNotExist) {
		t.Error("the bag is nested under items/0/bag")
	}
}

func TestADepositWithoutItsRenditionsIsRefused(t *testing.T) {
	frontOnly := map[string][]byte{"front.tif": front, "photo.yaml": photo}
	both := map[string][]byte{"front.tif": front, "back.tif": back, "photo.yaml": photo}
	rd := "renditions/" + recipe + "/"
	cases := []struct {
		name string
		tar  func(t *testing.T) []byte
		file string // the path the refusal names
	}{
		{"no renditions at all", func(t *testing.T) []byte {
			return tarOf(t, under("bag/", bagFiles(t, "0", frontOnly)))
		}, "renditions/"},
		{"a file missing", func(t *testing.T) []byte {
			rs := renditionFiles(rd, front)
			return tarOf(t, under("bag/", bagFiles(t, "0", frontOnly)), rs[:1], rs[2:])
		}, rd + "thumb.jpg"},
		{"the back master has none", func(t *testing.T) []byte {
			return tarOf(t, under("bag/", bagFiles(t, "0", both)), renditionFiles(rd, front))
		}, "data/back.tif"},
		{"a recipe naming a master not in the bag", func(t *testing.T) []byte {
			return tarOf(t, under("bag/", bagFiles(t, "0", frontOnly)), renditionFiles(rd, []byte("some other scan")))
		}, rd + "recipe.yaml"},
		{"two recipe versions", func(t *testing.T) []byte {
			return tarOf(t, under("bag/", bagFiles(t, "0", frontOnly)), renditionFiles(rd, front), renditionFiles("renditions/4/", front))
		}, "renditions/"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := root(t)
			items := open(t, dir)
			id := reserve(t, items, 0)
			_, err := items.Deposit(id, bytes.NewReader(c.tar(t)))
			var missing *RenditionError
			if !errors.As(err, &missing) {
				t.Fatalf("got %v, want a RenditionError", err)
			}
			if missing.File != c.file {
				t.Errorf("names %q, want %q", missing.File, c.file)
			}
			if r, ok := items.Get(id); !ok || r.Status != Reserved {
				t.Errorf("after refusal Get = %+v, %v; want reserved", r, ok)
			}
			if _, err := os.Stat(filepath.Join(dir, "people/0/00/items/0")); !errors.Is(err, os.ErrNotExist) {
				t.Error("a refused bag is in place")
			}
			if _, err := os.Stat(filepath.Join(dir, "people/0/00/renditions/0")); !errors.Is(err, os.ErrNotExist) {
				t.Error("a refused deposit's renditions are in place")
			}
		})
	}
}

func TestADuplicateLeavesNoRenditions(t *testing.T) {
	dir := root(t)
	items := open(t, dir)
	first := reserve(t, items, 0)
	if _, err := items.Deposit(first, bytes.NewReader(bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photo}))); err != nil {
		t.Fatal(err)
	}
	second := reserve(t, items, 1)
	_, err := items.Deposit(second, bytes.NewReader(bag(t, "1", map[string][]byte{"front.tif": front, "photo.yaml": photoTwo})))
	var dup *DuplicateError
	if !errors.As(err, &dup) {
		t.Fatalf("got %v, want a DuplicateError", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "people/0/01/renditions/1")); !errors.Is(err, os.ErrNotExist) {
		t.Error("the duplicate's renditions are in place")
	}
}

func TestTheSameBagAgainKeepsTheRenditionsInPlace(t *testing.T) {
	dir := root(t)
	items := open(t, dir)
	id := reserve(t, items, 0)
	payload := map[string][]byte{"front.tif": front, "photo.yaml": photo}
	if _, err := items.Deposit(id, bytes.NewReader(bag(t, "0", payload))); err != nil {
		t.Fatal(err)
	}
	// the scanner retries with the same bag but a re-developed rendition
	redone := renditionFiles("renditions/"+recipe+"/", front)
	redone[0].body = "\xff\xd8display, developed again"
	r, err := items.Deposit(id, bytes.NewReader(tarOf(t, under("bag/", bagFiles(t, "0", payload)), redone)))
	if err != nil || r.Status != Held {
		t.Fatalf("second deposit: %+v, %v", r, err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "people/0/00/renditions/0", recipe, "display.jpg"))
	if string(got) != "\xff\xd8display of "+string(front) {
		t.Errorf("display.jpg replaced: %q", got)
	}
}

// Homed is the receipts of every item homed with a person, held and
// reserved alike, in item-id order; nothing for a person with none.
func TestHomedListsAPersonsItemsInIDOrder(t *testing.T) {
	root := t.TempDir()
	it, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ids := []pid.ID{}
	for _, home := range []pid.ID{1, 2, 1, 1} { // items 0..3: 0, 2, 3 are person 1's
		id, err := it.Reserve(home)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	got := it.Homed(1)
	if len(got) != 3 || got[0].Item != ids[0] || got[1].Item != ids[2] || got[2].Item != ids[3] {
		t.Errorf("person 1: %+v", got)
	}
	for _, r := range got {
		if r.Home != 1 || r.Status != Reserved {
			t.Errorf("receipt %+v", r)
		}
	}
	if got := it.Homed(2); len(got) != 1 || got[0].Item != ids[1] {
		t.Errorf("person 2: %+v", got)
	}
	if got := it.Homed(3); len(got) != 0 {
		t.Errorf("person 3: %+v", got)
	}
}

var (
	page     = []byte("\xff\xd8a page of prints, as emailed")
	pageYAML = []byte("sender: A relative\nreceived: 2026-10-27\nformat: JPEG\nppi: 300\n")
)

// The receipt names the item's kind: a bag with page.yaml is a page, any
// other a photo; a reserved id has no kind yet (#72).
func TestTheReceiptNamesTheKind(t *testing.T) {
	dir := root(t)
	items := open(t, dir)
	photoID := reserve(t, items, 0)
	if r, _ := items.Get(photoID); r.Kind != "" {
		t.Errorf("reserved: kind %q, want none", r.Kind)
	}
	r, err := items.Deposit(photoID, bytes.NewReader(bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photo})))
	if err != nil || r.Kind != Photo {
		t.Errorf("photo: %+v, %v", r, err)
	}
	pageID := reserve(t, items, 0)
	r, err = items.Deposit(pageID, bytes.NewReader(bag(t, "1", map[string][]byte{"page.jpg": page, "page.yaml": pageYAML})))
	if err != nil || r.Kind != Page || r.Payload["data/page.jpg"] != sum(page) {
		t.Errorf("page: %+v, %v", r, err)
	}
	bare := reserve(t, items, 0)
	if r, err := items.Deposit(bare, bytes.NewReader(bag(t, "2", map[string][]byte{"front.tif": []byte("II*\x00a print, no record")}))); err != nil || r.Kind != Photo {
		t.Errorf("no record: %+v, %v", r, err)
	}
	again := open(t, dir)
	if r, _ := again.Get(pageID); r.Kind != Page {
		t.Errorf("after reopening, page %s is %q", pageID, r.Kind)
	}
	if r, _ := again.Get(photoID); r.Kind != Photo {
		t.Errorf("after reopening, photo %s is %q", photoID, r.Kind)
	}
}

func TestABagWithBothRecordsIsBad(t *testing.T) {
	items := open(t, root(t))
	id := reserve(t, items, 0)
	_, err := items.Deposit(id, bytes.NewReader(bag(t, "0", map[string][]byte{"front.tif": front, "photo.yaml": photo, "page.yaml": pageYAML})))
	var bad *BagError
	if !errors.As(err, &bad) {
		t.Fatalf("got %v, want a BagError", err)
	}
	if r, _ := items.Get(id); r.Status != Reserved {
		t.Errorf("after refusal the id is %s", r.Status)
	}
}

// A page's picture needs its renditions like any other.
func TestAPageWithoutRenditionsIsRefused(t *testing.T) {
	items := open(t, root(t))
	id := reserve(t, items, 0)
	_, err := items.Deposit(id, bytes.NewReader(tarOf(t, under("bag/", bagFiles(t, "0", map[string][]byte{"page.jpg": page, "page.yaml": pageYAML})))))
	var missing *RenditionError
	if !errors.As(err, &missing) {
		t.Fatalf("got %v, want a RenditionError", err)
	}
}
