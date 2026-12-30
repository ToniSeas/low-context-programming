// Package money turns amounts written as text into cents and back.
package money

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Digits only, so that no amount is ever rounded, as it would be as a float.
var amount = regexp.MustCompile(`^([0-9]+)(?:\.([0-9]{1,2}))?$`)

// Parse reads an amount such as "30", "30.5" or "30.00" as cents.
// It takes no sign.
func Parse(text string) (int64, error) {
	parts := amount.FindStringSubmatch(text)
	if parts == nil {
		return 0, fmt.Errorf("%q is not an amount such as 30.00", text)
	}
	decimals := parts[2] + strings.Repeat("0", 2-len(parts[2]))
	cents, err := strconv.ParseInt(parts[1]+decimals, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("the amount %s%s is too large", euro, text)
	}
	return cents, nil
}

const euro = "€"

// Format writes cents as euros with two decimals, such as "€30.00",
// with "-" before the sign of a negative amount.
func Format(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%s%d.%02d", sign, euro, cents/100, cents%100)
}
