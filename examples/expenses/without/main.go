// Command expenses keeps track of costs shared by a group of friends.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const fileName = "expenses.json"

const usage = `usage:
  expenses add <payer> <amount> <what> <person>[:<parts>]...
  expenses remove <number>
  expenses list
  expenses balance
  expenses settle`

// Expense is one entry in expenses.json. Its number is its position in the
// file, so a removed expense stays there, marked as removed.
type Expense struct {
	Payer string   `json:"payer"`
	Cents int64    `json:"cents"`
	What  string   `json:"what"`
	For   []string `json:"for"`
	// Parts says how many parts each person in For takes, in the same order.
	// It is left out when everybody takes one.
	Parts   []int64 `json:"parts,omitempty"`
	Removed bool    `json:"removed,omitempty"`
}

// parts returns how many parts the person at index i of For takes.
func (e Expense) parts(i int) int64 {
	if len(e.Parts) == 0 {
		return 1
	}
	return e.Parts[i]
}

func main() {
	if err := run(os.Args[1:], fileName, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "expenses:", err)
		os.Exit(1)
	}
}

func run(args []string, path string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("no command\n" + usage)
	}
	switch cmd := args[0]; cmd {
	case "add":
		return add(args[1:], path)
	case "remove":
		return remove(args[1:], path)
	case "list", "balance", "settle":
		if len(args) > 1 {
			return fmt.Errorf("%s takes no arguments\n%s", cmd, usage)
		}
		expenses, err := load(path)
		if err != nil {
			return err
		}
		switch cmd {
		case "list":
			return list(expenses, out)
		case "balance":
			return balance(expenses, out)
		default:
			return settle(expenses, out)
		}
	default:
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
}

func add(args []string, path string) error {
	if len(args) < 4 {
		return errors.New("add needs a payer, an amount, a description and at least one person\n" + usage)
	}
	cents, err := parseAmount(args[1])
	if err != nil {
		return err
	}
	e := Expense{Payer: args[0], Cents: cents, What: args[2]}
	e.For, e.Parts, err = parsePeople(args[3:])
	if err != nil {
		return err
	}
	if err := e.check(); err != nil {
		return err
	}
	expenses, err := load(path)
	if err != nil {
		return err
	}
	expenses = append(expenses, e)
	if err := checkTotal(expenses); err != nil {
		return err
	}
	return save(path, expenses)
}

// parsePeople splits arguments such as "Ana" and "Ben:2" into names and
// parts. The parts follow the last colon, so "a:b:1" is one part for "a:b".
// The parts are nil when everybody takes one.
func parsePeople(args []string) (names []string, parts []int64, err error) {
	weighted := false
	for _, arg := range args {
		name, n := arg, int64(1)
		if i := strings.LastIndexByte(arg, ':'); i >= 0 {
			name = arg[:i]
			n, err = strconv.ParseInt(arg[i+1:], 10, 64)
			if err != nil || !isDigits(arg[i+1:]) || n == 0 {
				return nil, nil, fmt.Errorf("%q does not end in a number of parts such as Ben:2", arg)
			}
		}
		weighted = weighted || n != 1
		names = append(names, name)
		parts = append(parts, n)
	}
	if !weighted {
		parts = nil
	}
	return names, parts, nil
}

// remove marks the expense with the given number as removed. It stays in the
// file, so that the others keep their numbers and its number is not used again.
func remove(args []string, path string) error {
	if len(args) != 1 {
		return errors.New("remove needs the number of one expense\n" + usage)
	}
	number, err := strconv.Atoi(args[0])
	if err != nil || !isDigits(args[0]) {
		return fmt.Errorf("%q is not the number of an expense", args[0])
	}
	expenses, err := load(path)
	if err != nil {
		return err
	}
	if number < 1 || number > len(expenses) || expenses[number-1].Removed {
		return fmt.Errorf("there is no expense %d", number)
	}
	expenses[number-1].Removed = true
	return save(path, expenses)
}

