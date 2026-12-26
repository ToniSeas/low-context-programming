package ledger_test

import (
	"math"
	"reflect"
	"testing"

	"expenses/ledger"
	"expenses/money"
)

func TestSettle(t *testing.T) {
	// Each of these expenses makes debtor owe creditor that many cents.
	owes := func(debtor, creditor string, cents money.Cents) ledger.Expense {
		return expense(creditor, cents, "a", debtor)
	}
	pays := func(from, to string, cents money.Cents) ledger.Payment {
		return ledger.Payment{From: from, To: to, Cents: cents}
	}
	check := func(t *testing.T, list []ledger.Expense, want ...ledger.Payment) {
		t.Helper()
		if got := ledger.Settle(list); !reflect.DeepEqual(got, want) {
			t.Errorf("ledger.Settle(%v): want %v, got %v", list, want, got)
		}
	}
	t.Run("has the largest debtor pay the largest creditor, chosen again each time", func(t *testing.T) {
		// Ana +5, Ben +4, Cem -6, Dan -3.
		check(t, []ledger.Expense{owes("Cem", "Ana", 5), owes("Cem", "Ben", 1), owes("Dan", "Ben", 3)},
			pays("Cem", "Ana", 5), pays("Dan", "Ben", 3), pays("Cem", "Ben", 1))
		// Ana +10, Ben +8, Cem -9, Dan -5, Eve -4: after Cem, Ben is owed the most.
		check(t, []ledger.Expense{owes("Cem", "Ana", 9), owes("Dan", "Ana", 1), owes("Dan", "Ben", 4), owes("Eve", "Ben", 4)},
			pays("Cem", "Ana", 9), pays("Dan", "Ben", 5), pays("Eve", "Ben", 3), pays("Eve", "Ana", 1))
	})
	t.Run("takes the first in the alphabet of equal amounts", func(t *testing.T) {
		check(t, []ledger.Expense{owes("Dan", "Cem", 1), owes("ben", "Émil", 1)},
			pays("ben", "Cem", 1), pays("Dan", "Émil", 1))
	})
	t.Run("pays nothing when nobody owes anything", func(t *testing.T) {
		check(t, nil)
		check(t, []ledger.Expense{{Removed: true}})
		check(t, []ledger.Expense{owes("Ana", "Ben", 2), owes("Ben", "Ana", 2)})
	})
	t.Run("pays large amounts exactly", func(t *testing.T) {
		check(t, []ledger.Expense{owes("Ben", "Ana", math.MaxInt64)}, pays("Ben", "Ana", math.MaxInt64))
	})
}
