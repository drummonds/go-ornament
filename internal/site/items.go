package site

import (
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // the renditions
	_ "image/png"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	_ "golang.org/x/image/tiff" // the masters
	"gopkg.in/yaml.v3"

	"git.bytestone.uk/hum3/life-weaver/internal/item"
	"git.bytestone.uk/hum3/life-weaver/pid"
)

// itemView is one held item: on the person page its front's thumbnail,
// captioned, linking to the item's own page at items/<id>/; on that page
// the front and back at display size, each side's copies, and the photo
// record. A page (a file received from elsewhere, #72) has one side, the
// file as sent, and a page record instead.
type itemView struct {
	ID      pid.ID
	Kind    item.Kind
	Href    string // the item page, relative to the person page
	Thumb   string // the front's thumbnail, relative to the person page
	HasBack bool
	Caption string
	Record  photoRecord
	Page    pageRecord // when Kind is item.Page
	Front   sideView   // a page's one side: the file as sent
	Back    sideView   // zero when !HasBack
	// The ties between items, each a link when the person holds the other.
	CutFrom      *itemRef  // the page this photo was cut from
	Cuts         []itemRef // the photos cut from this page
	Supersedes   *itemRef  // the copy this scan replaces
	SupersededBy *itemRef  // the scan that replaced this copy; such a copy is left off the gallery
}

// IsPage is whether the item is a page rather than a photo.
func (v itemView) IsPage() bool { return v.Kind == item.Page }

// itemRef is a link from one item's page to another's, by id: Href is
// relative to the item page, "" when the person does not hold the other
// item, in which case the page shows the bare id.
type itemRef struct {
	ID    pid.ID
	Href  string
	Where string // for a cut: where on the page the print lay
}

// sideView is one side of the item on its page: the display rendition
// and the copies the reader can take, the master first.
type sideView struct {
	Display string // relative to the item page
	Copies  []copyView
}

// copyView is one published copy of a side: the master from the bag, or
// a rendition.
type copyView struct {
	Name   string // Master, Display, Thumbnail, Tiny
	Href   string // relative to the item page
	Format string // TIFF, JPEG, PNG
	Width  int
	Height int
	PPI    int // the master's, from photo.yaml; 0 when not known
	Size   int64
}

// Pixels is the copy's size as the page writes it, "4188 × 2992".
func (c copyView) Pixels() string { return fmt.Sprintf("%d × %d", c.Width, c.Height) }

// Resolution is "600 ppi", or "" when the record does not say.
func (c copyView) Resolution() string {
	if c.PPI == 0 {
		return ""
	}
	return fmt.Sprintf("%d ppi", c.PPI)
}

// FileSize is the copy's size as people say it.
func (c copyView) FileSize() string { return fileSize(c.Size) }

// fileSize is n as "290 B", "8.5 kB", "264 kB", "3.1 MB", "73 MB":
// bytes below a thousand, then three significant figures.
func fileSize(n int64) string {
	if n < 1000 {
		return fmt.Sprintf("%d B", n)
	}
	v, unit := float64(n)/1000, "kB"
	if v >= 1000 {
		v, unit = v/1000, "MB"
	}
	if v < 10 {
		return fmt.Sprintf("%.1f %s", v, unit)
	}
	return fmt.Sprintf("%.0f %s", v, unit)
}

var formats = map[string]string{".tif": "TIFF", ".tiff": "TIFF", ".jpg": "JPEG", ".jpeg": "JPEG", ".png": "PNG"}

func format(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	if f, ok := formats[ext]; ok {
		return f
	}
	return strings.ToUpper(strings.TrimPrefix(ext, "."))
}

