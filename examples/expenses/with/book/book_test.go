package book

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"expenses/expense"
)

var dinner = expense.Expense{Payer: "Ana", Cents: 3000, What: "Dinner", For: equally("Ana", "Ben", "Cem")}

const saved = `[{"payer": "Ana", "cents": 3000, "what": "Dinner", "for": ["Ana", "Ben", "Cem"]}]`

func equally(names ...string) []expense.Share {
	var shares []expense.Share
	for _, name := range names {
		shares = append(shares, expense.Share{Name: name, Parts: 1})
	}
	return shares
}

func fileWith(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "expenses.json")
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
	return path
}

func expectList(t *testing.T, path string, want ...Entry) {
	t.Helper()
	got, err := Load(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("book.Load: expected %v, found %v, error %v", want, got, err)
	}
}

func TestLoadReadsTheSavedFormat(t *testing.T) {
	expectList(t, fileWith(t, saved), Entry{1, dinner})
}

func TestLoadWithoutAFileGivesNoExpensesAndCreatesNone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expenses.json")
	if got, err := Load(path); err != nil || len(got) != 0 {
		t.Errorf("book.Load: expected nothing, found %v, error %v", got, err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("book.Load: expected no file, found one")
	}
}

func TestAddKeepsTheOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expenses.json")
	taxi := expense.Expense{Payer: "Ben", Cents: 5, What: "Taxi & tip", For: equally("Ana")}
	for _, e := range []expense.Expense{dinner, taxi} {
		if err := Add(path, e); err != nil {
			t.Fatalf("book.Add: %v", err)
		}
	}
	expectList(t, path, Entry{1, dinner}, Entry{2, taxi})
}

func TestAFileThatCannotBeReadWholeIsAnErrorAndStays(t *testing.T) {
	for name, content := range map[string]string{
		"empty":           "",
		"not JSON":        "hello",
		"cut off":         saved[:20],
		"text after":      saved + " x",
		"not a list":      `{}`,
		"unknown field":   `[{"payer":"Ana","cents":1,"what":"x","for":["Ana"],"date":"May"}]`,
		"wrong expense":   `[{"payer":"Ana","cents":1,"what":"x","for":[]}]`,
		"cents as text":   `[{"payer":"Ana","cents":"1","what":"x","for":["Ana"]}]`,
		"not valid UTF-8": "[{\"payer\":\"Jos\xe9\",\"cents\":1,\"what\":\"x\",\"for\":[\"Ana\"]}]",
		"too few parts":   `[{"payer":"Ana","cents":1,"what":"x","for":["Ana","Ben"],"parts":[1]}]`,
		"too many parts":  `[{"payer":"Ana","cents":1,"what":"x","for":["Ana"],"parts":[1,2]}]`,
		"no parts at all": `[{"payer":"Ana","cents":1,"what":"x","for":["Ana"],"parts":[0]}]`,
	} {
		path := fileWith(t, content)
		if _, err := Load(path); err == nil {
			t.Errorf("book.Load, %s: expected an error, found none", name)
		}
		if err := Add(path, dinner); err == nil {
			t.Errorf("book.Add, %s: expected an error, found none", name)
		}
		if err := Remove(path, 1); err == nil {
			t.Errorf("book.Remove, %s: expected an error, found none", name)
		}
		if found, _ := os.ReadFile(path); string(found) != content {
			t.Errorf("book, %s: expected the file unchanged, found %q", name, found)
		}
	}
}

func TestAddKeepsThePartsAndWhatWasRemoved(t *testing.T) {
	path := fileWith(t, saved)
	flat := expense.Expense{Payer: "Ana", Cents: 9000, What: "Flat",
		For: []expense.Share{{Name: "Ana", Parts: 1}, {Name: "Ben", Parts: 2}}}
	if err := errors.Join(Add(path, flat), Remove(path, 1), Add(path, dinner)); err != nil {
		t.Fatalf("book: %v", err)
	}
	expectList(t, path, Entry{2, flat}, Entry{3, dinner})
}

func TestRemovesAndAddsAtTheSameTimeAreAllSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expenses.json")
	for range 10 {
		if err := Add(path, dinner); err != nil {
			t.Fatal(err)
		}
	}
	var wait sync.WaitGroup
	for i := range 10 {
		wait.Go(func() {
			if err := errors.Join(Remove(path, i+1), Add(path, dinner)); err != nil {
				t.Errorf("book: %v", err)
			}
		})
	}
	wait.Wait()
	if got, _ := Load(path); len(got) != 10 || got[0].Number != 11 {
		t.Errorf("book.Load: expected numbers 11 to 20, found %v", got)
	}
}

func TestAddsAtTheSameTimeAreAllSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expenses.json")
	var wait sync.WaitGroup
	for range 20 {
		wait.Go(func() {
			if err := Add(path, dinner); err != nil {
				t.Errorf("book.Add: %v", err)
			}
		})
	}
	wait.Wait()
	if got, _ := Load(path); len(got) != 20 {
		t.Errorf("book.Add: expected 20 expenses, found %d", len(got))
	}
}

func TestAddGivesUpWhenTheLockStays(t *testing.T) {
	path := fileWith(t, saved)
	if err := os.WriteFile(path+".lock", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if Add(path, dinner) == nil {
		t.Error("book.Add: expected an error, found none")
	}
	if found, _ := os.ReadFile(path); string(found) != saved {
		t.Errorf("book.Add: expected the file unchanged, found %q", found)
	}
}

func TestAddKeepsThePermissionsOfTheFile(t *testing.T) {
	path := fileWith(t, saved)
	if err := Add(path, dinner); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o640 {
		t.Errorf("book.Add: expected permissions 0640, found %o", info.Mode().Perm())
	}
}

func TestAddWritesThroughALink(t *testing.T) {
	target := fileWith(t, saved)
	link := filepath.Join(t.TempDir(), "expenses.json")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no links here:", err)
	}
	if err := Add(link, dinner); err != nil {
		t.Fatal(err)
	}
	expectList(t, target, Entry{1, dinner}, Entry{2, dinner})
}
