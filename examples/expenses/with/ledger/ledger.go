// Package ledger knows what an expense is and who owes what.
package ledger

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"expenses/money"
)

// Expense is one payment shared by the people in For. Parts says how many parts
// each of them takes, in the same order; nil means one each. The JSON names are
// those of the saved file.
type Expense struct {
	Payer string   `json:"payer"`
	Cents int64    `json:"cents"`
	What  string   `json:"what"`
	For   []string `json:"for"`
	Parts []int64  `json:"parts,omitempty"`
}

// MaxParts is the most parts one person can take. It keeps cents times parts
// far from the limit of int64.
const MaxParts = 1_000_000

// Balance is what a person gets back (positive) or owes (negative).
type Balance struct {
	Person string
	Cents  int64
}

// Check says why an expense is not acceptable, or returns nil.
func Check(e Expense) error {
	if e.Cents < 1 || e.Cents > money.Max {
		return fmt.Errorf("the amount of %s is out of range", money.Format(e.Cents))
	}
	if err := checkText("the payer's name", e.Payer); err != nil {
		return err
	}
	if err := checkText("the description", e.What); err != nil {
		return err
	}
	if err := checkSharers(e.For); err != nil {
		return err
	}
	return checkParts(e.Parts, len(e.For))
}

func checkParts(parts []int64, people int) error {
	if parts != nil && len(parts) != people {
		return fmt.Errorf("parts are given for %d of %d people", len(parts), people)
	}
	for _, count := range parts {
		if count < 1 || count > MaxParts {
			return fmt.Errorf("%d parts: a person takes from 1 to %d", count, MaxParts)
		}
	}
	return nil
}

func checkSharers(people []string) error {
	if len(people) == 0 {
		return errors.New("nobody shares the expense")
	}
	seen := map[string]bool{}
	for _, person := range people {
		if err := checkText("a name", person); err != nil {
			return err
		}
		if seen[person] {
			return fmt.Errorf("%s is named twice", person)
		}
		seen[person] = true
	}
	return nil
}

// checkText keeps every expense on one line and every person under one name.
func checkText(kind, text string) error {
	switch {
	case text == "":
		return fmt.Errorf("%s is empty", kind)
	case !utf8.ValidString(text):
		return fmt.Errorf("%s is not valid UTF-8: %q", kind, text)
	case strings.ContainsFunc(text, unicode.IsControl):
		return fmt.Errorf("%s has a line break or other control character: %q", kind, text)
	case text != strings.TrimSpace(text):
		return fmt.Errorf("%s starts or ends with a space: %q", kind, text)
	}
	return nil
}

// Balances returns one balance for each person named in the expenses, in
// alphabetical order. The expenses must have passed Check.
func Balances(expenses []Expense) []Balance {
	totals := map[string]int64{}
	for _, e := range expenses {
		totals[e.Payer] += e.Cents
		for i, share := range shares(e) {
			totals[e.For[i]] -= share
		}
	}
	balances := make([]Balance, 0, len(totals))
	for person, cents := range totals {
		balances = append(balances, Balance{person, cents})
	}
	slices.SortFunc(balances, alphabetically)
	return balances
}

// shares splits the amount by parts, rounding down. The cents left over all go
// to the payer if the payer shares, else one each to the first persons named.
func shares(e Expense) []int64 {
	var total int64
	for i := range e.For {
		total += partsOf(e, i)
	}
	shares, left := make([]int64, len(e.For)), e.Cents
	for i := range shares {
		shares[i] = e.Cents * partsOf(e, i) / total
		left -= shares[i]
	}
	if payer := slices.Index(e.For, e.Payer); payer >= 0 {
		shares[payer] += left
		return shares
	}
	// Each rounding lost less than a cent, so fewer are left than people.
	for i := range left {
		shares[i]++
	}
	return shares
}

func partsOf(e Expense, i int) int64 {
	if e.Parts == nil {
		return 1
	}
	return e.Parts[i]
}

func alphabetically(a, b Balance) int {
	return cmp.Or(
		strings.Compare(strings.ToLower(a.Person), strings.ToLower(b.Person)),
		strings.Compare(a.Person, b.Person))
}
