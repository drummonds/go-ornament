package names

import (
	"strings"
	"testing"
)

func TestFold(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Victoria Alexandrina Drummond", "victoria alexandrina drummond"},
		{"Geraldine Margaret Drummond (née Tyssen-Amherst)", "geraldine margaret drummond nee tyssen amherst"},
		{"  Mary   Smith ", "mary smith"},
		{"Ｖｉｃｔｏｒｉａ", "victoria"}, // fullwidth: a compatibility form
		{"José María", "jose maria"},
		{"Ødegaard", "odegaard"},
		{"Œuvre", "oeuvre"},
		{"Straße", "strasse"},
		{"Łukasz Đorđe", "lukasz dorde"},
		{"Þórður", "thordur"},
		{"Æthelred", "aethelred"},
		{"O'Brien", "obrien"},
		{"D’Arcy", "darcy"}, // the typographic apostrophe too
		{"Виктория Иванова", "виктория иванова"},
		{"ΒΑΣΊΛΗΣ", "βασιλησ"},
		{"محمَّد", "محمد"}, // shadda and fatha dropped
		{"أحمد إبراهيم آدم", "احمد ابراهيم ادم"},
		{"عبدـالله", "عبدالله"}, // tatweel dropped
		{"李白", "李 白"},
		{"毛泽东", "毛 泽 东"},
		{"John 李", "john 李"},
		{"", ""},
	} {
		if got := Fold(c.in); got != c.want {
			t.Errorf("Fold(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestMatch(t *testing.T) {
	for _, c := range []struct {
		name, query string
		want        bool
	}{
		{"Victoria Alexandrina Drummond", "vict dru", true},
		{"Victoria Alexandrina Drummond", "Drummond Victoria", true},
		{"Victoria Alexandrina Drummond", "ria", false},
		{"Victoria Drummond", "Victoria Drummond Smith", false},
		{"Victoria Drummond", "Victoria Victoria", true},
		{"Ødegaard", "odeg", true},
		{"Ødegaard", "ødeg", true},
		{"José María", "jose", true},
		{"李白", "白", true},
		{"李白", "李白", true},
		{"李白", "杜", false},
		{"Виктория Иванова", "виктория", true},
		{"Виктория Иванова", "Victoria", false},
		{"Victoria Drummond", "", true},
		{"Victoria Drummond", "   ", true},
		{"", "a", false},
	} {
		if got := Match(c.name, c.query); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.name, c.query, got, c.want)
		}
	}
}

func TestKeys(t *testing.T) {
	for _, c := range []struct {
		name string
		want []string
	}{
		{"Victoria Alexandrina Drummond", []string{"vi", "al", "dr"}},
		{"Victoria Drummond Victoria", []string{"vi", "dr"}}, // one key per distinct prefix
		{"J Smith", []string{"j", "sm"}},                     // an initial is a word of its own
		{"李白", []string{"李", "白"}},                           // Han: each character a word, so its own key
		{"Виктория Иванова", []string{"ви", "ив"}},
		{"Ødegaard", []string{"od"}},
		{"", nil},
	} {
		if got := Keys(c.name); strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("Keys(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestKey(t *testing.T) {
	for _, c := range []struct{ word, want string }{
		{"victoria", "vi"},
		{"Vict", "vi"},
		{"v", "v"},
		{"李", "李"},
		{"виктория", "ви"},
		{"ø", "o"},
		{"", ""},
	} {
		if got := Key(c.word); got != c.want {
			t.Errorf("Key(%q) = %q, want %q", c.word, got, c.want)
		}
	}
}
