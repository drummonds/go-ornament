// Package item is the archive's items: one BagIt bag per archived thing,
// kept in its home person's items/, with its renditions beside it under
// renditions/ (docs/archive.md). Item ids are one Crockford series across
// every person, separate from person ids. The archive service hands an id
// out (Reserve), takes the deposit for it (Deposit: the bag and each
// master's renditions) and answers with a receipt: the bag is held, its
// checksums verified, or it is refused.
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
	"sort"
	"strings"
	"sync"

	"git.bytestone.uk/hum3/life-weaver/pid"
	"gopkg.in/yaml.v3"
)

// Status is where an item id stands.
type Status string

const (
	// Reserved: the id is given out for a home person; no bag is held yet.
	Reserved Status = "reserved"
	// Held: the bag is in place, every checksum in its manifests verified.
	Held Status = "held"
)

// Kind is what a held item is, read off its bag: a photo, a print
// scanned here with photo.yaml beside it, or a page, a file received from
// elsewhere kept unaltered with page.yaml beside it (#72).
type Kind string

const (
	// Photo: any bag that is not a page; the record beside it is photo.yaml.
	Photo Kind = "photo"
	// Page: a bag holding data/page.yaml.
	Page Kind = "page"
)

// Receipt is the archive's answer about one item id.
type Receipt struct {
	Item   pid.ID `json:"item"`
	Home   pid.ID `json:"home"`
	Status Status `json:"status"`
	// Kind is what the held bag is; absent while the id is only reserved.
	Kind Kind `json:"kind,omitempty"`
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

// A RenditionError is a deposit without the renditions the archive asks
// for: under renditions/<recipe>/, and back/ for a back master, each
// master's display.jpg, thumb.jpg, tiny.jpg and a recipe.yaml naming it.
// File is the path in the deposit that is missing or wrong, or the
// master (data/...) that has no renditions.
type RenditionError struct{ File, Reason string }

func (e *RenditionError) Error() string { return "renditions: " + e.File + " " + e.Reason }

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
	kind    Kind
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
			payload, err := Manifest(filepath.Join(dir, d.Name()))
			if err != nil {
				return fmt.Errorf("item %s: %w", id, err)
			}
			e.status, e.kind, e.payload = Held, kindOf(payload), payload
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

// renditions is where id's renditions live: the person's renditions/<id>/.
func (it *Items) renditions(home, id pid.ID) string {
	return filepath.Join(it.root, "people", filepath.FromSlash(home.Dir()), "renditions", id.String())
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

// Homed is the receipt of every item homed with home, held and reserved
// alike, in item-id order; none for a person with no items.
func (it *Items) Homed(home pid.ID) []Receipt {
	it.mu.Lock()
	defer it.mu.Unlock()
	var rs []Receipt
	for id, e := range it.items {
		if e.home == home {
			rs = append(rs, e.receipt(id))
		}
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].Item < rs[j].Item })
	return rs
}

func (e *entry) receipt(id pid.ID) Receipt {
	return Receipt{Item: id, Home: e.home, Status: e.status, Kind: e.kind, Payload: e.payload}
}

// Deposit takes the deposit for a reserved id: a tar holding the bag
// under bag/ (bagit.txt, bag-info.txt, the manifests, data/) and each
// master's renditions under renditions/<recipe>/ (the back's under back/).
// It verifies both and puts the bag in items/<id> and the renditions in
// renditions/<id>/<recipe>. The same bag for a held id is held again (the
// receipt is the same, the renditions in place are kept); another bag for
// it is ErrConflict; a bag holding a picture some item already holds is a
// DuplicateError, and the id stays reserved.
func (it *Items) Deposit(id pid.ID, deposit io.Reader) (Receipt, error) {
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
	payload, recipe, err := unpack(staging, id, deposit)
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
	if err := it.place(staging, final, it.renditions(e.home, id), recipe); err != nil {
		return Receipt{}, err
	}
	e.status, e.kind, e.payload = Held, kindOf(payload), payload
	it.remember(id, payload)
	return e.receipt(id), nil
}

// kindOf is the kind a payload makes the item: a page when it holds
// page.yaml, a photo otherwise.
func kindOf(payload map[string]string) Kind {
	if _, ok := payload[pageRecord]; ok {
		return Page
	}
	return Photo
}

// The records a bag may hold beside its pictures, one or the other.
const (
	photoRecord = "data/photo.yaml"
	pageRecord  = "data/page.yaml"
)

