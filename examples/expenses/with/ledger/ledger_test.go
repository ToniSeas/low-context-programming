package ledger_test

import (
	"reflect"
	"slices"
	"testing"

	"expenses/ledger"
)

func expense(payer string, cents int64, people ...string) ledger.Expense {
	return ledger.Expense{Payer: payer, Cents: cents, What: "Dinner", For: people}
}

func expectBalances(t *testing.T, want []ledger.Balance, expenses ...ledger.Expense) {
	t.Helper()
	if got := ledger.Balances(expenses); !reflect.DeepEqual(got, want) {
		t.Errorf("ledger: balances: expected %v, found %v", want, got)
	}
}

func TestSharesAnExpenseEqually(t *testing.T) {
	expectBalances(t, []ledger.Balance{{"Ana", 2000}, {"Ben", -1000}, {"Cem", -1000}},
		expense("Ana", 3000, "Ana", "Ben", "Cem"))
}

func TestGivesLeftoverCentsToTheFirstPersonsNamedWhenThePayerDoesNotShare(t *testing.T) {
	expectBalances(t, []ledger.Balance{{"Ana", -333}, {"Ben", -333}, {"Cem", -334}, {"Dia", 1000}},
		expense("Dia", 1000, "Cem", "Ben", "Ana"))
	expectBalances(t, []ledger.Balance{{"Ana", -1}, {"Ben", -1}, {"Cem", 0}, {"Dia", 2}},
		expense("Dia", 2, "Ana", "Ben", "Cem"))
}

func TestPayerNeedNotShare(t *testing.T) {
	expectBalances(t, []ledger.Balance{{"Ana", 500}, {"Ben", -500}}, expense("Ana", 500, "Ben"))
}

func TestAddsUpSeveralExpensesAndKeepsZeroBalances(t *testing.T) {
	expectBalances(t, []ledger.Balance{{"Ana", 0}, {"Ben", 0}},
		expense("Ana", 500, "Ben"), expense("Ben", 500, "Ana"))
}

func TestOrdersPeopleAlphabeticallyIgnoringCase(t *testing.T) {
	expectBalances(t, []ledger.Balance{{"ana", -1}, {"Ben", -1}, {"cem", -1}, {"Dia", 3}},
		expense("Dia", 3, "cem", "Ben", "ana"))
}

func expectPayments(t *testing.T, want []ledger.Payment, expenses ...ledger.Expense) {
	t.Helper()
	if got := ledger.Settle(expenses); !slices.Equal(got, want) {
		t.Errorf("ledger: Settle: expected %v, found %v", want, got)
	}
}

func TestTheLargestDebtorPaysTheLargestCreditorAsMuchAsPossible(t *testing.T) {
	// Ana gets 10.00 and Ben 8.00; Cem owes 7.00, Dia 6.00 and Eli 5.00.
	expectPayments(t, []ledger.Payment{{"Cem", "Ana", 700}, {"Dia", "Ben", 600}, {"Eli", "Ana", 300}, {"Eli", "Ben", 200}},
		expense("Ana", 700, "Cem"), expense("Ana", 300, "Eli"), expense("Ben", 600, "Dia"), expense("Ben", 200, "Eli"))
}

func TestSettlesEqualAmountsInAlphabeticalOrderIgnoringCase(t *testing.T) {
	expectPayments(t, []ledger.Payment{{"cem", "ana", 500}, {"Dia", "Ben", 500}},
		expense("Ben", 500, "Dia"), expense("ana", 500, "cem"))
}

func TestNeedsNoPaymentWhenNobodyOwes(t *testing.T) {
	expectPayments(t, nil)
	expectPayments(t, nil, expense("Ana", 500, "Ben"), expense("Ben", 500, "Ana"))
}

func TestAcceptsAGoodExpense(t *testing.T) {
	if err := ledger.Check(expense("Ana", 3000, "Ben", "Mary Jane")); err != nil {
		t.Errorf("ledger: Check: expected no error, found %v", err)
	}
}

