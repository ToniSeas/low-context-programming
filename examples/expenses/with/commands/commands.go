// Package commands is the command line of the program: it reads the
// arguments and writes the answers.
package commands

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"expenses/ledger"
	"expenses/money"
	"expenses/savedfile"
)

// The file is in the current folder.
const file = "expenses.json"

const usage = `usage:
  expenses add <payer> <amount> <what> <person>[:<parts>]...
  expenses list
  expenses balance
  expenses settle
  expenses remove <number>`

// Run does the command in args, which are without the program's name, and
// returns the exit code: 0, or 1 after writing what is wrong to stderr.
func Run(args []string, stdout, stderr io.Writer) int {
	if err := run(args, stdout); err != nil {
		fmt.Fprintln(stderr, "expenses:", err)
		return 1
	}
	return 0
}

func run(args []string, stdout io.Writer) error {
	switch {
	case len(args) >= 5 && args[0] == "add":
		return add(args[1], args[2], args[3], args[4:])
	case len(args) == 1 && args[0] == "list":
		return write(stdout, listLines)
	case len(args) == 1 && args[0] == "balance":
		return write(stdout, balanceLines)
	case len(args) == 1 && args[0] == "settle":
		return write(stdout, settleLines)
	case len(args) == 2 && args[0] == "remove":
		return remove(args[1])
	}
	return errors.New(usage)
}

func add(payer, amount, what string, persons []string) error {
	cents, err := money.Parse(amount)
	if err != nil {
		return err
	}
	e := ledger.Expense{Payer: payer, Cents: cents, What: what}
	for _, person := range persons {
		share, err := parseShare(person)
		if err != nil {
			return err
		}
		e.For = append(e.For, share)
	}
	return savedfile.Update(file, func(list []ledger.Expense) ([]ledger.Expense, error) {
		return ledger.Append(list, e)
	})
}

// parseShare reads "Ben" or "Ben:2". The parts follow the last colon, so that
// a saved name with a colon can still be written, as "Room:2:1".
func parseShare(person string) (ledger.Share, error) {
	colon := strings.LastIndex(person, ":")
	if colon < 0 {
		return ledger.Share{Name: person, Parts: 1}, nil
	}
	parts, err := strconv.ParseUint(person[colon+1:], 10, 63)
	// "Ben::2" is a typing mistake, not a person called "Ben:".
	if err != nil || strings.HasSuffix(person[:colon], ":") {
		return ledger.Share{}, fmt.Errorf("%q: after the colon comes a number of parts, as in Ben:2", person)
	}
	return ledger.Share{Name: person[:colon], Parts: int64(parts)}, nil
}

func remove(text string) error {
	number, err := strconv.Atoi(text)
	if err != nil {
		return fmt.Errorf("%q is not the number of an expense", text)
	}
	return savedfile.Update(file, func(list []ledger.Expense) ([]ledger.Expense, error) {
		return ledger.Remove(list, number)
	})
}

func write(stdout io.Writer, lines func([]ledger.Expense) []string) error {
	list, err := savedfile.Read(file)
	if err != nil {
		return err
	}
	for _, line := range lines(list) {
		if _, err := fmt.Fprintln(stdout, line); err != nil {
			return err
		}
	}
	return nil
}

func listLines(list []ledger.Expense) []string {
	var lines []string
	for i, e := range list {
		if e.Removed {
			continue
		}
		lines = append(lines, fmt.Sprintf("%d. %s paid %s for %s (%s)",
			i+1, e.Payer, e.Cents, e.What, persons(e.For)))
	}
	return lines
}

func persons(shares []ledger.Share) string {
	var written []string
	for _, s := range shares {
		if s.Parts == 1 {
			written = append(written, s.Name)
		} else {
			written = append(written, fmt.Sprintf("%s:%d", s.Name, s.Parts))
		}
	}
	return strings.Join(written, ", ")
}

func balanceLines(list []ledger.Expense) []string {
	var lines []string
	for _, b := range ledger.Balances(list) {
		sign := ""
		if b.Cents > 0 {
			sign = "+"
		}
		lines = append(lines, fmt.Sprintf("%s %s%s", b.Name, sign, b.Cents))
	}
	return lines
}

func settleLines(list []ledger.Expense) []string {
	var lines []string
	for _, p := range ledger.Settle(list) {
		lines = append(lines, fmt.Sprintf("%s pays %s %s", p.From, p.To, p.Cents))
	}
	if lines == nil {
		return []string{"Everybody is even"}
	}
	return lines
}