// place moves the verified deposit at staging into the archive: the
// renditions first, since they are derived and harmless if a crash
// leaves them, then the bag, then the staging directory goes.
func (it *Items) place(staging, bag, renditions, recipe string) error {
	if err := os.MkdirAll(renditions, 0o755); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(staging, "renditions", recipe), filepath.Join(renditions, recipe)); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(staging, "bag"), bag); err != nil {
		return err
	}
	return os.RemoveAll(staging)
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

// unpack extracts the deposit into dst and verifies it: the bag under
// bag/ as id's, and the renditions for its masters. It returns the
// payload manifest and the recipe version the renditions are at.
func unpack(dst string, id pid.ID, r io.Reader) (map[string]string, string, error) {
	if err := extract(dst, r); err != nil {
		return nil, "", err
	}
	bag := filepath.Join(dst, "bag")
	if _, err := os.Stat(bag); errors.Is(err, fs.ErrNotExist) {
		return nil, "", &BagError{"no bag/ in the deposit"}
	} else if err != nil {
		return nil, "", err
	}
	payload, err := verify(bag, id)
	if err != nil {
		return nil, "", err
	}
	recipe, err := verifyRenditions(filepath.Join(dst, "renditions"), payload)
	if err != nil {
		return nil, "", err
	}
	return payload, recipe, nil
}

// renditionSet is what each master's renditions consist of.
var renditionSet = []string{"display.jpg", "thumb.jpg", "tiny.jpg", "recipe.yaml"}

// verifyRenditions checks the renditions at dir (the deposit's
// renditions/) against the bag's payload: one recipe version, holding a
// whole set of files for the front and, under back/, for a back master
// if there is one; every recipe.yaml names a master in the payload, and
// every picture in the payload has its set. It returns the recipe version.
func verifyRenditions(dir string, payload map[string]string) (string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && len(entries) == 0) {
		return "", &RenditionError{"renditions/", "none in the deposit"}
	}
	if err != nil {
		return "", err
	}
	var recipes []string
	for _, d := range entries {
		if d.IsDir() {
			recipes = append(recipes, d.Name())
		}
	}
	switch len(recipes) {
	case 0:
		return "", &RenditionError{"renditions/", "no recipe version in it"}
	case 1:
	default:
		return "", &RenditionError{"renditions/", "more than one recipe version"}
	}
	recipe := recipes[0]
	masters := map[string]string{} // sha256 → payload file, the pictures
	for file, sum := range payload {
		if picture(file) {
			masters[sum] = file
		}
	}
	covered := map[string]bool{}
	sets := []string{""}
	if _, err := os.Stat(filepath.Join(dir, recipe, "back")); err == nil {
		sets = append(sets, "back/")
	}
	for _, set := range sets {
		setDir := filepath.Join(dir, recipe, set)
		label := "renditions/" + recipe + "/" + set
		for _, name := range renditionSet {
			if fi, err := os.Stat(filepath.Join(setDir, name)); err != nil || !fi.Mode().IsRegular() {
				return "", &RenditionError{label + name, "missing"}
			}
		}
		master, err := recipeMaster(filepath.Join(setDir, "recipe.yaml"))
		if err != nil {
			return "", &RenditionError{label + "recipe.yaml", err.Error()}
		}
		file, inBag := masters[master]
		if !inBag {
			return "", &RenditionError{label + "recipe.yaml", "names a master not in the bag"}
		}
		covered[file] = true
	}
	var missing []string
	for _, file := range masters {
		if !covered[file] {
			missing = append(missing, file)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return "", &RenditionError{missing[0], "has no renditions"}
	}
	return recipe, nil
}

// recipeMaster is the master's sha256 a recipe.yaml names.
func recipeMaster(p string) (string, error) {
	raw, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	var recipe struct {
		Master string `yaml:"master"`
	}
	if err := yaml.Unmarshal(raw, &recipe); err != nil {
		return "", fmt.Errorf("not a recipe: %w", err)
	}
	if len(recipe.Master) != sha256.Size*2 {
		return "", errors.New("names no master")
	}
	return strings.ToLower(recipe.Master), nil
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
			return &BagError{"path outside the deposit: " + h.Name}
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
	payload, err := Manifest(dir)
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

// Manifest is the bag's payload manifest, manifest-sha256.txt: path
// within the bag → sha256.
func Manifest(bagDir string) (map[string]string, error) {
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
	if _, photo := m[photoRecord]; photo {
		if _, page := m[pageRecord]; page {
			return nil, &BagError{"both photo.yaml and page.yaml: a photo or a page, not both"}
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
