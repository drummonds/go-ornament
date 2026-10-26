package pid

import "testing"

func TestString(t *testing.T) {
	cases := []struct {
		id   ID
		want string
	}{
		{0, "0"},
		{9, "9"},
		{10, "a"},
		{31, "z"},
		{32, "10"},
		{1000, "z8"},
		{8_000_000_000, "7edcm00"},
		{20_000_000_000, "jm1fj00"},
	}
	for _, c := range cases {
		if got := c.id.String(); got != c.want {
			t.Errorf("ID(%d).String() = %q, want %q", c.id, got, c.want)
		}
	}
}

func TestParse(t *testing.T) {
	cases := []struct {
		in   string
		want ID
	}{
		{"0", 0},
		{"a", 10},
		{"A", 10},
		{"z8", 1000},
		{"Z8", 1000},
		{"jm1fj00", 20_000_000_000},
		{"JM1FJ00", 20_000_000_000},
		{"jmlfjOO", 20_000_000_000}, // l→1, O→0 corrected as Crockford specifies
		{"jmIfj00", 20_000_000_000}, // I→1
	}
	for _, c := range cases {
		got, err := Parse(c.in)
		if err != nil {
			t.Errorf("Parse(%q): %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("Parse(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestParseRejects(t *testing.T) {
	for _, in := range []string{"", "u", "1u", "-1", "1 2", "a.b", "é", "zzzzzzzzzzzzzz"} {
		if got, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) = %d, want error", in, got)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for _, id := range []ID{0, 1, 31, 32, 1023, 1024, 1 << 35, 20_000_000_000, 1<<63 - 1, ^ID(0)} {
		got, err := Parse(id.String())
		if err != nil || got != id {
			t.Errorf("Parse(%q) = %d, %v; want %d", id.String(), got, err, id)
		}
	}
}

func TestDir(t *testing.T) {
	cases := []struct {
		id  ID
		dir string
	}{
		{0, "0/00"},
		{1, "0/01"},
		{1000, "0/z8"},
		{1024, "1/01/00"},
		{20000000000, "3/0j/m1/fj/00"},
	}
	for _, c := range cases {
		if got := c.id.Dir(); got != c.dir {
			t.Errorf("%d.Dir() = %q, want %q", c.id, got, c.dir)
		}
		id, err := ParseDir(c.dir)
		if err != nil || id != c.id {
			t.Errorf("ParseDir(%q) = %d, %v; want %d", c.dir, id, err, c.id)
		}
	}
	for _, bad := range []string{"", "00", "0/0", "1/00", "0/00/00", "x/00", "0/0100"} {
		if _, err := ParseDir(bad); err == nil {
			t.Errorf("ParseDir(%q) accepted", bad)
		}
	}
}
