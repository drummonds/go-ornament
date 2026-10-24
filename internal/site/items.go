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

// itemView is one held item on the person page: the front's thumbnail
// linking to its display rendition, the back's beside it when the item
// has one, with the caption and credit from the photo record.
type itemView struct {
	ID      pid.ID
	Front   sideView
	Back    *sideView
	Caption string
	Credit  string
}

type sideView struct {
	Thumb, Display string
}

// photoRecord is what the page reads of the photo.yaml beside a scanned
// picture (bytestone-scan's record): the description and credit, and the
// claims, of which the back's transcription stands in for a description.
type photoRecord struct {
	Description string `yaml:"description"`
	Credit      string `yaml:"credit"`
	Claims      []struct {
		Kind  string `yaml:"kind"`
		Value string `yaml:"value"`
	} `yaml:"claims"`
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
// items/<id>/. An item without renditions is left off and named in the
// list of skipped ids.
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
		v := itemView{ID: id, Caption: rec.caption(), Credit: rec.Credit}
		rel := filepath.Join("items", id.String())
		v.Front, err = publishSide(recipe, filepath.Join(dir, rel), rel)
		if err != nil {
			return nil, nil, fmt.Errorf("item %s: %w", id, err)
		}
		if _, err := os.Stat(filepath.Join(recipe, "back", "thumb.jpg")); err == nil {
			back, err := publishSide(filepath.Join(recipe, "back"), filepath.Join(dir, rel, "back"), rel+"/back")
			if err != nil {
				return nil, nil, fmt.Errorf("item %s back: %w", id, err)
			}
			v.Back = &back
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

// publishSide copies one side's thumb and display from recipe into dst
// and returns their paths relative to the person page, under href.
func publishSide(recipe, dst, href string) (sideView, error) {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return sideView{}, err
	}
	for _, name := range []string{"thumb.jpg", "display.jpg"} {
		if _, err := publish(recipe, name, dst); err != nil {
			return sideView{}, err
		}
	}
	return sideView{Thumb: href + "/thumb.jpg", Display: href + "/display.jpg"}, nil
}
