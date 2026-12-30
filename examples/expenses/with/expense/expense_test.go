package expense

import (
	"reflect"
	"testing"
)

// equally is one part for each of the persons.
func equally(names ...string) []Share {
	var shares []Share
	for _, name := range names {
		shares = append(shares, Share{name, 1})
	}
	return shares
}

func dinner() Expense {
	return Expense{Payer: "Ana", Cents: 3000, What: "Dinner", For: equally("Ana", "Ben", "Cem")}
}

func TestCheckAcceptsAPayerWhoDoesNotShare(t *testing.T) {
	e := dinner()
	e.Payer = "Dee"
	if err := e.Check(); err != nil {
		t.Errorf("expense.Check: expected no error, found %v", err)
	}
}

func TestCheckRejectsWhatCannotBeAnExpense(t *testing.T) {
	for name, spoil := range map[string]func(*Expense){
		"zero amount":       func(e *Expense) { e.Cents = 0 },
		"negative amount":   func(e *Expense) { e.Cents = -1 },
		"too large amount":  func(e *Expense) { e.Cents = MaxCents + 1 },
		"nobody to share":   func(e *Expense) { e.For = nil },
		"person twice":      func(e *Expense) { e.For = []Share{{"Ben", 1}, {"Ben", 2}} },
		"no part":           func(e *Expense) { e.For = []Share{{"Ben", 0}} },
		"negative parts":    func(e *Expense) { e.For = []Share{{"Ben", -1}} },
		"too many parts":    func(e *Expense) { e.For = []Share{{"Ben", MaxParts + 1}} },
		"empty payer":       func(e *Expense) { e.Payer = "" },
		"empty person":      func(e *Expense) { e.For = equally("") },
		"blank what":        func(e *Expense) { e.What = "  " },
		"space around name": func(e *Expense) { e.For = equally("Ana ") },
		"line break":        func(e *Expense) { e.What = "a\nb" },
		"invalid UTF-8":     func(e *Expense) { e.Payer = "Jos\xe9" },
	} {
		e := dinner()
		spoil(&e)
		if e.Check() == nil {
			t.Errorf("expense.Check, %s: expected an error, found none", name)
		}
	}
}

func expectBalances(t *testing.T, list []Expense, want ...Balance) {
	t.Helper()
	if got := Balances(list); !reflect.DeepEqual(got, want) {
		t.Errorf("expense.Balances: expected %v, found %v", want, got)
	}
}

func TestBalancesShareEqually(t *testing.T) {
	expectBalances(t, []Expense{dinner()},
		Balance{"Ana", 2000}, Balance{"Ben", -1000}, Balance{"Cem", -1000})
}

func TestCheckWritesTheLimitsOfTheAmountWithTheEuroSign(t *testing.T) {
	e := dinner()
	e.Cents = 0
	want := "the amount must be more than €0.00 and at most €1000000000.00"
	if err := e.Check(); err == nil || err.Error() != want {
		t.Errorf("expense.Check: expected the error %q, found %v", want, err)
	}
}

// Ben is named last, and owes both cents that 101 leaves over.
func TestBalancesGiveAllLeftCentsToThePayerWhoShares(t *testing.T) {
	e := Expense{Payer: "Ben", Cents: 101, What: "Gum", For: equally("Cem", "Ana", "Ben")}
	expectBalances(t, []Expense{e},
		Balance{"Ana", -33}, Balance{"Ben", 66}, Balance{"Cem", -33})
}

func TestBalancesGiveTheLeftCentToThePayerWhateverTheirParts(t *testing.T) {
	e := Expense{Payer: "Cem", Cents: 10100, What: "x", For: []Share{{"Ana", 1}, {"Ben", 3}, {"Cem", 2}}}
	expectBalances(t, []Expense{e},
		Balance{"Ana", -1683}, Balance{"Ben", -5050}, Balance{"Cem", 6733})
}

func TestBalancesGiveLeftCentsToTheFirstNamedWhenThePayerDoesNotShare(t *testing.T) {
	e := Expense{Payer: "Dee", Cents: 101, What: "Gum", For: equally("Cem", "Ana", "Ben")}
	expectBalances(t, []Expense{e},
		Balance{"Ana", -34}, Balance{"Ben", -33}, Balance{"Cem", -34}, Balance{"Dee", 101})
}

// Exactly 16.83, 50.50 and 33.66 of 101.00 would be a sixth, a half and a third.
func TestBalancesGiveOneLeftCentToEachOfTheFirstNamedWhateverTheirParts(t *testing.T) {
	e := Expense{Payer: "Dee", Cents: 10100, What: "x", For: []Share{{"Ana", 1}, {"Ben", 3}, {"Cem", 2}}}
	expectBalances(t, []Expense{e},
		Balance{"Ana", -1684}, Balance{"Ben", -5050}, Balance{"Cem", -3366}, Balance{"Dee", 10100})
}

func TestBalancesShareTheLargestAmountByTheMostParts(t *testing.T) {
	e := Expense{Payer: "Ana", Cents: MaxCents, What: "x", For: []Share{{"Ben", MaxParts}, {"Cem", MaxParts}}}
	expectBalances(t, []Expense{e},
		Balance{"Ana", MaxCents}, Balance{"Ben", -MaxCents / 2}, Balance{"Cem", -MaxCents / 2})
}

func TestBalancesKeepPersonsWhoAreEven(t *testing.T) {
	e := Expense{Payer: "Ana", Cents: 500, What: "Taxi", For: equally("Ana")}
	expectBalances(t, []Expense{e}, Balance{"Ana", 0})
}

func TestBalancesAreInAlphabeticalOrderWhateverTheCase(t *testing.T) {
	e := Expense{Payer: "cem", Cents: 3, What: "x", For: equally("ben", "Zoe", "Ben")}
	expectBalances(t, []Expense{e},
		Balance{"Ben", -1}, Balance{"ben", -1}, Balance{"cem", 3}, Balance{"Zoe", -1})
}

func TestBalancesPutAccentedLettersWithTheirPlainLetter(t *testing.T) {
	e := Expense{Payer: "Zoe", Cents: 4, What: "x", For: equally("Émile", "Łukasz", "Eva", "Zoe")}
	expectBalances(t, []Expense{e},
		Balance{"Émile", -1}, Balance{"Eva", -1}, Balance{"Łukasz", -1}, Balance{"Zoe", 3})
}