// photoRecord is what the site reads of the photo.yaml beside a scanned
// picture (bytestone-scan's record): the description, credit and
// provenance, the batch it was scanned in, and the claims, of which the
// back's transcription stands in for a missing description.
type photoRecord struct {
	Description string  `yaml:"description"`
	Credit      string  `yaml:"credit"`
	Provenance  string  `yaml:"provenance"`
	Batch       string  `yaml:"batch"`
	Claims      []claim `yaml:"claims"`
	Front       scan    `yaml:"front"`
	Back        scan    `yaml:"back"`
	Supersedes  *pid.ID `yaml:"supersedes"` // the copy this scan of the same print replaces
}

// scan is what the record says of one side's capture: the master's
// resolution and, for a side cut from a received page, which page and
// where on it.
type scan struct {
	MasterPPI int     `yaml:"master_ppi"`
	CutFrom   *pid.ID `yaml:"cut_from"`
	Bounds    bounds  `yaml:"bounds"` // on the page, mm
}

// bounds is a rectangle on a page in millimetres from its top left.
type bounds struct{ X0, Y0, X1, Y1 float64 }

// Where is the bounds as the page says them, "12–86 mm across, 20–74 mm
// down"; "" when the record gives none.
func (b bounds) Where() string {
	if b == (bounds{}) {
		return ""
	}
	return fmt.Sprintf("%g–%g mm across, %g–%g mm down", b.X0, b.X1, b.Y0, b.Y1)
}

// pageRecord is what the site reads of the page.yaml beside a received
// file (bytestone-scan story 102): who sent it and when, the device if
// known, the file's format and declared ppi, the batch it came in with,
// and the photos cut from it.
type pageRecord struct {
	Sender   string   `yaml:"sender"`
	Received string   `yaml:"received"`
	Device   string   `yaml:"device"`
	Format   string   `yaml:"format"`
	PPI      int      `yaml:"ppi"`
	Batch    string   `yaml:"batch"`
	Photos   []pid.ID `yaml:"photos"`
}

// AsSent is the file's format and resolution as received, "JPEG at 300 ppi".
func (r pageRecord) AsSent() string {
	switch {
	case r.Format != "" && r.PPI > 0:
		return fmt.Sprintf("%s at %d ppi", r.Format, r.PPI)
	case r.PPI > 0:
		return fmt.Sprintf("%d ppi", r.PPI)
	}
	return r.Format
}

func (r pageRecord) caption() string {
	if r.Sender != "" {
		return "Page received from " + r.Sender
	}
	return "Page received"
}

// claim is one thing said about the photo, with where it came from.
type claim struct {
	Kind        string `yaml:"kind"` // date taken, photographer, back
	Value       string `yaml:"value"`
	Approximate bool   `yaml:"approximate"`
	Source      string `yaml:"source"` // back, front: that side of the print; family: a relative's word
}

var claimKinds = map[string]string{"date taken": "Date taken", "photographer": "Photographer", "back": "What the back says"}

var claimSources = map[string]string{"back": "the back of the print", "front": "the front of the print", "family": "a relative's word"}

// Label is the claim's kind as the page names it.
func (c claim) Label() string {
	if l, ok := claimKinds[c.Kind]; ok {
		return l
	}
	return c.Kind
}

// Said is the claim's value, "about" when approximate.
func (c claim) Said() string {
	if c.Approximate {
		return "about " + c.Value
	}
	return c.Value
}

// From is the claim's source as the page names it.
func (c claim) From() string {
	if f, ok := claimSources[c.Source]; ok {
		return f
	}
	return c.Source
}

func (r photoRecord) caption() string {
	if r.Description != "" {
		return r.Description
	}
	for _, c := range r.Claims {
		if c.Kind == "back" {
			return c.Value
		}
	}
	return ""
}

