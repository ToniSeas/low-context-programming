// Package expense says what an expense is and who owes what because of them.
package expense

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"expenses/money"
)

// MaxCents is the largest amount of one expense. It keeps sums far from overflowing.
const MaxCents = 100_000_000_000

// MaxParts is the most parts a person takes of one expense. It keeps shares from overflowing.
const MaxParts = 1_000_000

// Expense is money that Payer paid, shared by the persons in For according to their parts.
type Expense struct {
	Payer string
	Cents int64
	What  string
	For   []Share
}

// Share is one person who shares an expense.
type Share struct {
	Name  string
	Parts int
}

// Check says what is wrong with an expense, or nil.
func (e Expense) Check() error {
	if e.Cents <= 0 || e.Cents > MaxCents {
		return fmt.Errorf("the amount must be more than %s and at most %s", money.Format(0), money.Format(MaxCents))
	}
	if len(e.For) == 0 {
		return errors.New("nobody shares the expense")
	}
	for _, text := range []string{e.Payer, e.What} {
		if err := checkText(text); err != nil {
			return err
		}
	}
	return checkShares(e.For)
}

func checkText(text string) error {
	switch {
	case text == "":
		return errors.New("a name or description is empty")
	case !utf8.ValidString(text):
		return fmt.Errorf("%q is not valid UTF-8", text)
	case strings.TrimSpace(text) != text:
		return fmt.Errorf("%q starts or ends with a space", text)
	case strings.ContainsFunc(text, unicode.IsControl):
		return fmt.Errorf("%q has a line break or another control character", text)
	}
	return nil
}

func checkShares(shares []Share) error {
	seen := map[string]bool{}
	for _, share := range shares {
		if err := checkText(share.Name); err != nil {
			return err
		}
		if share.Parts < 1 || share.Parts > MaxParts {
			return fmt.Errorf("%s must take at least 1 part and at most %d", share.Name, MaxParts)
		}
		if seen[share.Name] {
			return fmt.Errorf("%s is named twice", share.Name)
		}
		seen[share.Name] = true
	}
	return nil
}

// Balance is what a person gets back, or owes if negative.
type Balance struct {
	Name  string
	Cents int64
}

// Balances gives one balance for each person in the list, in alphabetical order.
// Together they are zero. The expenses must pass Check.
func Balances(list []Expense) []Balance {
	cents := map[string]int64{}
	for _, e := range list {
		cents[e.Payer] += e.Cents
		for i, owed := range split(e.Cents, e.Payer, e.For) {
			cents[e.For[i].Name] -= owed
		}
	}
	var balances []Balance
	for _, name := range slices.SortedFunc(maps.Keys(cents), alphabetically) {
		balances = append(balances, Balance{name, cents[name]})
	}
	return balances
}

// split gives what each share costs, rounded down. The cents left over, fewer
// than the persons, all go to the payer, or if the payer has no share, one each
// to the first named.
func split(cents int64, payer string, shares []Share) []int64 {
	var parts int64
	for _, share := range shares {
		parts += int64(share.Parts)
	}
	owed := make([]int64, len(shares))
	left := cents
	for i, share := range shares {
		owed[i] = cents * int64(share.Parts) / parts
		left -= owed[i]
	}
	if i := slices.IndexFunc(shares, func(s Share) bool { return s.Name == payer }); i >= 0 {
		owed[i] += left
		return owed
	}
	for i := range left {
		owed[i]++
	}
	return owed
}
