package main

import (
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/archive"
)

// #70: several instances run at once, production on the default address
// and the others elsewhere. serve refuses to put a non-production
// instance on the default address unless -addr names it explicitly, so
// a scratch run cannot squat on production's port by accident.
func TestOnlyProductionTakesTheDefaultAddressUnasked(t *testing.T) {
	production := archive.Instance{Name: "bytestone", Purpose: archive.Production}
	scale := archive.Instance{Name: "h3", Purpose: archive.Scale}
	for _, c := range []struct {
		in    archive.Instance
		given bool
		ok    bool
	}{
		{production, false, true},
		{production, true, true},
		{scale, false, false},
		{scale, true, true},
	} {
		err := listenOn(c.in, defaultAddr, c.given)
		if (err == nil) != c.ok {
			t.Errorf("%s (%s), -addr given %v: %v", c.in.Name, c.in.Purpose, c.given, err)
		}
		if err != nil && (!strings.Contains(err.Error(), "h3") || !strings.Contains(err.Error(), "-addr") || !strings.Contains(err.Error(), defaultAddr)) {
			t.Errorf("the refusal should name the instance, -addr and the address: %v", err)
		}
	}
}
