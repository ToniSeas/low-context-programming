package ledger

import (
	"cmp"
	"strings"
	"unicode"
)

// The standard library has no alphabetical order for text, so accented Latin
// letters are listed here under the letters they sort with.
var accented = map[string]string{
	"a": "àáâãäåāăą", "c": "çćĉċč", "d": "ďđð", "e": "èéêëēĕėęě", "g": "ĝğġģ",
	"h": "ĥħ", "i": "ìíîïĩīĭįı", "j": "ĵ", "k": "ķ", "l": "ĺļľŀł", "n": "ñńņň",
	"o": "òóôõöøōŏő", "r": "ŕŗř", "s": "śŝşšș", "t": "ţťŧț", "u": "ùúûüũūŭůűų",
	"w": "ŵ", "y": "ýÿŷ", "z": "źżž", "ae": "æ", "oe": "œ", "ss": "ß",
}

var plain = func() map[rune]string {
	letters := map[rune]string{}
	for letter, variants := range accented {
		for _, variant := range variants {
			letters[variant] = letter
		}
	}
	return letters
}()

// Names that differ only in case or accents keep a fixed order.
func compareNames(a, b string) int {
	return cmp.Or(strings.Compare(sortKey(a), sortKey(b)), strings.Compare(a, b))
}

func sortKey(name string) string {
	var key strings.Builder
	for _, r := range strings.ToLower(name) {
		if unicode.Is(unicode.Mn, r) {
			continue // an accent written as a character of its own
		}
		if letter, ok := plain[r]; ok {
			key.WriteString(letter)
		} else {
			key.WriteRune(r)
		}
	}
	return key.String()
}
