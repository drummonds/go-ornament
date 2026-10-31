package item

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"git.bytestone.uk/hum3/life-weaver/pid"
)

// Fixity is an item's checksums recomputed from the bag on disk (#87):
// what the files are now, where the receipt says what the manifest said
// when the item was indexed.
type Fixity struct {
	Item   pid.ID `json:"item"`
	Home   pid.ID `json:"home"`
	Status Status `json:"status"`
	// Payload is the manifest as it is on disk: path within the bag →
	// sha256; what the files were checked against.
	Payload map[string]string `json:"payload,omitempty"`
	// Checked is the files hashed: the payload's and the tag files'.
	Checked int `json:"checked"`
	// Failures is everything wrong with the bag, by file; none for a bag
	// that is whole.
	Failures []Failure `json:"failures,omitempty"`
	// Sound: held, and nothing wrong. A reserved id is not sound.
	Sound bool `json:"sound"`
	// Unrendered are the pictures in the payload no rendition's recipe
	// names, in file order: whole, but not shown until re-developed. A
	// want, not a fault; renditions are rebuilt, not preserved.
	Unrendered []string `json:"unrendered,omitempty"`
}

// Failure is one thing wrong with a held bag.
type Failure struct {
	File   string `json:"file"`
	Reason string `json:"reason"`
}

// Reasons a file fails its fixity.
const (
	mismatch = "sha256 does not match the manifest"
	gone     = "in the manifest but not the bag"
	unlisted = "not in the manifest"
	changed  = "not the manifest indexed when the service started"
)

// Fixity recomputes the item's checksums from disk and reports every
// failure; false for an id never reserved. The bag is hashed without the
// lock, so a deposit is not held up by it.
func (it *Items) Fixity(id pid.ID) (Fixity, bool) {
	it.mu.Lock()
	e, ok := it.items[id]
	if !ok {
		it.mu.Unlock()
		return Fixity{}, false
	}
	f := Fixity{Item: id, Home: e.home, Status: e.status}
	indexed := e.payload
	it.mu.Unlock()
	if f.Status != Held {
		return f, true
	}
	f.Payload, f.Checked, f.Failures = audit(it.dir(f.Home, id), id, indexed)
	f.Sound = len(f.Failures) == 0
	f.Unrendered = unrendered(f.Payload, it.renditions(f.Home, id))
	return f, true
}

// Held is every held item's id, in order.
func (it *Items) Held() []pid.ID {
	it.mu.Lock()
	defer it.mu.Unlock()
	var ids []pid.ID
	for id, e := range it.items {
		if e.status == Held {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// audit checks the bag at dir as verify does at deposit, but goes on
// past the first fault and names them all: bag-info.txt names id, every
// file the tag manifest and the payload manifest list hashes as listed,
// nothing under data/ is unlisted, and the payload manifest is the one
// indexed. It returns the payload manifest as on disk, the files hashed
// and the failures, in file order, the manifest's own last.
func audit(dir string, id pid.ID, indexed map[string]string) (payload map[string]string, checked int, failures []Failure) {
	fail := func(file, reason string) { failures = append(failures, Failure{file, reason}) }
	if info, err := tags(filepath.Join(dir, "bag-info.txt")); err != nil {
		fail("bag-info.txt", err.Error())
	} else if got := info["External-Identifier"]; got != id.String() {
		fail("bag-info.txt", "External-Identifier "+got+" is not item "+id.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "bagit.txt")); err != nil {
		fail("bagit.txt", gone)
	}
	hashAll := func(m map[string]string) {
		for file, want := range m {
			got, err := hashFile(filepath.Join(dir, filepath.FromSlash(file)))
			switch {
			case errors.Is(err, fs.ErrNotExist):
				fail(file, gone)
			case err != nil:
				fail(file, err.Error())
			default:
				checked++
				if got != want {
					fail(file, mismatch)
				}
			}
		}
	}
	if tagManifest, err := manifest(filepath.Join(dir, "tagmanifest-sha256.txt")); err == nil {
		hashAll(tagManifest)
	} else if !errors.Is(err, fs.ErrNotExist) {
		fail("tagmanifest-sha256.txt", err.Error())
	}
	payload, err := Manifest(dir)
	if err != nil {
		payload = nil
		fail("manifest-sha256.txt", err.Error())
	} else {
		hashAll(payload)
		_ = filepath.WalkDir(filepath.Join(dir, "data"), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, _ := filepath.Rel(dir, p)
			if _, listed := payload[filepath.ToSlash(rel)]; !listed {
				fail(filepath.ToSlash(rel), unlisted)
			}
			return nil
		})
	}
	sort.Slice(failures, func(i, j int) bool { return failures[i].File < failures[j].File })
	if err == nil && !sameManifest(payload, indexed) {
		fail("manifest-sha256.txt", changed)
	}
	return payload, checked, failures
}

// unrendered is each picture in payload that no recipe.yaml under the
// item's renditions names as its master, in file order.
func unrendered(payload map[string]string, renditions string) []string {
	named := map[string]bool{}
	_ = filepath.WalkDir(renditions, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "recipe.yaml" {
			return nil
		}
		if master, err := recipeMaster(p); err == nil {
			named[master] = true
		}
		return nil
	})
	var want []string
	for file, sum := range payload {
		if picture(file) && !named[sum] {
			want = append(want, file)
		}
	}
	sort.Strings(want)
	return want
}

// hashFile is the sha256 of the file at path, in hex.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
