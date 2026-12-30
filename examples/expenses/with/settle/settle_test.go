package settle

import (
	"reflect"
	"testing"

	"expenses/expense"
)

func balance(name string, cents int64) expense.Balance {
	return expense.Balance{Name: name, Cents: cents}
}

func expectPayments(t *testing.T, balances []expense.Balance, want ...Payment) {
	t.Helper()
	if got := Payments(balances); !reflect.DeepEqual(got, want) {
		t.Errorf("settle.Payments(%v): expected %v, found %v", balances, want, got)
	}
}

// After Cem has paid, Ben is owed more than Ana, and after Dee, Ana more than Ben.
func TestWhoOwesMostPaysWhoIsOwedMostAfterEachPayment(t *testing.T) {
	expectPayments(t,
		[]expense.Balance{balance("Ana", 1000), balance("Ben", 800), balance("Cem", -700), balance("Dee", -600), balance("Eva", -500)},
		Payment{"Cem", "Ana", 700}, Payment{"Dee", "Ben", 600},
		Payment{"Eva", "Ana", 300}, Payment{"Eva", "Ben", 200})
}

func TestWithEqualAmountsTheFirstGivenComesFirst(t *testing.T) {
	expectPayments(t,
		[]expense.Balance{balance("Ana", -500), balance("ben", 500), balance("Cem", -500), balance("Dee", 500)},
		Payment{"Ana", "ben", 500}, Payment{"Cem", "Dee", 500})
}

func TestNobodyPaysWhenNobodyOwes(t *testing.T) {
	expectPayments(t, nil)
	expectPayments(t, []expense.Balance{balance("Ana", 0), balance("Ben", 0)})
}