func TestRejectsABadExpense(t *testing.T) {
	cases := map[string]ledger.Expense{
		"no payer":            expense("", 100, "Ana"),
		"nobody to share":     expense("Ana", 100),
		"empty name":          expense("Ana", 100, ""),
		"name twice":          expense("Ana", 100, "Ben", "Ben"),
		"space around a name": expense("Ana", 100, "Ben "),
		"line break in name":  expense("Ana\nBen", 100, "Ana"),
		"not UTF-8":           expense("Ana", 100, "Jos\xe9"),
		"no description":      {Payer: "Ana", Cents: 100, For: []string{"Ana"}},
		"escape in what":      {Payer: "Ana", Cents: 100, What: "\x1b[2J", For: []string{"Ana"}},
		"zero amount":         expense("Ana", 0, "Ana"),
		"negative amount":     expense("Ana", -1, "Ana"),
		"too large amount":    expense("Ana", 1_000_000_000_000, "Ana"),
	}
	for name, e := range cases {
		if ledger.Check(e) == nil {
			t.Errorf("ledger: Check with %s: expected an error, found none", name)
		}
	}
}

func withParts(e ledger.Expense, parts ...int64) ledger.Expense {
	e.Parts = parts
	return e
}

func TestSharesAnExpenseByParts(t *testing.T) {
	expectBalances(t, []ledger.Balance{{"Ana", 6000}, {"Ben", -6000}},
		withParts(expense("Ana", 9000, "Ana", "Ben"), 1, 2))
}

func TestGivesLeftoverCentsOfPartsToTheFirstPersonsNamedWhenThePayerDoesNotShare(t *testing.T) {
	expectBalances(t, []ledger.Balance{{"Ana", -2}, {"Ben", -3}, {"Cem", -5}, {"Dia", 10}},
		withParts(expense("Dia", 10, "Ana", "Ben", "Cem"), 1, 2, 4))
}

func TestSharesTheLargestAmountByTheLargestParts(t *testing.T) {
	expectBalances(t, []ledger.Balance{{"Ana", 499_999_999_999}, {"Ben", -499_999_999_999}},
		withParts(expense("Ana", 999_999_999_999, "Ana", "Ben"), ledger.MaxParts, ledger.MaxParts))
}

func TestRejectsBadParts(t *testing.T) {
	cases := map[string][]int64{
		"zero":     {1, 0},
		"negative": {1, -1},
		"too many": {1, ledger.MaxParts + 1},
		"too few":  {1},
		"surplus":  {1, 1, 1},
	}
	for name, parts := range cases {
		if ledger.Check(withParts(expense("Ana", 100, "Ana", "Ben"), parts...)) == nil {
			t.Errorf("ledger: Check with %s parts: expected an error, found none", name)
		}
	}
}

func TestGivesAllLeftoverCentsToThePayerWhoShares(t *testing.T) {
	expectBalances(t, []ledger.Balance{{"Ana", -333}, {"Ben", -333}, {"Cem", 666}},
		expense("Cem", 1001-1, "Ana", "Ben", "Cem"))
	expectBalances(t, []ledger.Balance{{"Ana", -333}, {"Ben", -333}, {"Cem", 666}},
		expense("Cem", 1001, "Ana", "Ben", "Cem"))
}

func TestGivesAllLeftoverCentsOfPartsToThePayerWhoShares(t *testing.T) {
	// The parts of 10 cents round down to 1, 2 and 5.
	expectBalances(t, []ledger.Balance{{"Ana", -1}, {"Ben", 6}, {"Cem", -5}},
		withParts(expense("Ben", 10, "Ana", "Ben", "Cem"), 1, 2, 4))
}

func TestNamesAnAmountOutOfRangeInEuros(t *testing.T) {
	err := ledger.Check(expense("Ana", -1, "Ana"))
	if want := "the amount of -€0.01 is out of range"; err == nil || err.Error() != want {
		t.Errorf("ledger: Check: expected %q, found %v", want, err)
	}
}
