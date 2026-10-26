package archive

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	cases := []struct {
		dir  string
		want Instance
	}{
		{"production", Instance{Name: "bytestone", Purpose: Production}},
		{"scratch", Instance{Name: "nas-copy", Purpose: Scratch}},
		{"scale", Instance{Name: "ladder", Purpose: Scale}},
	}
	for _, c := range cases {
		got, err := Load(filepath.Join("testdata", c.dir))
		if err != nil {
			t.Fatalf("%s: %v", c.dir, err)
		}
		if got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.dir, got, c.want)
		}
	}
}

func TestLoadRefuses(t *testing.T) {
	cases := []struct {
		dir  string
		says string
	}{
		{"empty", "testdata/empty"}, // a tree that does not say what it is: the error names the root
		{"unnamed", "name"},
		{"nopurpose", "purpose"},
		{"badpurpose", "live"},
	}
	for _, c := range cases {
		_, err := Load(filepath.Join("testdata", c.dir))
		if err == nil {
			t.Errorf("%s: loaded", c.dir)
			continue
		}
		if !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v does not mention %q", c.dir, err, c.says)
		}
	}
}

func TestBulk(t *testing.T) {
	prod := Instance{Name: "bytestone", Purpose: Production}
	err := prod.Bulk()
	if !errors.Is(err, ErrProduction) {
		t.Errorf("production: %v, want ErrProduction", err)
	}
	if err == nil || !strings.Contains(err.Error(), "bytestone") {
		t.Errorf("production: %v does not name the instance", err)
	}
	for _, p := range []Purpose{Scratch, Scale} {
		if err := (Instance{Name: "x", Purpose: p}).Bulk(); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}
