package cli

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"expenses/ledger"
)

// readPeople reads arguments such as "Ana" or "Ben:2" into the names and parts
// of an expense. The parts follow the last colon, so a name that has a colon
// is written with them: "team:blue:1".
func readPeople(args []string) (names []string, parts []int64, err error) {
	for _, arg := range args {
		name, count, err := readPerson(arg)
		if err != nil {
			return nil, nil, err
		}
		names, parts = append(names, name), append(parts, count)
	}
	if !slices.ContainsFunc(parts, func(count int64) bool { return count != 1 }) {
		parts = nil
	}
	return names, parts, nil
}

func readPerson(arg string) (name string, parts int64, err error) {
	colon := strings.LastIndex(arg, ":")
	if colon < 0 {
		return arg, 1, nil
	}
	// ParseUint accepts digits only; ledger.Check has the limits.
	count, err := strconv.ParseUint(arg[colon+1:], 10, 63)
	if err != nil {
		return "", 0, fmt.Errorf("%q does not end in a number of parts, such as Ben:2 (a name with a colon is written as %q)", arg, arg+":1")
	}
	return arg[:colon], int64(count), nil
}

func writePeople(e ledger.Expense) string {
	people := slices.Clone(e.For)
	for i, count := range e.Parts {
		if count != 1 {
			people[i] = fmt.Sprintf("%s:%d", people[i], count)
		}
	}
	return strings.Join(people, ", ")
}
