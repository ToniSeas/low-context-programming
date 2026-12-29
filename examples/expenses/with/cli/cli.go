// Package cli runs the commands of the program and words what it prints.
package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"expenses/ledger"
	"expenses/money"
	"expenses/store"
)

const file = "expenses.json"

const usage = `usage:
  expenses add PAYER AMOUNT DESCRIPTION PERSON[:PARTS]...
  expenses remove NUMBER
  expenses list
  expenses balance
  expenses settle`

// Run does one command on expenses.json in the current folder and returns the
// exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	output, err := execute(args)
	if err == nil {
		_, err = io.WriteString(stdout, output)
	}
	if err != nil {
		fmt.Fprintln(stderr, "expenses:", err)
		return 1
	}
	return 0
}

func execute(args []string) (output string, err error) {
	switch {
	case len(args) >= 5 && args[0] == "add":
		return "", add(args[1], args[2], args[3], args[4:])
	case len(args) == 2 && args[0] == "remove":
		return "", remove(args[1])
	case len(args) == 1 && args[0] == "list":
		return report(list)
	case len(args) == 1 && args[0] == "balance":
		return report(balance)
	case len(args) == 1 && args[0] == "settle":
		return report(settle)
	}
	return "", errors.New(usage)
}

func add(payer, amount, what string, people []string) error {
	cents, err := money.Parse(amount)
	if err != nil {
		return err
	}
	names, parts, err := readPeople(people)
	if err != nil {
		return err
	}
	expense := ledger.Expense{Payer: payer, Cents: cents, What: what, For: names, Parts: parts}
	if err := ledger.Check(expense); err != nil {
		return err
	}
	return store.Add(file, expense)
}

func remove(number string) error {
	n, err := strconv.Atoi(number)
	if err != nil {
		return fmt.Errorf("%q is not the number of an expense", number)
	}
	return store.Remove(file, n)
}

func report(write func([]store.Entry) string) (string, error) {
	expenses, err := store.Load(file)
	if err != nil {
		return "", err
	}
	return write(expenses), nil
}

func list(entries []store.Entry) string {
	var out strings.Builder
	for _, entry := range entries {
		e := entry.Expense
		fmt.Fprintf(&out, "%d. %s paid %s for %s (%s)\n",
			entry.Number, e.Payer, money.Format(e.Cents), e.What, writePeople(e))
	}
	return out.String()
}

func expensesOf(entries []store.Entry) []ledger.Expense {
	expenses := make([]ledger.Expense, len(entries))
	for i, entry := range entries {
		expenses[i] = entry.Expense
	}
	return expenses
}

func settle(entries []store.Entry) string {
	payments := ledger.Settle(expensesOf(entries))
	if len(payments) == 0 {
		return "Everybody is even\n"
	}
	var out strings.Builder
	for _, p := range payments {
		fmt.Fprintf(&out, "%s pays %s %s\n", p.From, p.To, money.Format(p.Cents))
	}
	return out.String()
}

func balance(entries []store.Entry) string {
	var out strings.Builder
	for _, b := range ledger.Balances(expensesOf(entries)) {
		sign := ""
		if b.Cents > 0 {
			sign = "+"
		}
		fmt.Fprintf(&out, "%s %s%s\n", b.Person, sign, money.Format(b.Cents))
	}
	return out.String()
}
