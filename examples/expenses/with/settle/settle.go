// Package settle says who pays whom so that nobody owes anything.
package settle

import (
	"cmp"
	"slices"

	"expenses/expense"
)

// Payment is money that From gives To.
type Payment struct {
	From, To string
	Cents    int64
}

// Payments gives the payments that make everybody even, in the order to make
// them: each time, who owes the most pays who is owed the most, as much as
// possible. With equal amounts, the one given first comes first, so balances
// in alphabetical order settle ties by the alphabet. The balances must be
// zero together, and each name in them only once.
func Payments(balances []expense.Balance) []Payment {
	left := slices.Clone(balances)
	var payments []Payment
	for slices.ContainsFunc(left, owes) {
		from := slices.Index(left, slices.MinFunc(left, byCents))
		to := slices.Index(left, slices.MaxFunc(left, byCents))
		cents := min(-left[from].Cents, left[to].Cents)
		left[from].Cents += cents
		left[to].Cents -= cents
		payments = append(payments, Payment{left[from].Name, left[to].Name, cents})
	}
	return payments
}

func owes(b expense.Balance) bool { return b.Cents < 0 }

func byCents(a, b expense.Balance) int { return cmp.Compare(a.Cents, b.Cents) }
