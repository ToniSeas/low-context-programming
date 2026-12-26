package ledger

import "expenses/money"

// Payment is money that one person gives another to get even.
type Payment struct {
	From, To string
	Cents    money.Cents
}

// Settle gives the payments that bring every balance of list to zero, none
// when nobody owes anything. Each time, the person who owes the most pays the
// person who is owed the most, as much as possible. Of equal amounts, the
// first in the alphabet comes first.
func Settle(list []Expense) []Payment {
	balances := Balances(list)
	var payments []Payment
	for {
		from, to := extremes(balances)
		// The balances add up to zero, so nobody is owed once nobody owes.
		if from == nil {
			return payments
		}
		cents := min(-from.Cents, to.Cents)
		from.Cents += cents
		to.Cents -= cents
		payments = append(payments, Payment{From: from.Name, To: to.Name, Cents: cents})
	}
}

// extremes gives who owes the most and who is owed the most, or nil for both
// when nobody owes. Of equal ones it gives the earliest in balances.
func extremes(balances []Balance) (debtor, creditor *Balance) {
	for i := range balances {
		b := &balances[i]
		if b.Cents < 0 && (debtor == nil || b.Cents < debtor.Cents) {
			debtor = b
		}
		if b.Cents > 0 && (creditor == nil || b.Cents > creditor.Cents) {
			creditor = b
		}
	}
	return debtor, creditor
}
