package savedfile_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"expenses/ledger"
	"expenses/savedfile"
)

// The example of the request.
const example = `[{"payer": "Ana", "cents": 3000, "what": "Dinner", "for": ["Ana", "Ben", "Cem"]}]`

var dinner = ledger.Expense{Payer: "Ana", Cents: 3000, What: "Dinner", For: onePart("Ana", "Ben", "Cem")}

// Written by the version before parts and remove, where a name could end in ":2".
const earlier = `[
  {
    "payer": "Ben",
    "cents": 100,
    "what": "Taxi",
    "for": [
      "Ana",
      "Room:2",
      "Cem"
    ]
  }
]
`

var taxi = ledger.Expense{Payer: "Ben", Cents: 100, What: "Taxi", For: onePart("Ana", "Room:2", "Cem")}

func onePart(names ...string) []ledger.Share {
	var shares []ledger.Share
	for _, name := range names {
		shares = append(shares, ledger.Share{Name: name, Parts: 1})
	}
	return shares
}

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "expenses.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func content(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("savedfile: want a file at %s: %v", path, err)
	}
	return string(data)
}

func addDinner(list []ledger.Expense) ([]ledger.Expense, error) {
	return ledger.Append(list, dinner)
}

func wantList(t *testing.T, path string, want ...ledger.Expense) {
	t.Helper()
	got, err := savedfile.Read(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("savedfile.Read: want %v, got %v, %v", want, got, err)
	}
}

func TestRead(t *testing.T) {
	t.Run("reads the format of the request", func(t *testing.T) {
		wantList(t, write(t, example), dinner)
	})
	t.Run("reads a file of the earlier version", func(t *testing.T) {
		wantList(t, write(t, earlier), taxi)
	})
	t.Run("finds no expenses when there is no file", func(t *testing.T) {
		wantList(t, filepath.Join(t.TempDir(), "expenses.json"))
	})
}

