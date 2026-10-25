package site

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"gopkg.in/yaml.v3"

	"git.bytestone.uk/hum3/life-weaver/internal/pid"
)

// itemView is one held item: on the person page its front's thumbnail,
// captioned, linking to the item's own page at items/<id>/; on that page
// the front and back at display size with the photo record.
type itemView struct {
	ID      pid.ID
	Href    string // the item page, relative to the person page
	Thumb   string // the front's thumbnail, relative to the person page
	HasBack bool
	Caption string
	Record  photoRecord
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

// heldItems is the person's held items under root, id ascending, with
// the latest recipe's thumb and display renditions copied into dir under
// items/<id>/ (the back's under back/). An item without renditions is
// left off and named in the list of skipped ids.
func heldItems(root, dir string) (shown []itemView, skipped []pid.ID, err error) {
	ids, err := held(filepath.Join(root, "items"))
	if err != nil {
		return nil, nil, err
	}
	for _, id := range ids {
		recipe, ok, err := latestRecipe(filepath.Join(root, "renditions", id.String()))
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			skipped = append(skipped, id)
			continue
		}
		rec, err := readPhotoRecord(filepath.Join(root, "items", id.String(), "data", "photo.yaml"))
		if err != nil {
			return nil, nil, fmt.Errorf("item %s: %w", id, err)
		}
		rel := "items/" + id.String() + "/"
		v := itemView{ID: id, Href: rel, Thumb: rel + "thumb.jpg", Caption: rec.caption(), Record: rec}
		itemDir := filepath.Join(dir, "items", id.String())
		if err := publishSide(recipe, itemDir); err != nil {
			return nil, nil, fmt.Errorf("item %s: %w", id, err)
		}
		if _, err := os.Stat(filepath.Join(recipe, "back", "thumb.jpg")); err == nil {
			if err := publishSide(filepath.Join(recipe, "back"), filepath.Join(itemDir, "back")); err != nil {
				return nil, nil, fmt.Errorf("item %s back: %w", id, err)
			}
			v.HasBack = true
		}
		shown = append(shown, v)
	}
	return shown, skipped, nil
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

// publishSide copies one side's thumb and display from recipe into dst.
func publishSide(recipe, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, name := range []string{"thumb.jpg", "display.jpg"} {
		if _, err := publish(recipe, name, dst); err != nil {
			return err
		}
	}
	return nil
}
