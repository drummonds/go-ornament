// Package names is how a name is searched: Fold gives a name's search
// form, what is left when the variation of script, case and marks that
// does not tell people apart is removed, and Match says whether a query
// finds a name. The service and the front page (through wasm) share it,
// so a name folds the same way wherever it is indexed or typed
// (docs/stories/007-search-over-folded-names.md).
package names

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// letters that do not decompose under NFKD, mapped to their plain letters;
// final sigma to sigma, so a Greek name folds the same typed with either.
var letters = map[rune]string{
	'ø': "o", 'æ': "ae", 'œ': "oe", 'ß': "ss", 'ł': "l", 'đ': "d", 'ð': "d", 'þ': "th", 'ı': "i",
	'ς': "σ",
}

// dropped runes: apostrophes join what they split (O'Brien is obrien); the
// Arabic tatweel only stretches a word.
const dropped = "'’ʼـ"

// Fold is the search form of a name: compatibility-decomposed (NFKD) and
// lower-cased, combining marks dropped (so accents and Arabic vowel marks
// go, and an alef with hamza is a plain alef), letters that do not
// decompose mapped to plain ones, each Han character a word of its own,
// apostrophes dropped, other punctuation a space, and spaces single.
func Fold(s string) string {
	s = norm.NFKD.String(strings.ToLower(norm.NFKD.String(s)))
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Mn, r), strings.ContainsRune(dropped, r):
		case unicode.Is(unicode.Han, r):
			b.WriteByte(' ')
			b.WriteRune(r)
			b.WriteByte(' ')
		case unicode.IsLetter(r), unicode.IsDigit(r):
			if m, ok := letters[r]; ok {
				b.WriteString(m)
			} else {
				b.WriteRune(r)
			}
		default:
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// Match says whether query finds name: every word of the folded query is
// a prefix of some word of the folded name, in any order. An empty query
// finds every name.
func Match(name, query string) bool {
	words := strings.Fields(Fold(name))
	for _, q := range strings.Fields(Fold(query)) {
		if !prefixOfAny(words, q) {
			return false
		}
	}
	return true
}

func prefixOfAny(words []string, q string) bool {
	for _, w := range words {
		if strings.HasPrefix(w, q) {
			return true
		}
	}
	return false
}

// KeyLen is how many runes of a word name its shard.
const KeyLen = 2

// Key is the shard a word belongs to: its first KeyLen runes, folded, or
// the whole word when it is shorter (an initial; a Han character, which
// is a word of its own). "" for a word that folds to nothing.
func Key(word string) string {
	w := strings.Fields(Fold(word))
	if len(w) == 0 {
		return ""
	}
	r := []rune(w[0])
	if len(r) > KeyLen {
		r = r[:KeyLen]
	}
	return string(r)
}

// Keys is every shard a name is indexed under: the Key of each of its
// folded words, once each, in the order the words come.
func Keys(name string) []string {
	var keys []string
	seen := map[string]bool{}
	for _, w := range strings.Fields(Fold(name)) {
		k := Key(w)
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	return keys
}
