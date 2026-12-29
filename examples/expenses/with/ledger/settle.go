package ledger

import "slices"

// Payment is money that one person gives another to get even.
type Payment struct {
	From, To string
	Cents    int64
}

// Settle returns the payments after which nobody owes anything. Each time, the
// person who owes the most pays the person who is owed the most, as much as
// possible; of equal amounts, the first in the order of Balances goes first.
// The expenses must have passed Check.
func Settle(expenses []Expense) []Payment {
	balances := Balances(expenses)
	var payments []Payment
	// The balances add up to zero, so while someone owes, someone is owed.
	for slices.ContainsFunc(balances, owes) {
		debtor := firstMost(balances, func(a, b int64) bool { return a < b })
		creditor := firstMost(balances, func(a, b int64) bool { return a > b })
		cents := min(-debtor.Cents, creditor.Cents)
		debtor.Cents += cents
		creditor.Cents -= cents
		payments = append(payments, Payment{debtor.Person, creditor.Person, cents})
	}
	return payments
}

func owes(b Balance) bool {
	return b.Cents < 0
}

// firstMost returns the first balance that no other one beats.
func firstMost(balances []Balance, beats func(a, b int64) bool) *Balance {
	most := &balances[0]
	for i := range balances {
		if beats(balances[i].Cents, most.Cents) {
			most = &balances[i]
		}
	}
	return most
}