func TestUpdate(t *testing.T) {
	t.Run("creates the file with the fields of the request", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "expenses.json")
		if err := savedfile.Update(path, addDinner); err != nil {
			t.Fatalf("savedfile.Update: %v", err)
		}
		got := strings.Join(strings.Fields(content(t, path)), "")
		want := strings.ReplaceAll(example, " ", "")
		if got != want {
			t.Errorf("savedfile.Update: want %s, got %s", want, got)
		}
	})
	t.Run("keeps earlier expenses, their order and the permissions", func(t *testing.T) {
		path := write(t, example)
		lunch := ledger.Expense{Payer: "Ben", Cents: 1, What: `<Fish & "chips">`, For: onePart("Zoë")}
		err := savedfile.Update(path, func(list []ledger.Expense) ([]ledger.Expense, error) {
			return ledger.Append(list, lunch)
		})
		if err != nil {
			t.Fatalf("savedfile.Update: %v", err)
		}
		wantList(t, path, dinner, lunch)
		if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
			t.Errorf("savedfile.Update: want permissions 0600, got %o", info.Mode().Perm())
		}
	})
	t.Run("writes expenses of one part as the earlier version did", func(t *testing.T) {
		path := write(t, earlier)
		err := savedfile.Update(path, func(list []ledger.Expense) ([]ledger.Expense, error) { return list, nil })
		if err != nil || content(t, path) != earlier {
			t.Errorf("savedfile.Update: want %s, got %v, %s", earlier, err, content(t, path))
		}
	})
	t.Run("keeps parts and removed expenses", func(t *testing.T) {
		path := write(t, example)
		flat := ledger.Expense{Payer: "Ana", Cents: 9000, What: "Flat", For: []ledger.Share{{Name: "Ana", Parts: 1}, {Name: "Ben", Parts: 2}}}
		err := savedfile.Update(path, func(list []ledger.Expense) ([]ledger.Expense, error) {
			list, err := ledger.Append(list, flat)
			if err != nil {
				return nil, err
			}
			return ledger.Remove(list, 1)
		})
		if err != nil {
			t.Fatalf("savedfile.Update: %v", err)
		}
		wantList(t, path, ledger.Expense{Removed: true}, flat)
		got := strings.Join(strings.Fields(content(t, path)), "")
		want := `[null,{"payer":"Ana","cents":9000,"what":"Flat","for":["Ana","Ben"],"parts":[1,2]}]`
		if got != want {
			t.Errorf("savedfile.Update: want %s, got %s", want, got)
		}
	})
	t.Run("leaves the file when the change fails", func(t *testing.T) {
		path := write(t, example)
		err := savedfile.Update(path, func([]ledger.Expense) ([]ledger.Expense, error) {
			return nil, errors.New("no")
		})
		if err == nil || content(t, path) != example {
			t.Errorf("savedfile.Update: want an error and the file unchanged, got %v, %s", err, content(t, path))
		}
		if err := savedfile.Update(path, addDinner); err != nil {
			t.Errorf("savedfile.Update after a failed one: want no error, got %v", err)
		}
	})
	t.Run("refuses and leaves a file it can't keep whole", func(t *testing.T) {
		valid := strings.Trim(example, "[]")
		with := func(old, new string) string { return strings.Replace(example, old, new, 1) }
		bad := map[string]string{
			"nothing":             "",
			"not JSON":            "hello",
			"not a list":          valid,
			"null":                "null",
			"cut short":           "[" + valid,
			"text after the list": example + " x",
			"a second list":       example + example,
			"an unknown field":    with(`"payer"`, `"note": "x", "payer"`),
			"a field twice":       with(`"payer"`, `"cents": 1, "payer"`),
			"a field in capitals": with(`"cents"`, `"Cents"`),
			"a missing field":     with(`"what": "Dinner", `, ""),
			"a fraction of cents": with("3000", "30.5"),
			"a negative amount":   with("3000", "-3000"),
			"text as amount":      with("3000", `"3000"`),
			"bytes not text":      with("Dinner", "Din\xff"),
			"fewer parts":         with(`"for"`, `"parts": [1, 2], "for"`),
			"more parts":          with(`"for"`, `"parts": [1, 1, 1, 1], "for"`),
			"an empty parts list": with(`"for"`, `"parts": [], "for"`),
			"zero parts":          with(`"for"`, `"parts": [1, 0, 1], "for"`),
			"a part that is null": with(`"for"`, `"parts": [1, null, 1], "for"`),
		}
		for why, text := range bad {
			path := write(t, text)
			err := savedfile.Update(path, addDinner)
			if err == nil || content(t, path) != text {
				t.Errorf("savedfile.Update on a file with %s: want an error and the file unchanged, got %v, %q", why, err, content(t, path))
			}
		}
	})
	t.Run("refuses while another update runs", func(t *testing.T) {
		path := write(t, example)
		err := savedfile.Update(path, func(list []ledger.Expense) ([]ledger.Expense, error) {
			if err := savedfile.Update(path, addDinner); err == nil || !strings.Contains(err.Error(), ".lock") {
				t.Errorf("savedfile.Update during another: want an error naming the lock file, got %v", err)
			}
			return ledger.Append(list, dinner)
		})
		if err != nil {
			t.Fatalf("savedfile.Update: %v", err)
		}
		wantList(t, path, dinner, dinner)
	})
	t.Run("writes through a link and keeps the link", func(t *testing.T) {
		real := write(t, example)
		link := filepath.Join(t.TempDir(), "expenses.json")
		if err := os.Symlink(real, link); err != nil {
			t.Skip("no links here:", err)
		}
		if err := savedfile.Update(link, addDinner); err != nil {
			t.Fatalf("savedfile.Update: %v", err)
		}
		wantList(t, real, dinner, dinner)
		if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
			t.Error("savedfile.Update: want the link kept, got a plain file")
		}
	})
}
