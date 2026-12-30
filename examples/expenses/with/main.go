// Command expenses keeps the costs that friends share, in the current folder.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"expenses/book"
	"expenses/expense"
	"expenses/money"
	"expenses/settle"
)

const file = "expenses.json"

const usage = `usage:
  expenses add <payer> <amount> <what> <person>[:<parts>]...
  expenses remove <number>
  expenses list
  expenses balance
  expenses settle`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "expenses:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) >= 5 && args[0] == "add":
		return add(args[1], args[2], args[3], args[4:])
	case len(args) == 2 && args[0] == "remove":
		return remove(args[1])
	case len(args) == 1 && args[0] == "list":
		return list()
	case len(args) == 1 && args[0] == "balance":
		return balance()
	case len(args) == 1 && args[0] == "settle":
		return settleUp()
	}
	return errors.New(usage)
}

func add(payer, amount, what string, persons []string) error {
	cents, err := money.Parse(amount)
	if err != nil {
		return err
	}
	e := expense.Expense{Payer: payer, Cents: cents, What: what}
	for _, person := range persons {
		share, err := parseShare(person)
		if err != nil {
			return err
		}
		e.For = append(e.For, share)
	}
	if err := e.Check(); err != nil {
		return err
	}
	return book.Add(file, e)
}

// parseShare reads "Ben" as one part and "Ben:2" as two. The last colon
// counts, so "Dr:Who:1" names a person with a colon.
func parseShare(text string) (expense.Share, error) {
	colon := strings.LastIndex(text, ":")
	if colon < 0 {
		return expense.Share{Name: text, Parts: 1}, nil
	}
	parts, err := strconv.ParseUint(text[colon+1:], 10, 31)
	if err != nil {
		return expense.Share{}, fmt.Errorf("%q does not end in a number of parts such as :2", text)
	}
	return expense.Share{Name: text[:colon], Parts: int(parts)}, nil
}

func formatShare(share expense.Share) string {
	if share.Parts == 1 {
		return share.Name
	}
	return fmt.Sprintf("%s:%d", share.Name, share.Parts)
}

func remove(text string) error {
	number, err := strconv.Atoi(text)
	if err != nil {
		return fmt.Errorf("%q is not the number of an expense", text)
	}
	return book.Remove(file, number)
}

func list() error {
	entries, err := book.Load(file)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		e := entry.Expense
		var persons []string
		for _, share := range e.For {
			persons = append(persons, formatShare(share))
		}
		fmt.Printf("%d. %s paid %s for %s (%s)\n",
			entry.Number, e.Payer, money.Format(e.Cents), e.What, strings.Join(persons, ", "))
	}
	return nil
}

func balance() error {
	balances, err := loadBalances()
	if err != nil {
		return err
	}
	for _, b := range balances {
		sign := ""
		if b.Cents > 0 {
			sign = "+"
		}
		fmt.Printf("%s %s%s\n", b.Name, sign, money.Format(b.Cents))
	}
	return nil
}

func settleUp() error {
	balances, err := loadBalances()
	if err != nil {
		return err
	}
	payments := settle.Payments(balances)
	if len(payments) == 0 {
		fmt.Println("Everybody is even")
	}
	for _, p := range payments {
		fmt.Printf("%s pays %s %s\n", p.From, p.To, money.Format(p.Cents))
	}
	return nil
}

func loadBalances() ([]expense.Balance, error) {
	entries, err := book.Load(file)
	if err != nil {
		return nil, err
	}
	var expenses []expense.Expense
	for _, entry := range entries {
		expenses = append(expenses, entry.Expense)
	}
	return expense.Balances(expenses), nil
}
