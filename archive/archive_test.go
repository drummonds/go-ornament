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
		{"production", Instance{Name: "bytestone", Purpose: Production}}, // slot 0, said or not
		{"scratch", Instance{Name: "nas-copy", Purpose: Scratch, Slot: 1}},
		{"scale", Instance{Name: "ladder", Purpose: Scale, Slot: 2}},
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
		{"noslot", "slot"},     // #71: a scratch or scale instance needs a slot of its own
		{"badslot", "slot"},    // 12 is past the ten
		{"prodslot", "slot 0"}, // production is slot 0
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

// #71: an instance's slot is its place among the ten that may serve at
// once: production's address is slot 0's, the others follow.
func TestAddrFollowsTheSlot(t *testing.T) {
	if got := (Instance{Name: "bytestone", Purpose: Production}).Addr(); got != "localhost:8321" {
		t.Errorf("production: %s", got)
	}
	if got := (Instance{Name: "h3", Purpose: Scale, Slot: 2}).Addr(); got != "localhost:8323" {
		t.Errorf("slot 2: %s", got)
	}
}