// parseAmount turns an amount such as "30", "30.5" or "30.00" into cents.
// It does not go through floating point, so no cent is lost to rounding.
func parseAmount(s string) (int64, error) {
	bad := fmt.Errorf("%q is not an amount such as 30.00", s)
	whole, frac, hasPoint := strings.Cut(s, ".")
	if !isDigits(whole) || (hasPoint && (!isDigits(frac) || len(frac) > 2)) {
		return 0, bad
	}
	cents, err := strconv.ParseInt(whole+(frac + "00")[:2], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("amount %q is too large", s)
	}
	if cents == 0 {
		return 0, errors.New("the amount must be more than zero")
	}
	return cents, nil
}

func isDigits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// check reports whether the expense can be stored and shared.
func (e Expense) check() error {
	if e.Cents <= 0 {
		return errors.New("the amount must be more than zero")
	}
	if err := checkText("payer", e.Payer); err != nil {
		return err
	}
	if err := checkText("description", e.What); err != nil {
		return err
	}
	if len(e.For) == 0 {
		return errors.New("nobody to share the expense")
	}
	if len(e.Parts) != 0 && len(e.Parts) != len(e.For) {
		return errors.New("the parts do not match the persons")
	}
	var total int64
	seen := make(map[string]bool, len(e.For))
	for i, name := range e.For {
		if err := checkText("name", name); err != nil {
			return err
		}
		if seen[name] {
			return fmt.Errorf("%q is named twice", name)
		}
		seen[name] = true

		n := e.parts(i)
		if n <= 0 {
			return fmt.Errorf("%q must take at least one part", name)
		}
		if n > math.MaxInt64-total {
			return errors.New("there are too many parts")
		}
		total += n
	}
	return nil
}

// checkText rejects text that would break the one-line output or would not
// survive being written to JSON.
func checkText(kind, s string) error {
	switch {
	case strings.TrimSpace(s) == "":
		return fmt.Errorf("the %s is empty", kind)
	case !utf8.ValidString(s):
		return fmt.Errorf("the %s %q is not valid UTF-8", kind, s)
	case strings.ContainsFunc(s, unicode.IsControl):
		return fmt.Errorf("the %s %q contains a control character", kind, s)
	}
	return nil
}

// checkTotal makes sure that the sum of all expenses that are not removed,
// and with it every balance, fits in an int64.
func checkTotal(expenses []Expense) error {
	var total int64
	for _, e := range expenses {
		if e.Removed {
			continue
		}
		if e.Cents > math.MaxInt64-total {
			return errors.New("the total of all expenses is too large")
		}
		total += e.Cents
	}
	return nil
}

// load reads the expenses. A missing file means there are none yet.
func load(path string) ([]Expense, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return []Expense{}, nil
	}
	if err != nil {
		return nil, err
	}

	var expenses []Expense
	dec := json.NewDecoder(bytes.NewReader(data))
	// An unknown field would be dropped by the next save.
	dec.DisallowUnknownFields()
	if err := dec.Decode(&expenses); err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", path, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("cannot read %s: there is text after the list", path)
	}
	if expenses == nil {
		return nil, fmt.Errorf("cannot read %s: it is not a list", path)
	}
	for i, e := range expenses {
		if err := e.check(); err != nil {
			return nil, fmt.Errorf("cannot read %s: expense %d: %w", path, i+1, err)
		}
	}
	if err := checkTotal(expenses); err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", path, err)
	}
	return expenses, nil
}

