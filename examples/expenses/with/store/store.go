// Package store keeps the expenses in a JSON file. Only it reads and writes
// that file.
package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"

	"expenses/ledger"
)

// Entry is a saved expense with its number, which it keeps for good.
type Entry struct {
	Number  int
	Expense ledger.Expense
}

// record is an expense as saved. A removed one stays in the file, so that the
// numbers, which are the places in the list, are never used again.
type record struct {
	ledger.Expense
	Removed bool `json:"removed,omitempty"`
}

// Load returns the expenses in the file that are not removed, in the order they
// were added. A file that doesn't exist holds none.
func Load(path string) ([]Entry, error) {
	records, err := read(path)
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for i, r := range records {
		if !r.Removed {
			entries = append(entries, Entry{Number: i + 1, Expense: r.Expense})
		}
	}
	return entries, nil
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

// decode accepts only what would be written back without losing anything.
func decode(data []byte) ([]record, error) {
	// The JSON decoder would silently replace invalid characters.
	if !utf8.Valid(data) {
		return nil, errors.New("it is not valid UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var records []record
	if err := decoder.Decode(&records); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("there is more after the list")
	}
	if records == nil {
		return nil, errors.New("it holds no list")
	}
	for i, r := range records {
		if err := ledger.Check(r.Expense); err != nil {
			return nil, fmt.Errorf("expense %d: %w", i+1, err)
		}
	}
	return records, nil
}

// Add appends an expense that has passed ledger.Check. On an error the file
// stays as it was.
func Add(path string, e ledger.Expense) error {
	return change(path, func(records []record) ([]record, error) {
		return append(records, record{Expense: e}), nil
	})
}

// Remove removes the expense with this number. On an error, such as there being
// no such expense, the file stays as it was.
func Remove(path string, number int) error {
	return change(path, func(records []record) ([]record, error) {
		if number < 1 || number > len(records) || records[number-1].Removed {
			return nil, fmt.Errorf("there is no expense with the number %d", number)
		}
		records[number-1].Removed = true
		return records, nil
	})
}

// change saves what edit makes of the records, while no one else changes them.
func change(path string, edit func([]record) ([]record, error)) error {
	// Replacing a symbolic link would leave the file it points to behind.
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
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
	return save(path, records)
}

// lock keeps two programs that change the file at the same time from losing a
// change.
func lock(path string) (unlock func(), err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return nil, fmt.Errorf("another add or remove is running; if none is, delete %s", path)
	}
	if err != nil {
		return nil, err
	}
	file.Close()
	return func() { os.Remove(path) }, nil
}

// save writes a new file and renames it over the old one, so that a failure
// never leaves half a file.
func save(path string, records []record) error {
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	temp, err := os.CreateTemp(filepath.Dir(path), "expenses-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name()) // nothing is left to remove after the rename
	if err := writeAndClose(temp, mode, records); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

func writeAndClose(file *os.File, mode fs.FileMode, records []record) error {
	encoder := json.NewEncoder(file)
	encoder.SetEscapeHTML(false)
	err := errors.Join(file.Chmod(mode), encoder.Encode(records), file.Sync())
	return errors.Join(err, file.Close())
}