// heldItems is the person's held items under root in the order the
// gallery shows them, photos then pages, each kind id ascending, with the
// latest recipe's renditions and the masters copied into dir under
// items/<id>/ (the back's renditions under back/; each master under its
// own name). The ties between them (cut from, supersedes) are linked
// both ways. An item without renditions is left off and named in the
// list of skipped ids.
func heldItems(root, dir string) (views []itemView, skipped []pid.ID, err error) {
	ids, err := held(filepath.Join(root, "items"))
	if err != nil {
		return nil, nil, err
	}
	var photos, pages []itemView
	for _, id := range ids {
		recipe, ok, err := latestRecipe(filepath.Join(root, "renditions", id.String()))
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			skipped = append(skipped, id)
			continue
		}
		v, err := heldItem(root, dir, id, recipe)
		if err != nil {
			return nil, nil, fmt.Errorf("item %s: %w", id, err)
		}
		if v.IsPage() {
			pages = append(pages, v)
		} else {
			photos = append(photos, v)
		}
	}
	views = append(photos, pages...)
	tie(views)
	return views, skipped, nil
}

// heldItem publishes one item's sides and reads its record.
func heldItem(root, dir string, id pid.ID, recipe string) (itemView, error) {
	bag := filepath.Join(root, "items", id.String())
	rel := "items/" + id.String() + "/"
	itemDir := filepath.Join(dir, "items", id.String())
	v := itemView{ID: id, Kind: item.Photo, Href: rel, Thumb: rel + "thumb.jpg"}
	if _, err := os.Stat(filepath.Join(bag, "data", "page.yaml")); err == nil {
		rec, err := readPageRecord(filepath.Join(bag, "data", "page.yaml"))
		if err != nil {
			return v, err
		}
		v.Kind, v.Page, v.Caption = item.Page, rec, rec.caption()
		v.Front, err = publishSide(bag, recipe, "", itemDir, rec.PPI)
		return v, err
	}
	rec, err := readPhotoRecord(filepath.Join(bag, "data", "photo.yaml"))
	if err != nil {
		return v, err
	}
	v.Caption, v.Record = rec.caption(), rec
	v.Front, err = publishSide(bag, recipe, "", itemDir, rec.Front.MasterPPI)
	if err != nil {
		return v, err
	}
	if _, err := os.Stat(filepath.Join(recipe, "back", "thumb.jpg")); err == nil {
		v.Back, err = publishSide(bag, filepath.Join(recipe, "back"), "back/", itemDir, rec.Back.MasterPPI)
		if err != nil {
			return v, fmt.Errorf("back: %w", err)
		}
		v.HasBack = true
	}
	return v, nil
}

// tie links the items' records to each other: a photo to the page it was
// cut from and the page back to it; a scan to the copy it supersedes and
// the copy back to it. A link is to the other item's page when the person
// holds it, else the bare id.
func tie(views []itemView) {
	at := map[pid.ID]int{}
	for i, v := range views {
		at[v.ID] = i
	}
	ref := func(id pid.ID) itemRef {
		r := itemRef{ID: id}
		if _, held := at[id]; held {
			r.Href = "../" + id.String() + "/"
		}
		return r
	}
	for i := range views {
		v := &views[i]
		if v.IsPage() {
			for _, id := range v.Page.Photos {
				v.Cuts = append(v.Cuts, ref(id))
			}
			continue
		}
		if from := v.Record.Front.CutFrom; from != nil {
			r := ref(*from)
			r.Where = v.Record.Front.Bounds.Where()
			v.CutFrom = &r
		}
		if old := v.Record.Supersedes; old != nil {
			r := ref(*old)
			v.Supersedes = &r
			if j, held := at[*old]; held {
				back := ref(v.ID)
				views[j].SupersededBy = &back
			}
		}
	}
}