// save replaces the file in one step, so that a failure leaves the old
// contents in place.
func save(path string, expenses []Expense) (err error) {
	var data bytes.Buffer
	enc := json.NewEncoder(&data)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(expenses); err != nil {
		return err
	}

	mode := fs.FileMode(0o644)
	// Write through a symlink instead of replacing it with a plain file.
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		mode = info.Mode().Perm()
		// A rename would replace even a write-protected file.
		if mode&0o222 == 0 {
			return fmt.Errorf("%s is write-protected", path)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), fileName+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.Write(data.Bytes()); err != nil {
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func list(expenses []Expense, out io.Writer) error {
	for i, e := range expenses {
		if e.Removed {
			continue
		}
		people := make([]string, len(e.For))
		for j, name := range e.For {
			people[j] = name
			if n := e.parts(j); n != 1 {
				people[j] = fmt.Sprintf("%s:%d", name, n)
			}
		}
		_, err := fmt.Fprintf(out, "%d. %s paid %s for %s (%s)\n",
			i+1, e.Payer, formatCents(e.Cents), e.What, strings.Join(people, ", "))
		if err != nil {
			return err
		}
	}
	return nil
}

// balances returns what each person is owed (positive) or owes (negative).
func balances(expenses []Expense) map[string]int64 {
	b := map[string]int64{}
	for _, e := range expenses {
		if e.Removed {
			continue
		}
		b[e.Payer] += e.Cents
		for i, share := range e.shares() {
			b[e.For[i]] -= share
		}
	}
	return b
}

// shares splits the amount according to the parts, in the order of For.
func (e Expense) shares() []int64 {
	var total int64
	for i := range e.For {
		total += e.parts(i)
	}
	shares := make([]int64, len(e.For))
	left := e.Cents
	for i := range e.For {
		// cents * parts / total, rounded down. The product can exceed an int64.
		hi, lo := bits.Mul64(uint64(e.Cents), uint64(e.parts(i)))
		share, _ := bits.Div64(hi, lo, uint64(total))
		shares[i] = int64(share)
		left -= shares[i]
	}
	// The cents left over, fewer than there are persons, go to the payer. If the
	// payer does not share the expense, they go to the first persons named.
	if i := slices.Index(e.For, e.Payer); i >= 0 {
		shares[i] += left
	} else {
		for i := range left {
			shares[i]++
		}
	}
	return shares
}

func balance(expenses []Expense, out io.Writer) error {
	b := balances(expenses)
	for _, name := range sortedNames(b) {
		sign := ""
		if b[name] > 0 {
			sign = "+"
		}
		if _, err := fmt.Fprintf(out, "%s %s%s\n", name, sign, formatCents(b[name])); err != nil {
			return err
		}
	}
	return nil
}

// sortedNames returns the names in b in alphabetical order, without regard to
// case: "ben" comes before "Cem".
func sortedNames(b map[string]int64) []string {
	names := make([]string, 0, len(b))
	for name := range b {
		names = append(names, name)
	}
	slices.SortFunc(names, func(x, y string) int {
		if c := strings.Compare(strings.ToLower(x), strings.ToLower(y)); c != 0 {
			return c
		}
		return strings.Compare(x, y)
	})
	return names
}

// settle writes the payments that get everybody even. Each time, the person who
// owes the most pays the person who is owed the most, as much as possible. Of
// equal amounts, the first name in the alphabet comes first.
func settle(expenses []Expense, out io.Writer) error {
	b := balances(expenses)
	names := sortedNames(b)
	for paid := false; ; paid = true {
		// No name is empty, so b[""] is zero. Only a strictly larger amount
		// replaces an earlier name.
		var from, to string
		for _, name := range names {
			if b[name] < b[from] {
				from = name
			}
			if b[name] > b[to] {
				to = name
			}
		}
		// The balances add up to zero, so nobody is owed when nobody owes.
		if from == "" {
			if paid {
				return nil
			}
			_, err := fmt.Fprintln(out, "Everybody is even")
			return err
		}
		amount := min(-b[from], b[to])
		b[from] += amount
		b[to] -= amount
		if _, err := fmt.Fprintf(out, "%s pays %s %s\n", from, to, formatCents(amount)); err != nil {
			return err
		}
	}
}

// formatCents writes cents as euros with two decimals, such as -€10.00.
func formatCents(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s€%d.%02d", sign, cents/100, cents%100)
}
