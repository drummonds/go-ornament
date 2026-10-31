package person

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"git.bytestone.uk/hum3/life-weaver/pid"
)

func TestDateFormat(t *testing.T) {
	cases := []struct{ in, want string }{
		{"1894-10-14", "14 October 1894"},
		{"1900-05", "May 1900"},
		{"1900", "1900"},
		{"", ""},
	}
	for _, c := range cases {
		if got := Date(c.in).Format(); got != c.want {
			t.Errorf("Date(%q).Format() = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDateYear(t *testing.T) {
	if got := Date("1894-10-14").Year(); got != "1894" {
		t.Errorf("Year() = %q", got)
	}
	if got := Date("").Year(); got != "" {
		t.Errorf("Year() of empty = %q", got)
	}
}

func TestDateValidate(t *testing.T) {
	for _, ok := range []string{"", "1894", "1894-10", "1894-10-14"} {
		if err := Date(ok).Validate(); err != nil {
			t.Errorf("Date(%q).Validate() = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{"14/10/1894", "1894-13-01", "1894-10-32", "October 1894", "1894-1-1"} {
		if err := Date(bad).Validate(); err == nil {
			t.Errorf("Date(%q).Validate() = nil, want error", bad)
		}
	}
}

func load(t *testing.T) *Register {
	t.Helper()
	reg, err := Load("testdata/people")
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func ids(ps []*Person) string {
	var s []string
	for _, p := range ps {
		s = append(s, p.ID.String())
	}
	return strings.Join(s, ",")
}

func TestLoad(t *testing.T) {
	reg := load(t)
	if got := ids(reg.People); got != "0,1,2,3" {
		t.Errorf("People = %s, want 0,1,2,3 (sorted by id)", got)
	}
	ada, ok := reg.Get(0)
	if !ok {
		t.Fatal("Get(0) missing")
	}
	if ada.Name != "Ada Example" || ada.Short != "Ada" {
		t.Errorf("names = %q, %q", ada.Name, ada.Short)
	}
	if ada.Born.Date != "1894-10-14" || ada.Born.Place != "Errol" {
		t.Errorf("Born = %+v", ada.Born)
	}
	if ada.Died.Date != "1978-12-25" {
		t.Errorf("Died = %+v", ada.Died)
	}
	if len(ada.Parents) != 2 || ada.Parents[0] != 1 || ada.Parents[1] != 2 {
		t.Errorf("Parents = %v", ada.Parents)
	}
	if !strings.Contains(ada.Bio, "**engineer**") {
		t.Errorf("Bio = %q", ada.Bio)
	}
	if len(ada.Resources) != 1 || ada.Resources[0].File != "files/talk.pdf" {
		t.Errorf("Resources = %+v", ada.Resources)
	}
	if len(ada.Albums) != 1 || ada.Albums[0].Photos[0].Caption != "Ada as a baby" {
		t.Errorf("Albums = %+v", ada.Albums)
	}
}

func TestFamily(t *testing.T) {
	reg := load(t)
	get := func(id pid.ID) *Person {
		p, ok := reg.Get(id)
		if !ok {
			t.Fatalf("Get(%d) missing", id)
		}
		return p
	}

	ada := reg.Family(get(0))
	if got := ids(ada.Parents); got != "1,2" {
		t.Errorf("Ada parents = %s, want 1,2 (in listed order)", got)
	}
	if got := ids(ada.Siblings); got != "3" {
		t.Errorf("Ada siblings = %s, want 3", got)
	}
	if len(ada.Children) != 0 || len(ada.Spouses) != 0 {
		t.Errorf("Ada children/spouses = %v/%v, want none", ids(ada.Children), len(ada.Spouses))
	}

	father := reg.Family(get(1))
	if got := ids(father.Children); got != "3,0" {
		t.Errorf("father children = %s, want 3,0 (by birth date)", got)
	}
	if len(father.Spouses) != 1 || father.Spouses[0].Person.ID != 2 || father.Spouses[0].Marriage.Date != "1890-04-30" {
		t.Errorf("father spouses = %+v", father.Spouses)
	}

	mother := reg.Family(get(2))
	if len(mother.Spouses) != 1 || mother.Spouses[0].Person.ID != 1 || mother.Spouses[0].Marriage.Date != "1890-04-30" {
		t.Errorf("mother spouses (derived from father's record) = %+v", mother.Spouses)
	}
	if got := ids(mother.Children); got != "3,0" {
		t.Errorf("mother children = %s, want 3,0", got)
	}

	jean := reg.Family(get(3))
	if got := ids(jean.Siblings); got != "0" {
		t.Errorf("Jean siblings = %s, want 0", got)
	}
}

func writeRegister(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadErrors(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"unknown parent", map[string]string{"0/00/person.yaml": "name: A\nparents: [7]\n"}, "parent 7"},
		{"bad directory", map[string]string{"0/0u/person.yaml": "name: A\n"}, "0u"},
		{"directory not the id", map[string]string{"1/00/00/person.yaml": "name: A\n"}, "1/00/00"},
		{"bad date", map[string]string{"0/00/person.yaml": "name: A\nborn: {date: 14/10/1894}\n"}, "date"},
		{"no name", map[string]string{"0/00/person.yaml": "short: A\n"}, "name"},
		{"self parent", map[string]string{"0/00/person.yaml": "name: A\nparents: [0]\n"}, "parent"},
		{"unknown spouse", map[string]string{"0/00/person.yaml": "name: A\nmarriages: [{spouse: 9}]\n"}, "spouse 9"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Load(writeRegister(t, c.files))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Load() error = %v, want one mentioning %q", err, c.want)
			}
		})
	}
}

func TestLoadSetsDir(t *testing.T) {
	reg := load(t)
	p, _ := reg.Get(0)
	if !filepath.IsAbs(p.Dir) || !strings.HasSuffix(filepath.ToSlash(p.Dir), "testdata/people/0/00") {
		t.Errorf("Dir = %q, want the absolute path of testdata/people/0/00", p.Dir)
	}
}

// A writer (bytestone-loader) marshals a Person and gets only what is set;
// what the register loads marshals and loads back unchanged.
func TestMarshalOmitsUnset(t *testing.T) {
	cases := []struct {
		p    Person
		want string
	}{
		{Person{Name: "A"}, "name: A\n"},
		{Person{Name: "A", Born: Event{Date: "1894"}}, "name: A\nborn:\n    date: \"1894\"\n"},
	}
	for _, c := range cases {
		b, err := yaml.Marshal(&c.p)
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != c.want {
			t.Errorf("Marshal(%+v) =\n%s\nwant\n%s", c.p, b, c.want)
		}
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	reg, err := Load("testdata/people")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range reg.People {
		b, err := yaml.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		var back Person
		if err := yaml.Unmarshal(b, &back); err != nil {
			t.Fatalf("%s: %v\n%s", p.ID, err, b)
		}
		back.ID, back.Dir = p.ID, p.Dir
		if !reflect.DeepEqual(&back, p) {
			t.Errorf("%s: round trip differs\n%s", p.ID, b)
		}
	}
}

// NewRegister is a register of records already in hand (a synthetic
// register for a test; a loader's), checked as Load checks a directory:
// sorted by id, each parent and spouse a record, no id twice.
func TestNewRegister(t *testing.T) {
	reg, err := NewRegister([]*Person{
		{ID: 2, Name: "C", Parents: []pid.ID{0}},
		{ID: 0, Name: "A", Marriages: []Marriage{{Spouse: 1}}},
		{ID: 1, Name: "B"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(reg.People); got != "0,1,2" {
		t.Errorf("People = %s, want 0,1,2", got)
	}
	if p, ok := reg.Get(2); !ok || p.Name != "C" {
		t.Errorf("Get(2) = %v, %v", p, ok)
	}
	if f := reg.Family(reg.People[0]); len(f.Children) != 1 || len(f.Spouses) != 1 {
		t.Errorf("Family(0) = %+v, want a child and a spouse", f)
	}
	for _, c := range []struct {
		name    string
		records []*Person
		want    string
	}{
		{"unknown parent", []*Person{{ID: 0, Name: "A", Parents: []pid.ID{7}}}, "parent 7"},
		{"self parent", []*Person{{ID: 0, Name: "A", Parents: []pid.ID{0}}}, "parent"},
		{"unknown spouse", []*Person{{ID: 0, Name: "A", Marriages: []Marriage{{Spouse: 9}}}}, "spouse 9"},
		{"duplicate id", []*Person{{ID: 0, Name: "A"}, {ID: 0, Name: "B"}}, "duplicate id 0"},
	} {
		if _, err := NewRegister(c.records); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: NewRegister() error = %v, want one mentioning %q", c.name, err, c.want)
		}
	}
}
