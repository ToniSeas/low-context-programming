// Package book keeps the expenses in a file, a JSON list such as
// [{"payer": "Ana", "cents": 3000, "what": "Dinner", "for": ["Ana", "Ben"], "parts": [1, 2]}].
// "parts" goes with "for" and is left out when everybody takes one. A removed
// expense stays in the list, with "removed": true, so that the number of an
// expense is its place in the list and is never used again.
// Only this package reads and writes the file.
package book

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"unicode/utf8"

	"expenses/expense"
)

// Entry is an expense with the number it was saved under.
type Entry struct {
	Number  int
	Expense expense.Expense
}

// record is an expense as the file has it.
type record struct {
	Payer   string   `json:"payer"`
	Cents   int64    `json:"cents"`
	What    string   `json:"what"`
	For     []string `json:"for"`
	Parts   []int    `json:"parts,omitempty"`
	Removed bool     `json:"removed,omitempty"`
}

// Load reads the expenses that aren't removed, in the order they were added.
// A file that doesn't exist has none. A file with anything unexpected is an error.
func Load(path string) ([]Entry, error) {
	records, err := read(path)
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for i, r := range records {
		if !r.Removed {
			entries = append(entries, Entry{i + 1, r.expense()})
		}
	}
	return entries, nil
}

// Add saves one more expense, which must pass its Check.
// If it returns an error, the file is as it was.
func Add(path string, e expense.Expense) error {
	return change(path, func(records []record) ([]record, error) {
		return append(records, newRecord(e)), nil
	})
}

// Remove removes the expense with the number. It is an error if there is none,
// also when it was removed before. If it returns an error, the file is as it was.
func Remove(path string, number int) error {
	return change(path, func(records []record) ([]record, error) {
		if number < 1 || number > len(records) || records[number-1].Removed {
			return nil, fmt.Errorf("there is no expense %d", number)
		}
		records[number-1].Removed = true
		return records, nil
	})
}

// change saves what edit makes of the records, while no other program does.
func change(path string, edit func([]record) ([]record, error)) error {
	unlock, err := lock(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	records, err := read(path)
	if err != nil {
		return err
	}
	records, err = edit(records)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return replace(path, append(data, '\n'))
}

func read(path string) ([]record, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	records, err := decode(data)
	if err != nil {
		return nil, fmt.Errorf("%s is damaged: %w", path, err)
	}
	return records, nil
}

// decode rejects all that a later save would silently drop or change.
func decode(data []byte) ([]record, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("not valid UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var records []record
	if err := decoder.Decode(&records); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("text after the list")
	}
	for i, r := range records {
		if err := r.check(); err != nil {
			return nil, fmt.Errorf("expense %d: %w", i+1, err)
		}
	}
	return records, nil
}

func (r record) check() error {
	if r.Parts != nil && len(r.Parts) != len(r.For) {
		return errors.New(`"parts" and "for" differ in length`)
	}
	return r.expense().Check()
}

func (r record) expense() expense.Expense {
	shares := make([]expense.Share, len(r.For))
	for i, name := range r.For {
		shares[i] = expense.Share{Name: name, Parts: 1}
		if r.Parts != nil {
			shares[i].Parts = r.Parts[i]
		}
	}
	return expense.Expense{Payer: r.Payer, Cents: r.Cents, What: r.What, For: shares}
}

func newRecord(e expense.Expense) record {
	r := record{Payer: e.Payer, Cents: e.Cents, What: e.What}
	var parts []int
	for _, share := range e.For {
		r.For = append(r.For, share.Name)
		parts = append(parts, share.Parts)
	}
	if slices.ContainsFunc(parts, func(n int) bool { return n != 1 }) {
		r.Parts = parts
	}
	return r
}
