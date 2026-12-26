// Command expenses keeps track of costs shared among friends.
package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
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

const file = "expenses.json"

const usage = `usage:
  expenses add PAYER AMOUNT WHAT NAME[:PARTS]...
  expenses list
  expenses balance
  expenses settle
  expenses remove NUMBER`

type expense struct {
	Payer string   `json:"payer"`
	Cents int64    `json:"cents"`
	What  string   `json:"what"`
	For   []string `json:"for"`
	// Parts holds how many parts each name in For takes. It is left out when
	// everyone takes one.
	Parts []int64 `json:"parts,omitempty"`
	// Removed expenses stay in the file, so that the others keep their
	// numbers and no number is used again.
	Removed bool `json:"removed,omitempty"`
}

// part returns how many parts the i-th name in For takes.
func (e expense) part(i int) int64 {
	if len(e.Parts) == 0 {
		return 1
	}
	return e.Parts[i]
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "expenses:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch cmd := args[0]; {
	case cmd == "add" && len(args) >= 5:
		cents, err := parseCents(args[2])
		if err != nil {
			return err
		}
		names, parts, err := parseNames(args[4:])
		if err != nil {
			return err
		}
		return add(expense{Payer: args[1], Cents: cents, What: args[3], For: names, Parts: parts})
	case cmd == "remove" && len(args) == 2:
		return remove(args[1])
	case (cmd == "list" || cmd == "balance" || cmd == "settle") && len(args) == 1:
		all, err := load()
		if err != nil {
			return err
		}
		if cmd == "list" {
			return list(out, all)
		}
		if cmd == "balance" {
			return balance(out, all)
		}
		return settle(out, all)
	}
	return errors.New(usage)
}

// parseCents reads an amount such as "30", "30.5" or "30.00" without using
// floating point, which cannot represent most cent values exactly.
func parseCents(s string) (int64, error) {
	bad := fmt.Errorf("invalid amount %q: want a positive number such as 30.00", s)
	whole, frac, point := strings.Cut(s, ".")
	if whole == "" || (point && frac == "") || len(frac) > 2 {
		return 0, bad
	}
	var cents int64
	for _, c := range whole + frac + "00"[len(frac):] {
		if c < '0' || c > '9' {
			return 0, bad
		}
		d := int64(c - '0')
		if cents > (math.MaxInt64-d)/10 {
			return 0, fmt.Errorf("amount %q is too large", s)
		}
		cents = cents*10 + d
	}
	if cents == 0 {
		return 0, bad
	}
	return cents, nil
}

// parseNames reads arguments such as "Ana" or "Ben:2". The parts follow the
// last colon, so a name that has a colon can be given as "Team:A:1". The parts
// are nil when everyone takes one.
func parseNames(args []string) (names []string, parts []int64, err error) {
	weighted := false
	for _, arg := range args {
		name, n := arg, int64(1)
		if i := strings.LastIndexByte(arg, ':'); i >= 0 {
			u, err := strconv.ParseUint(arg[i+1:], 10, 63)
			if err != nil || u == 0 {
				return nil, nil, fmt.Errorf("invalid parts in %q: want a name and a positive whole number such as Ben:2", arg)
			}
			name, n = arg[:i], int64(u)
		}
		names = append(names, name)
		parts = append(parts, n)
		weighted = weighted || n != 1
	}
	if !weighted {
		parts = nil
	}
	return names, parts, nil
}

// checkText rejects text that would break the one-line output or be altered
// when saved as JSON.
func checkText(kind, s string) error {
	if s == "" || strings.TrimSpace(s) != s || !utf8.ValidString(s) ||
		strings.ContainsFunc(s, func(r rune) bool {
			return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
		}) {
		return fmt.Errorf("invalid %s %q: it must not be empty, start or end with a space, or contain control characters", kind, s)
	}
	return nil
}

