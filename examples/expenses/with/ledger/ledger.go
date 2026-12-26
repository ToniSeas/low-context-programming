// Package ledger says what a valid expense is and who owes what.
package ledger

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"expenses/money"
)

// Expense is one payment, shared by the persons in For.
//
// In a list, the number of an expense is its position, counted from 1. So a
// removed expense keeps its place, with Removed set and nothing else.
type Expense struct {
	Payer   string
	Cents   money.Cents
	What    string
	For     []Share
	Removed bool
}

// Share is a person who shares a cost, and how many parts of it they take.
type Share struct {
	Name  string
	Parts int64
}

// Balance is what a person gets back (positive) or owes (negative).
type Balance struct {
	Name  string
	Cents money.Cents
}

// Append adds e to the end of list, or says why e can't be added. A list
// built with Append, Remove and removed expenses is safe to give to Balances.
func Append(list []Expense, e Expense) ([]Expense, error) {
	if err := check(e); err != nil {
		return nil, err
	}
	// No balance can be larger than the total, so a total that fits is enough.
	total := e.Cents
	for _, earlier := range list {
		if earlier.Cents > math.MaxInt64-total {
			return nil, errors.New("all amounts together are too large")
		}
		total += earlier.Cents
	}
	return append(list, e), nil
}

// Remove removes the expense with that number. The others keep theirs.
func Remove(list []Expense, number int) ([]Expense, error) {
	if number < 1 || number > len(list) || list[number-1].Removed {
		return nil, fmt.Errorf("there is no expense %d", number)
	}
	list[number-1] = Expense{Removed: true}
	return list, nil
}

func check(e Expense) error {
	if e.Cents <= 0 {
		return fmt.Errorf("the amount has to be more than %s", money.Cents(0))
	}
	if err := checkText(e.What); err != nil {
		return fmt.Errorf("what was paid for: %w", err)
	}
	if err := checkName(e.Payer); err != nil {
		return fmt.Errorf("payer: %w", err)
	}
	return checkShares(e.For)
}

func checkShares(shares []Share) error {
	if len(shares) == 0 {
		return errors.New("name at least one person who shares the cost")
	}
	seen := map[string]bool{}
	var total int64
	for _, s := range shares {
		if err := checkName(s.Name); err != nil {
			return err
		}
		if seen[s.Name] {
			return fmt.Errorf("%s is named twice", s.Name)
		}
		seen[s.Name] = true
		if s.Parts < 1 {
			return fmt.Errorf("%s has to take at least 1 part", s.Name)
		}
		if s.Parts > math.MaxInt64-total {
			return errors.New("all parts together are too many")
		}
		total += s.Parts
	}
	return nil
}

// Commas and outer spaces would make "Ana," or "Ana " a second person.
func checkName(name string) error {
	if err := checkText(name); err != nil {
		return fmt.Errorf("name: %w", err)
	}
	if strings.Contains(name, ",") || strings.TrimSpace(name) != name {
		return fmt.Errorf("the name %q has a comma or a space around it", name)
	}
	return nil
}

// Each expense has to stay on one line, and be saved as it was typed.
func checkText(text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("it is empty")
	}
	if !utf8.ValidString(text) || strings.ContainsFunc(text, breaksLine) {
		return fmt.Errorf("%q is not one line of UTF-8 text", text)
	}
	return nil
}

func breaksLine(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
}

// Balances gives one balance for each person who paid or shared, in
// alphabetical order. They add up to zero.
func Balances(list []Expense) []Balance {
	totals := map[string]money.Cents{}
	for _, e := range list {
		if e.Removed {
			continue
		}
		totals[e.Payer] += e.Cents
		for i, owed := range split(e) {
			totals[e.For[i].Name] -= owed
		}
	}
	var balances []Balance
	for name, cents := range totals {
		balances = append(balances, Balance{Name: name, Cents: cents})
	}
	slices.SortFunc(balances, func(a, b Balance) int { return compareNames(a.Name, b.Name) })
	return balances
}
