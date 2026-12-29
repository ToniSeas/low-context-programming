// Package money turns amounts of money between text and whole cents.
package money

import (
	"fmt"
	"strconv"
	"strings"
)

// Max is the largest amount of one expense, in cents. It keeps sums far from
// the limit of int64.
const Max int64 = 999_999_999_999

// Parse reads an amount such as "30", "30.5" or "30.00" as cents, from 1 to Max.
func Parse(text string) (int64, error) {
	whole, decimals, hasPoint := strings.Cut(text, ".")
	if whole == "" || len(decimals) > 2 || (hasPoint && decimals == "") {
		return 0, invalid(text)
	}
	// ParseUint accepts digits only: no sign, space, exponent or second point.
	cents, err := strconv.ParseUint(whole+decimals+strings.Repeat("0", 2-len(decimals)), 10, 64)
	if err != nil || cents == 0 || cents > uint64(Max) {
		return 0, invalid(text)
	}
	return int64(cents), nil
}

func invalid(text string) error {
	return fmt.Errorf("%q is not an amount from %s to %s, such as 30.00", text, Format(1), Format(Max))
}

// Format writes cents as euros with two decimals, such as "€30.00" or "-€0.05".
func Format(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s€%d.%02d", sign, cents/100, cents%100)
}
