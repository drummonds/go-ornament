// Package item is the archive's items: one BagIt bag per archived thing,
// kept in its home person's items/ (docs/archive.md). Item ids are one
// Crockford series across every person, separate from person ids. The
// archive service hands an id out (Reserve), takes the bag for it
// (Deposit) and answers with a receipt: the bag is held, its checksums
// verified, or it is refused.
package item

import (
	"archive/tar"
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"git.bytestone.uk/hum3/life-weaver/internal/pid"
)

// Status is where an item id stands.
type Status string

const (
	// Reserved: the id is given out for a home person; no bag is held yet.
	Reserved Status = "reserved"
	// Held: the bag is in place, every checksum in its manifests verified.
	Held Status = "held"
)

// Receipt is the archive's answer about one item id.
type Receipt struct {
	Item   pid.ID `json:"item"`
	Home   pid.ID `json:"home"`
	Status Status `json:"status"`
	// Payload is the held bag's manifest: path within the bag → sha256.
	Payload map[string]string `json:"payload,omitempty"`
}

var (
	// ErrNotReserved: no such item id has been reserved or held.
	ErrNotReserved = errors.New("item not reserved")
	// ErrConflict: the id holds a bag with other checksums than the one sent.
	ErrConflict = errors.New("item already held with other contents")
)

// A BagError is a bag the archive will not hold: not a tar, a path outside
// the bag, a manifest missing or wrong, or another item's id in it.
type BagError struct{ Reason string }

func (e *BagError) Error() string { return "bad bag: " + e.Reason }

// A DuplicateError is a picture the archive already holds, byte for byte,
// as part of item Of, homed with Home.
type DuplicateError struct {
	Of   pid.ID
	Home pid.ID
	File string // the picture's path in the bag sent
}

func (e *DuplicateError) Error() string {
	return fmt.Sprintf("%s duplicates item %s (home %s)", e.File, e.Of, e.Home)
}

type entry struct {
	home    pid.ID
	status  Status
	payload map[string]string
}

// Items is the archive's items under one root, the directory holding people/.
type Items struct {
	root     string
	mu       sync.Mutex
	next     pid.ID
	items    map[pid.ID]*entry
	pictures map[string]pid.ID // sha256 of a picture held → its item
}

