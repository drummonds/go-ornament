package names

import "testing"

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
