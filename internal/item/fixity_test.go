package item

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// #87: an item's fixity is its checksums recomputed from the bag on disk,
// file by file, not the manifest the index read at start: a held bag that
// is whole is sound; a payload or tag file that hashes otherwise, a
// listed file that is gone, a file under data/ the manifest does not
// list, or a manifest that is not the one indexed, is each a failure
// named by file. A picture no rendition's recipe names is reported as
// unrendered, which is a want, not a fault: the master is whole. A
// reserved id has nothing to check and is not sound.
func TestFixityRecomputesAHeldItemsChecksums(t *testing.T) {
	dir := root(t)
	items := open(t, dir)
	id := reserve(t, items, 0)
	if _, err := items.Deposit(id, bytes.NewReader(bag(t, id.String(), map[string][]byte{"front.tif": front, "back.tif": back, "photo.yaml": photo}))); err != nil {
		t.Fatal(err)
	}
	f, ok := items.Fixity(id)
	if !ok || !f.Sound || f.Status != Held || f.Home != 0 || f.Item != id || len(f.Failures) != 0 {
		t.Fatalf("a whole bag: %+v %v, want sound", f, ok)
	}
	if f.Checked != 6 { // three payload files, three tag files
		t.Errorf("checked %d files, want 6", f.Checked)
	}
	if f.Payload["data/front.tif"] != sum(front) || len(f.Payload) != 3 {
		t.Errorf("payload %v, want the manifest as on disk", f.Payload)
	}

	bagDir := items.dir(0, id)
	write(t, filepath.Join(bagDir, "data", "front.tif"), []byte("II*\x00bit rot"))
	if err := os.Remove(filepath.Join(bagDir, "data", "back.tif")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(bagDir, "data", "stray.jpg"), []byte("\xff\xd8"))
	write(t, filepath.Join(bagDir, "bagit.txt"), []byte("BagIt-Version: 0.97\n"))
	f, _ = items.Fixity(id)
	want := []Failure{
		{"bagit.txt", "sha256 does not match the manifest"},
		{"data/back.tif", "in the manifest but not the bag"},
		{"data/front.tif", "sha256 does not match the manifest"},
		{"data/stray.jpg", "not in the manifest"},
	}
	if f.Sound || len(f.Failures) != len(want) {
		t.Fatalf("a damaged bag: %+v, want %v", f, want)
	}
	for i, w := range want {
		if f.Failures[i] != w {
			t.Errorf("failure %d: %+v, want %+v", i, f.Failures[i], w)
		}
	}

	// the manifest rewritten to match the damage: the index still knows
	// what was deposited
	write(t, filepath.Join(bagDir, "manifest-sha256.txt"), []byte(sum([]byte("II*\x00bit rot"))+"  data/front.tif\n"))
	f, _ = items.Fixity(id)
	if f.Sound || len(f.Failures) == 0 || f.Failures[len(f.Failures)-1].File != "manifest-sha256.txt" {
		t.Errorf("a rewritten manifest: %+v, want a failure on manifest-sha256.txt", f)
	}

	// every picture has a rendition naming it, or is reported wanting one
	unrendered := reserve(t, items, 0)
	if _, err := items.Deposit(unrendered, bytes.NewReader(bag(t, unrendered.String(), map[string][]byte{"front.tif": []byte("II*\x00another"), "back.tif": []byte("II*\x00its back"), "photo.yaml": photoTwo}))); err != nil {
		t.Fatal(err)
	}
	if f, _ := items.Fixity(unrendered); len(f.Unrendered) != 0 {
		t.Errorf("with its renditions: %v, want none unrendered", f.Unrendered)
	}
	if err := os.RemoveAll(filepath.Join(items.renditions(0, unrendered), recipe, "back")); err != nil {
		t.Fatal(err)
	}
	if f, _ := items.Fixity(unrendered); len(f.Unrendered) != 1 || f.Unrendered[0] != "data/back.tif" || !f.Sound {
		t.Errorf("the back's renditions gone: %+v, want data/back.tif unrendered, the bag still sound", f)
	}
	if err := os.RemoveAll(items.renditions(0, unrendered)); err != nil {
		t.Fatal(err)
	}
	if f, _ := items.Fixity(unrendered); len(f.Unrendered) != 2 || f.Unrendered[0] != "data/back.tif" || f.Unrendered[1] != "data/front.tif" {
		t.Errorf("no renditions at all: %v, want both pictures unrendered, in order", f.Unrendered)
	}

	reserved := reserve(t, items, 1)
	f, ok = items.Fixity(reserved)
	if !ok || f.Sound || f.Status != Reserved || f.Checked != 0 {
		t.Errorf("a reserved id: %+v %v, want reserved, nothing checked, not sound", f, ok)
	}
	if _, ok := items.Fixity(99); ok {
		t.Error("an id never reserved has a fixity")
	}
	if held := items.Held(); len(held) != 2 || held[0] != id || held[1] != unrendered {
		t.Errorf("Held() = %v, want [%s %s]: the held ids, not the reserved one", held, id, unrendered)
	}
}

// write writes body to path, or fails the test.
func write(t *testing.T, path string, body []byte) {
	t.Helper()
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
}