// Open indexes the items under root: every people/<dir>/items/<id> held,
// with its manifest, and every <id>.partial reserved.
func Open(root string) (*Items, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	it := &Items{root: root, items: map[pid.ID]*entry{}, pictures: map[string]pid.ID{}}
	people := filepath.Join(root, "people")
	err = filepath.WalkDir(people, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		switch d.Name() {
		case "files", "renditions", "derived":
			return filepath.SkipDir
		case "items":
			rel, _ := filepath.Rel(people, filepath.Dir(p))
			home, err := pid.ParseDir(filepath.ToSlash(rel))
			if err != nil {
				return nil // not a person's directory
			}
			if err := it.index(home, p); err != nil {
				return err
			}
			return filepath.SkipDir
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	return it, err
}

// index reads one person's items/ directory.
func (it *Items) index(home pid.ID, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, d := range entries {
		if !d.IsDir() {
			continue
		}
		name, reserved := strings.CutSuffix(d.Name(), partial)
		id, err := pid.Parse(name)
		if err != nil || id.String() != name {
			continue
		}
		if _, dup := it.items[id]; dup {
			return fmt.Errorf("item %s is under two people", id)
		}
		e := &entry{home: home, status: Reserved}
		if !reserved {
			payload, err := readManifest(filepath.Join(dir, d.Name()))
			if err != nil {
				return fmt.Errorf("item %s: %w", id, err)
			}
			e.status, e.payload = Held, payload
			it.remember(id, payload)
		}
		it.items[id] = e
		it.next = max(it.next, id+1)
	}
	return nil
}

const partial = ".partial"

func (it *Items) dir(home, id pid.ID) string {
	return filepath.Join(it.root, "people", filepath.FromSlash(home.Dir()), "items", id.String())
}

// Reserve gives out the next item id for a bag homed with home, and marks
// it on disk so the id stays taken across restarts.
func (it *Items) Reserve(home pid.ID) (pid.ID, error) {
	it.mu.Lock()
	defer it.mu.Unlock()
	id := it.next
	if err := os.MkdirAll(it.dir(home, id)+partial, 0o755); err != nil {
		return 0, err
	}
	it.items[id] = &entry{home: home, status: Reserved}
	it.next = id + 1
	return id, nil
}

// Get is the receipt for id: reserved, or held with its manifest.
func (it *Items) Get(id pid.ID) (Receipt, bool) {
	it.mu.Lock()
	defer it.mu.Unlock()
	e, ok := it.items[id]
	if !ok {
		return Receipt{}, false
	}
	return e.receipt(id), true
}

func (e *entry) receipt(id pid.ID) Receipt {
	return Receipt{Item: id, Home: e.home, Status: e.status, Payload: e.payload}
}

// Deposit takes the bag for a reserved id, as a tar of the bag's directory
// (bagit.txt, bag-info.txt, the manifests, data/), verifies it and puts it
// in place. The same bag for a held id is held again (the receipt is the
// same); another bag for it is ErrConflict; a bag holding a picture some
// item already holds is a DuplicateError, and the id stays reserved.
func (it *Items) Deposit(id pid.ID, bag io.Reader) (Receipt, error) {
	it.mu.Lock()
	defer it.mu.Unlock()
	e, ok := it.items[id]
	if !ok {
		return Receipt{}, ErrNotReserved
	}
	final := it.dir(e.home, id)
	staging := final + partial
	if err := os.RemoveAll(staging); err != nil {
		return Receipt{}, err
	}
	if err := os.MkdirAll(staging, 0o755); err != nil {
		return Receipt{}, err
	}
	payload, err := unpack(staging, id, bag)
	if err != nil {
		if e.status == Held {
			_ = os.RemoveAll(staging)
		} else {
			_ = clear(staging)
		}
		return Receipt{}, err
	}
	if e.status == Held {
		_ = os.RemoveAll(staging)
		if !sameManifest(e.payload, payload) {
			return Receipt{}, ErrConflict
		}
		return e.receipt(id), nil
	}
	for file, sum := range payload {
		if of, held := it.pictures[sum]; held && picture(file) {
			_ = clear(staging)
			return Receipt{}, &DuplicateError{Of: of, Home: it.items[of].home, File: file}
		}
	}
	if err := os.Rename(staging, final); err != nil {
		return Receipt{}, err
	}
	e.status, e.payload = Held, payload
	it.remember(id, payload)
	return e.receipt(id), nil
}

func (it *Items) remember(id pid.ID, payload map[string]string) {
	for file, sum := range payload {
		if picture(file) {
			it.pictures[sum] = id
		}
	}
}

// picture is whether a payload file is an image, the thing a duplicate
// check compares; a record beside it names the batch and is not compared.
func picture(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".tif", ".tiff", ".jpg", ".jpeg", ".png":
		return true
	}
	return false
}

func sameManifest(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// clear empties a directory, keeping it.
func clear(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, d := range entries {
		if err := os.RemoveAll(filepath.Join(dir, d.Name())); err != nil {
			return err
		}
	}
	return nil
}

// unpack extracts the tar into dst and verifies it as id's bag, returning
// the payload manifest.
func unpack(dst string, id pid.ID, r io.Reader) (map[string]string, error) {
	if err := extract(dst, r); err != nil {
		return nil, err
	}
	return verify(dst, id)
}

// extract writes the tar's regular files and directories under dst,
// refusing anything that would land outside it.
func extract(dst string, r io.Reader) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return &BagError{"not a tar: " + err.Error()}
		}
		name := path.Clean(h.Name)
		if path.IsAbs(name) || name == ".." || strings.HasPrefix(name, "../") {
			return &BagError{"path outside the bag: " + h.Name}
		}
		target := filepath.Join(dst, filepath.FromSlash(name))
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				_ = f.Close()
				return &BagError{"short tar: " + err.Error()}
			}
			if err := f.Close(); err != nil {
				return err
			}
		default:
			return &BagError{fmt.Sprintf("%s: not a file or directory", h.Name)}
		}
	}
}

