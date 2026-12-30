package expense

import (
	"cmp"
	"strings"
	"unicode"
)

// The standard library has no alphabetical order for names, so this table
// gives the common accented Latin letters their plain one.
var plain = map[rune]rune{}

func init() {
	for base, accented := range map[rune]string{
		'a': "àáâãäåāăą", 'c': "çćĉċč", 'd': "ďđð", 'e': "èéêëēĕėęě",
		'g': "ĝğġģ", 'h': "ĥħ", 'i': "ìíîïĩīĭįı", 'j': "ĵ", 'k': "ķ",
		'l': "ĺļľŀł", 'n': "ñńņň", 'o': "òóôõöøōŏő", 'r': "ŕŗř", 's': "śŝşšș",
		't': "ţťŧț", 'u': "ùúûüũūŭůűų", 'w': "ŵ", 'y': "ýÿŷ", 'z': "źżž",
	} {
		for _, letter := range accented {
			plain[letter] = base
		}
	}
}

// alphabetically ignores case and accents; names that differ only in those
// are still always in the same order.
func alphabetically(a, b string) int {
	return cmp.Or(strings.Compare(sortKey(a), sortKey(b)), strings.Compare(a, b))
}

func sortKey(name string) string {
	return strings.Map(func(letter rune) rune {
		if unicode.Is(unicode.Mn, letter) {
			return -1 // an accent written as a character of its own
		}
		letter = unicode.ToLower(letter)
		return cmp.Or(plain[letter], letter)
	}, name)
}
