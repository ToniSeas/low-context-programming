package store_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"expenses/ledger"
	"expenses/store"
)

const saved = `[{"payer": "Ana", "cents": 3000, "what": "Dinner", "for": ["Ana", "Ben", "Cem"]}]`

var dinner = ledger.Expense{Payer: "Ana", Cents: 3000, What: "Dinner", For: []string{"Ana", "Ben", "Cem"}}
var taxi = ledger.Expense{Payer: "Ben", Cents: 900, What: "Taxi & <tip>", For: []string{"Ana"}}

func fileWith(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "expenses.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func numbered(number int, e ledger.Expense) store.Entry {
	return store.Entry{Number: number, Expense: e}
}

func expectLoaded(t *testing.T, path string, want ...store.Entry) {
	t.Helper()
	got, err := store.Load(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("store: Load: expected %v, found %v, %v", want, got, err)
	}
}

func add(t *testing.T, path string, e ledger.Expense) {
	t.Helper()
	if err := store.Add(path, e); err != nil {
		t.Fatalf("store: Add: expected no error, found %v", err)
	}
}

func expectContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Errorf("store: file: expected %q, found %q, %v", want, got, err)
	}
}

func TestReadsTheSavedForm(t *testing.T) {
	expectLoaded(t, fileWith(t, saved), numbered(1, dinner))
}

func TestWritesTheSavedForm(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expenses.json")
	add(t, path, dinner)
	expectContent(t, path, `[{"payer":"Ana","cents":3000,"what":"Dinner","for":["Ana","Ben","Cem"]}]`+"\n")
}

func TestAddsAfterTheEarlierExpenses(t *testing.T) {
	path := fileWith(t, saved)
	add(t, path, taxi)
	expectLoaded(t, path, numbered(1, dinner), numbered(2, taxi))
}

func TestMissingFileHoldsNoExpensesAndIsNotCreated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expenses.json")
	got, err := store.Load(path)
	_, statErr := os.Stat(path)
	if err != nil || len(got) != 0 || !os.IsNotExist(statErr) {
		t.Errorf("store: missing file: expected no expenses and no file, found %v, %v, %v", got, err, statErr)
	}
}

func TestRefusesADamagedFileAndLeavesIt(t *testing.T) {
	for _, content := range []string{
		"", "null", "{}", "[", saved + "x", saved + saved,
		`[{"payer":"Ana","cents":1.5,"what":"x","for":["Ana"]}]`,
		`[{"payer":"Ana","cents":100,"what":"x","for":[]}]`,
		`[{"payer":"Ana","cents":100,"what":"x","for":["Ana"],"note":"keep me"}]`,
		"[{\"payer\":\"Jos\xe9\",\"cents\":100,\"what\":\"x\",\"for\":[\"Ana\"]}]",
	} {
		path := fileWith(t, content)
		if _, err := store.Load(path); err == nil {
			t.Errorf("store: Load of %q: expected an error, found none", content)
		}
		if store.Add(path, taxi) == nil {
			t.Errorf("store: Add to %q: expected an error, found none", content)
		}
		expectContent(t, path, content)
	}
}

func TestRefusesToAddWhileAnotherAddHoldsTheLock(t *testing.T) {
	path := fileWith(t, saved)
	if err := os.WriteFile(path+".lock", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if store.Add(path, taxi) == nil {
		t.Errorf("store: Add with a lock: expected an error, found none")
	}
	expectContent(t, path, saved)
}

func TestLeavesNoOtherFilesBehind(t *testing.T) {
	path := fileWith(t, saved)
	add(t, path, taxi)
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Errorf("store: folder after Add: expected only expenses.json, found %v, %v", entries, err)
	}
}

func TestKeepsTheFilePermissions(t *testing.T) {
	path := fileWith(t, saved)
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	add(t, path, taxi)
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("store: permissions: expected 600, found %v, %v", info, err)
	}
}

func TestWritesThroughASymbolicLink(t *testing.T) {
	target := fileWith(t, saved)
	link := filepath.Join(t.TempDir(), "expenses.json")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no symbolic links here:", err)
	}
	add(t, link, taxi)
	expectLoaded(t, target, numbered(1, dinner), numbered(2, taxi))
}

func remove(t *testing.T, path string, number int) {
	t.Helper()
	if err := store.Remove(path, number); err != nil {
		t.Fatalf("store: Remove: expected no error, found %v", err)
	}
}

func TestReadsNamesWithColonsFromEarlierVersionsAsNames(t *testing.T) {
	path := fileWith(t, `[{"payer":"Ana","cents":100,"what":"x","for":["Ben:2"]}]`+"\n")
	expectLoaded(t, path, numbered(1, ledger.Expense{Payer: "Ana", Cents: 100, What: "x", For: []string{"Ben:2"}}))
}

func TestKeepsTheParts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expenses.json")
	flat := ledger.Expense{Payer: "Ana", Cents: 9000, What: "Flat", For: []string{"Ana", "Ben"}, Parts: []int64{1, 2}}
	add(t, path, flat)
	expectContent(t, path, `[{"payer":"Ana","cents":9000,"what":"Flat","for":["Ana","Ben"],"parts":[1,2]}]`+"\n")
	expectLoaded(t, path, numbered(1, flat))
}

func TestKeepsARemovedExpenseMarkedInTheFile(t *testing.T) {
	path := fileWith(t, saved)
	remove(t, path, 1)
	expectContent(t, path, `[{"payer":"Ana","cents":3000,"what":"Dinner","for":["Ana","Ben","Cem"],"removed":true}]`+"\n")
	expectLoaded(t, path)
}

func TestNeverUsesARemovedNumberAgain(t *testing.T) {
	path := fileWith(t, saved)
	add(t, path, taxi)
	remove(t, path, 2)
	add(t, path, dinner)
	expectLoaded(t, path, numbered(1, dinner), numbered(3, dinner))
}

func TestRefusesToRemoveWhatIsNotThere(t *testing.T) {
	path := fileWith(t, saved)
	add(t, path, taxi)
	remove(t, path, 1)
	before, _ := os.ReadFile(path)
	for _, number := range []int{-1, 0, 1, 3} {
		if store.Remove(path, number) == nil {
			t.Errorf("store: Remove %d: expected an error, found none", number)
		}
		expectContent(t, path, string(before))
	}
}

func TestRemovingWithoutAFileCreatesNone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expenses.json")
	err := store.Remove(path, 1)
	if _, statErr := os.Stat(path); err == nil || !os.IsNotExist(statErr) {
		t.Errorf("store: Remove without a file: expected an error and no file, found %v, %v", err, statErr)
	}
}