// verify checks the bag at dir is whole and is id's: bag-info.txt names
// id, every tag file listed in tagmanifest-sha256.txt matches, and the
// payload under data/ is exactly what manifest-sha256.txt lists, byte for
// byte. It returns the payload manifest.
func verify(dir string, id pid.ID) (map[string]string, error) {
	info, err := tags(filepath.Join(dir, "bag-info.txt"))
	if err != nil {
		return nil, err
	}
	if got := info["External-Identifier"]; got != id.String() {
		return nil, &BagError{fmt.Sprintf("External-Identifier %q is not item %s", got, id)}
	}
	if _, err := os.Stat(filepath.Join(dir, "bagit.txt")); err != nil {
		return nil, &BagError{"no bagit.txt"}
	}
	if tagManifest, err := manifest(filepath.Join(dir, "tagmanifest-sha256.txt")); err == nil {
		if err := checkSums(dir, tagManifest); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	payload, err := readManifest(dir)
	if err != nil {
		return nil, err
	}
	if err := checkSums(dir, payload); err != nil {
		return nil, err
	}
	data := filepath.Join(dir, "data")
	err = filepath.WalkDir(data, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if _, listed := payload[filepath.ToSlash(rel)]; !listed {
			return &BagError{rel + " is not in the manifest"}
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return payload, nil
}

// readManifest is the bag's payload manifest, manifest-sha256.txt.
func readManifest(bagDir string) (map[string]string, error) {
	m, err := manifest(filepath.Join(bagDir, "manifest-sha256.txt"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, &BagError{"no manifest-sha256.txt"}
	}
	if err != nil {
		return nil, err
	}
	for file := range m {
		if !strings.HasPrefix(file, "data/") {
			return nil, &BagError{"manifest lists " + file + " outside data/"}
		}
	}
	return m, nil
}

// manifest parses a BagIt manifest: lines of "<sha256>  <path>".
func manifest(p string) (map[string]string, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	m := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		sum, file, ok := strings.Cut(line, " ")
		file = strings.TrimSpace(file)
		if !ok || file == "" || len(sum) != sha256.Size*2 {
			return nil, &BagError{filepath.Base(p) + ": bad line " + line}
		}
		m[path.Clean(file)] = strings.ToLower(sum)
	}
	return m, sc.Err()
}

// checkSums verifies each listed file's sha256 under dir.
func checkSums(dir string, m map[string]string) error {
	for file, want := range m {
		f, err := os.Open(filepath.Join(dir, filepath.FromSlash(file)))
		if errors.Is(err, fs.ErrNotExist) {
			return &BagError{file + " is in the manifest but not the bag"}
		}
		if err != nil {
			return err
		}
		h := sha256.New()
		_, err = io.Copy(h, f)
		_ = f.Close()
		if err != nil {
			return err
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != want {
			return &BagError{file + ": sha256 does not match the manifest"}
		}
	}
	return nil
}

// tags parses a BagIt tag file such as bag-info.txt: "Label: value" lines.
func tags(p string) (map[string]string, error) {
	f, err := os.Open(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, &BagError{"no " + filepath.Base(p)}
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	m := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		label, value, ok := strings.Cut(sc.Text(), ":")
		if ok {
			m[strings.TrimSpace(label)] = strings.TrimSpace(value)
		}
	}
	return m, sc.Err()
}
