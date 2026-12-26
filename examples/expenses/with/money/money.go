// Package money reads and writes amounts, counted in whole cents so that
// nothing is lost to rounding.
package money

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Cents is an amount of money.
type Cents int64

var amount = regexp.MustCompile(`^([0-9]+)(?:\.([0-9]{1,2}))?$`)

// Parse reads an amount without a sign, such as "30", "30.5" or "30.00".
func Parse(text string) (Cents, error) {
	parts := amount.FindStringSubmatch(text)
	if parts == nil {
		return 0, fmt.Errorf("%q is not an amount such as 30.00", text)
	}
	decimals := parts[2] + strings.Repeat("0", 2-len(parts[2]))
	cents, err := strconv.ParseInt(parts[1]+decimals, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("the amount €%s is too large", text)
	}
	return Cents(cents), nil
}

// String writes the amount in euros with two decimals, as "€30.00", or
// "-€10.00" when it is negative. Parse reads it without the sign.
func (c Cents) String() string {
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	return fmt.Sprintf("%s€%d.%02d", sign, c/100, c%100)
}