func (e expense) check() error {
	if e.Cents <= 0 {
		return errors.New("amount must be positive")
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
	seen := make(map[string]bool)
	for _, name := range e.For {
		if err := checkText("name", name); err != nil {
			return err
		}
		if seen[name] {
			return fmt.Errorf("%q is named twice", name)
		}
		seen[name] = true
	}
	if len(e.Parts) != 0 && len(e.Parts) != len(e.For) {
		return errors.New("the parts do not match the names")
	}
	var parts int64
	for i := range e.For {
		n := e.part(i)
		if n <= 0 {
			return errors.New("parts must be positive")
		}
		if n > math.MaxInt64-parts {
			return errors.New("too many parts")
		}
		parts += n
	}
	return nil
}

// checkAll validates the expenses. The total of those not removed must fit in
// an int64, which guarantees that no balance can overflow.
func checkAll(all []expense) error {
	var total int64
	for i, e := range all {
		if err := e.check(); err != nil {
			return fmt.Errorf("expense %d: %w", i+1, err)
		}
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

// load returns the saved expenses. A missing file means there are none.
func load() ([]expense, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return []expense{}, nil
	}
	if err != nil {
		return nil, err
	}
	var all []expense
	dec := json.NewDecoder(bytes.NewReader(data))
	// Unknown fields would be lost when the file is rewritten.
	dec.DisallowUnknownFields()
	if err := dec.Decode(&all); err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", file, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("cannot read %s: unexpected data after the list", file)
	}
	if all == nil {
		return nil, fmt.Errorf("cannot read %s: not a list", file)
	}
	if err := checkAll(all); err != nil {
		return nil, fmt.Errorf("cannot read %s: %w", file, err)
	}
	return all, nil
}

func add(e expense) error {
	if err := e.check(); err != nil {
		return err
	}
	all, err := load()
	if err != nil {
		return err
	}
	all = append(all, e)
	if err := checkAll(all); err != nil {
		return err
	}
	return save(all)
}

// remove marks the expense with the given number as removed.
func remove(number string) error {
	n, err := strconv.ParseUint(number, 10, 63)
	if err != nil || n == 0 {
		return fmt.Errorf("invalid number %q: want the number of an expense, as shown by list", number)
	}
	all, err := load()
	if err != nil {
		return err
	}
	if n > uint64(len(all)) || all[n-1].Removed {
		return fmt.Errorf("there is no expense %d", n)
	}
	all[n-1].Removed = true
	return save(all)
}

// save writes to a temporary file and renames it over the old one, so that a
// failed write leaves the old file untouched.
func save(all []expense) (err error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(all); err != nil {
		return err
	}

	path, mode := file, fs.FileMode(0o644)
	info, err := os.Stat(file)
	switch {
	case err == nil:
		mode = info.Mode().Perm()
		// Replace the target of a symbolic link, not the link itself.
		if path, err = filepath.EvalSymlinks(file); err != nil {
			return err
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".expenses-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(buf.Bytes()); err != nil {
		return err
	}
	if err = tmp.Chmod(mode); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func list(out io.Writer, all []expense) error {
	for i, e := range all {
		if e.Removed {
			continue
		}
		names := slices.Clone(e.For)
		for j := range names {
			if n := e.part(j); n != 1 {
				names[j] += fmt.Sprintf(":%d", n)
			}
		}
		_, err := fmt.Fprintf(out, "%d. %s paid %s for %s (%s)\n",
			i+1, e.Payer, format(e.Cents), e.What, strings.Join(names, ", "))
		if err != nil {
			return err
		}
	}
	return nil
}

// shares splits the cents of an expense by parts. Each share is rounded down,
// and the cents left over all go to the payer. If the payer does not share the
// expense, they go one each to the first names.
func (e expense) shares() []int64 {
	var parts int64
	for i := range e.For {
		parts += e.part(i)
	}
	left := e.Cents
	shares := make([]int64, len(e.For))
	for i := range shares {
		// cents * part can exceed 64 bits. The quotient cannot, since no
		// part is larger than the sum of the parts.
		hi, lo := bits.Mul64(uint64(e.Cents), uint64(e.part(i)))
		share, _ := bits.Div64(hi, lo, uint64(parts))
		shares[i] = int64(share)
		left -= shares[i]
	}
	if i := slices.Index(e.For, e.Payer); i >= 0 {
		shares[i] += left
		return shares
	}
	// Rounding down loses less than a cent per name, so left < len(shares).
	for i := range left {
		shares[i]++
	}
	return shares
}

// balances returns what each person is owed (positive) or owes (negative).
func balances(all []expense) map[string]int64 {
	b := make(map[string]int64)
	for _, e := range all {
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

// compareNames orders names alphabetically regardless of case, with a fixed
// order for "ana" and "Ana".
func compareNames(x, y string) int {
	if c := strings.Compare(strings.ToLower(x), strings.ToLower(y)); c != 0 {
		return c
	}
	return strings.Compare(x, y)
}

func balance(out io.Writer, all []expense) error {
	b := balances(all)
	names := make([]string, 0, len(b))
	for name := range b {
		names = append(names, name)
	}
	slices.SortFunc(names, compareNames)
	for _, name := range names {
		sign := ""
		if b[name] > 0 {
			sign = "+"
		}
		if _, err := fmt.Fprintf(out, "%s %s%s\n", name, sign, format(b[name])); err != nil {
			return err
		}
	}
	return nil
}

// settle writes payments that bring every balance to zero. Each time, the one
// who owes the most pays the one who is owed the most, as much as possible.
func settle(out io.Writer, all []expense) error {
	b := balances(all)
	names := slices.SortedFunc(maps.Keys(b), compareNames)
	for even := true; ; even = false {
		// MinFunc and MaxFunc return the first of equals, which is the first
		// in the alphabet.
		byBalance := func(x, y string) int { return cmp.Compare(b[x], b[y]) }
		var from, to string
		if len(names) > 0 {
			from = slices.MinFunc(names, byBalance)
			to = slices.MaxFunc(names, byBalance)
		}
		// The balances add up to zero, so if nobody owes, nobody is owed.
		if b[from] == 0 {
			if even {
				_, err := fmt.Fprintln(out, "Everybody is even")
				return err
			}
			return nil
		}
		cents := min(-b[from], b[to])
		if _, err := fmt.Fprintf(out, "%s pays %s %s\n", from, to, format(cents)); err != nil {
			return err
		}
		b[from] += cents
		b[to] -= cents
	}
}

// format writes cents as an amount in euros, such as "-€10.00". No amount here
// can be math.MinInt64, so negating is safe.
func format(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s€%d.%02d", sign, cents/100, cents%100)
}
