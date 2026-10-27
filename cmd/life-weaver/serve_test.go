package main

import (
	"strings"
	"testing"

	"git.bytestone.uk/hum3/life-weaver/archive"
)

// #71: several instances run at once, each on its slot's address. Before
// listening, serve asks who is on that address already: no one, listen;
// the same instance, refuse as already serving; another instance, refuse
// naming the squatter; something that is not life-weaver, refuse as
// taken.
func TestServeRefusesAnAddressAlreadyServing(t *testing.T) {
	h3 := archive.Instance{Name: "h3", Purpose: archive.Scale, Slot: 1}
	geni := archive.Instance{Name: "geni", Purpose: archive.Scale, Slot: 2}
	for _, c := range []struct {
		there     archive.Instance
		answering bool
		says      string // "" is no refusal
	}{
		{archive.Instance{}, false, ""},
		{h3, true, "already serving"},
		{geni, true, "geni"},
		{archive.Instance{}, true, "taken"},
	} {
		err := listenOn(h3, "localhost:8322", func(addr string) (archive.Instance, bool) {
			if addr != "localhost:8322" {
				t.Fatalf("asked %s", addr)
			}
			return c.there, c.answering
		})
		if c.says == "" {
			if err != nil {
				t.Errorf("%+v answering %v: %v, want to listen", c.there, c.answering, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.says) || !strings.Contains(err.Error(), "8322") {
			t.Errorf("%+v answering %v: %v, want a refusal saying %q and naming the address", c.there, c.answering, err, c.says)
		}
	}
}