// held is the ids of the bags under items/: each directory named by an
// id as the archive writes it, with a payload manifest. A reserved
// <id>.partial is not yet an item.
func held(items string) ([]pid.ID, error) {
	entries, err := os.ReadDir(items)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []pid.ID
	for _, d := range entries {
		if !d.IsDir() {
			continue
		}
		id, err := pid.Parse(d.Name())
		if err != nil || id.String() != d.Name() {
			continue
		}
		if _, err := os.Stat(filepath.Join(items, d.Name(), "manifest-sha256.txt")); err != nil {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}

// latestRecipe is the directory of the highest recipe version under the
// item's renditions that holds a thumb and a display; ok is false when
// there is none.
func latestRecipe(renditions string) (dir string, ok bool, err error) {
	entries, err := os.ReadDir(renditions)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	best := -1
	for _, d := range entries {
		v, err := strconv.Atoi(d.Name())
		if !d.IsDir() || err != nil || v <= best {
			continue
		}
		candidate := filepath.Join(renditions, d.Name())
		if complete(candidate) {
			best, dir = v, candidate
		}
	}
	return dir, best >= 0, nil
}

func complete(recipe string) bool {
	for _, name := range []string{"thumb.jpg", "display.jpg"} {
		if _, err := os.Stat(filepath.Join(recipe, name)); err != nil {
			return false
		}
	}
	return true
}

func readPageRecord(path string) (pageRecord, error) {
	var rec pageRecord
	b, err := os.ReadFile(path)
	if err != nil {
		return rec, err
	}
	return rec, yaml.Unmarshal(b, &rec)
}

func readPhotoRecord(path string) (photoRecord, error) {
	var rec photoRecord
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return rec, nil
	}
	if err != nil {
		return rec, err
	}
	return rec, yaml.Unmarshal(b, &rec)
}

// renditions is each rendition's file and the name the page gives it,
// in the order the page lists them after the master.
var renditions = []struct{ file, name string }{{"display.jpg", "Display"}, {"thumb.jpg", "Thumbnail"}, {"tiny.jpg", "Tiny"}}

// publishSide copies one side's master and renditions into the item's
// directory and describes them. The renditions go under sub (""
// for the front, "back/" for the back); the master, the payload file
// whose sha256 the recipe names, goes beside the page under its own name.
func publishSide(bag, recipe, sub, itemDir string, masterPPI int) (sideView, error) {
	dst := filepath.Join(itemDir, sub)
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return sideView{}, err
	}
	master, err := masterOf(bag, recipe)
	if err != nil {
		return sideView{}, err
	}
	name, err := publish(bag, master, itemDir)
	if err != nil {
		return sideView{}, err
	}
	c, err := describe("Master", filepath.Join(itemDir, name), name)
	if err != nil {
		return sideView{}, err
	}
	c.PPI = masterPPI
	side := sideView{Display: sub + "display.jpg", Copies: []copyView{c}}
	for _, r := range renditions {
		if _, err := publish(recipe, r.file, dst); err != nil {
			return sideView{}, err
		}
		c, err := describe(r.name, filepath.Join(dst, r.file), sub+r.file)
		if err != nil {
			return sideView{}, err
		}
		side.Copies = append(side.Copies, c)
	}
	return side, nil
}

// masterOf is the path within the bag of the master the recipe names.
func masterOf(bag, recipe string) (string, error) {
	b, err := os.ReadFile(filepath.Join(recipe, "recipe.yaml"))
	if err != nil {
		return "", err
	}
	var r struct {
		Master string `yaml:"master"`
	}
	if err := yaml.Unmarshal(b, &r); err != nil {
		return "", fmt.Errorf("%s: %w", filepath.Join(recipe, "recipe.yaml"), err)
	}
	payload, err := item.Manifest(bag)
	if err != nil {
		return "", err
	}
	for file, sum := range payload {
		if sum == strings.ToLower(r.Master) {
			return file, nil
		}
	}
	return "", fmt.Errorf("%s names master %s, which the bag does not hold", filepath.Join(recipe, "recipe.yaml"), r.Master)
}

// describe is the published copy at path, linked from the page as href.
func describe(name, path, href string) (copyView, error) {
	f, err := os.Open(path)
	if err != nil {
		return copyView{}, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return copyView{}, err
	}
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return copyView{}, fmt.Errorf("%s: %w", path, err)
	}
	return copyView{Name: name, Href: href, Format: format(href), Width: cfg.Width, Height: cfg.Height, Size: info.Size()}, nil
}
