package ledger_test

import (
	"math"
	"reflect"
	"testing"

	"expenses/ledger"
	"expenses/money"
)

func expense(payer string, cents money.Cents, what string, shared ...string) ledger.Expense {
	e := ledger.Expense{Payer: payer, Cents: cents, What: what}
	for _, name := range shared {
		e.For = append(e.For, ledger.Share{Name: name, Parts: 1})
	}
	return e
}

func byParts(cents money.Cents, shares ...ledger.Share) ledger.Expense {
	return ledger.Expense{Payer: "Dan", Cents: cents, What: "a", For: shares}
}

func share(name string, parts int64) ledger.Share {
	return ledger.Share{Name: name, Parts: parts}
}

func TestRemove(t *testing.T) {
	t.Run("marks the expense with that number", func(t *testing.T) {
		first, second := expense("Ana", 1, "a", "Ben"), expense("Ana", 2, "b", "Ben")
		list, err := ledger.Remove([]ledger.Expense{first, second}, 1)
		want := []ledger.Expense{{Removed: true}, second}
		if err != nil || !reflect.DeepEqual(list, want) {
			t.Errorf("ledger.Remove: want %v, got %v, %v", want, list, err)
		}
	})
	t.Run("refuses a number with no expense", func(t *testing.T) {
		list := []ledger.Expense{expense("Ana", 1, "a", "Ben"), {Removed: true}}
		for _, number := range []int{-1, 0, 2, 3} {
			if _, err := ledger.Remove(list, number); err == nil {
				t.Errorf("ledger.Remove(%d): want an error, got none", number)
			}
		}
	})
}

func TestAppend(t *testing.T) {
	t.Run("adds an expense at the end", func(t *testing.T) {
		first, second := expense("Ana", 1, "a", "Ben"), expense("Ana Maria", 2, "Pizza, wine", "Ana Maria")
		list, err := ledger.Append([]ledger.Expense{first}, second)
		want := []ledger.Expense{first, second}
		if err != nil || !reflect.DeepEqual(list, want) {
			t.Errorf("ledger.Append: want %v, got %v, %v", want, list, err)
		}
	})
	t.Run("refuses an expense that would give a wrong result", func(t *testing.T) {
		bad := map[string]ledger.Expense{
			"amount zero":             expense("Ana", 0, "a", "Ben"),
			"amount negative":         expense("Ana", -1, "a", "Ben"),
			"no payer":                expense("", 1, "a", "Ben"),
			"nothing bought":          expense("Ana", 1, "  ", "Ben"),
			"shared by nobody":        expense("Ana", 1, "a"),
			"empty name":              expense("Ana", 1, "a", ""),
			"a person named twice":    expense("Ana", 1, "a", "Ben", "Ben"),
			"comma in a name":         expense("Ana", 1, "a", "Ben,"),
			"space around a name":     expense("Ana", 1, "a", "Ben "),
			"line break in a name":    expense("A\nB", 1, "a", "Ben"),
			"line break in what":      expense("Ana", 1, "a\nb", "Ben"),
			"bytes that are not text": expense("Ana", 1, "a", "B\xff"),
			"no part":                 byParts(1, share("Ben", 0)),
			"negative parts":          byParts(1, share("Ben", -1)),
			"too many parts":          byParts(1, share("Ben", math.MaxInt64), share("Ana", 1)),
		}
		for why, e := range bad {
			if _, err := ledger.Append(nil, e); err == nil {
				t.Errorf("ledger.Append with %s: want an error, got none", why)
			}
		}
	})
	t.Run("refuses a total too large to count", func(t *testing.T) {
		list := []ledger.Expense{expense("Ana", math.MaxInt64, "a", "Ben")}
		if _, err := ledger.Append(list, expense("Ana", 1, "b", "Ben")); err == nil {
			t.Error("ledger.Append past the largest total: want an error, got none")
		}
	})
}

func TestBalances(t *testing.T) {
	check := func(t *testing.T, list []ledger.Expense, want ...ledger.Balance) {
		t.Helper()
		if got := ledger.Balances(list); !reflect.DeepEqual(got, want) {
			t.Errorf("ledger.Balances(%v): want %v, got %v", list, want, got)
		}
	}
	balance := func(name string, cents money.Cents) ledger.Balance {
		return ledger.Balance{Name: name, Cents: cents}
	}
	t.Run("credits the payer and debits those who share", func(t *testing.T) {
		check(t, []ledger.Expense{expense("Ana", 3000, "Dinner", "Ana", "Ben", "Cem")},
			balance("Ana", 2000), balance("Ben", -1000), balance("Cem", -1000))
	})
	t.Run("gives all leftover cents to the payer who shares", func(t *testing.T) {
		check(t, []ledger.Expense{expense("Cem", 101, "a", "Ana", "Ben", "Cem")},
			balance("Ana", -33), balance("Ben", -33), balance("Cem", 66))
		// Dan pays, and takes 1 of 7 parts: 2, 2 and 0 cents, and 1 left over.
		check(t, []ledger.Expense{byParts(5, share("Ana", 3), share("Ben", 3), share("Dan", 1))},
			balance("Ana", -2), balance("Ben", -2), balance("Dan", 4))
	})
	t.Run("gives leftover cents to the first persons named when the payer does not share", func(t *testing.T) {
		check(t, []ledger.Expense{expense("Dan", 101, "a", "Cem", "Ben", "Ana")},
			balance("Ana", -33), balance("Ben", -34), balance("Cem", -34), balance("Dan", 101))
	})
	t.Run("shares by parts and gives leftover cents one to each person when the payer does not share", func(t *testing.T) {
		check(t, []ledger.Expense{byParts(101, share("Ana", 1), share("Ben", 2))},
			balance("Ana", -34), balance("Ben", -67), balance("Dan", 101))
		check(t, []ledger.Expense{byParts(5, share("Ben", 3), share("Ana", 3), share("Cem", 1))},
			balance("Ana", -2), balance("Ben", -3), balance("Cem", 0), balance("Dan", 5))
	})
	t.Run("shares large amounts and parts exactly", func(t *testing.T) {
		check(t, []ledger.Expense{byParts(math.MaxInt64, share("Ana", math.MaxInt64-1), share("Ben", 1))},
			balance("Ana", -(math.MaxInt64-1)), balance("Ben", -1), balance("Dan", math.MaxInt64))
	})
	t.Run("leaves out a removed expense", func(t *testing.T) {
		check(t, []ledger.Expense{{Removed: true}})
	})
	t.Run("keeps a person whose balance is zero", func(t *testing.T) {
		check(t, []ledger.Expense{expense("Cem", 5, "a", "Cem")}, balance("Cem", 0))
	})
	t.Run("orders names alphabetically whatever their case", func(t *testing.T) {
		check(t, []ledger.Expense{expense("Cem", 3, "a", "ben", "Ben", "ana")},
			balance("ana", -1), balance("Ben", -1), balance("ben", -1), balance("Cem", 3))
	})
	t.Run("orders accented letters with their plain letter", func(t *testing.T) {
		// "E\u0301va" is Éva with the accent as a character of its own.
		check(t, []ledger.Expense{expense("Zoe", 5, "a", "Łukasz", "Émil", "E\u0301va", "Fay", "Åsa")},
			balance("Åsa", -1), balance("Émil", -1), balance("E\u0301va", -1), balance("Fay", -1),
			balance("Łukasz", -1), balance("Zoe", 5))
	})
}
