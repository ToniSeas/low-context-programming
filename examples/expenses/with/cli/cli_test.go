package cli_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"expenses/cli"
)

func run(args ...string) (code int, stdout, stderr string) {
	var out, errOut strings.Builder
	code = cli.Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func expectOutput(t *testing.T, want string, args ...string) {
	t.Helper()
	code, out, errOut := run(args...)
	if code != 0 || out != want || errOut != "" {
		t.Errorf("cli: %q: expected code 0 and %q, found code %d, %q, stderr %q", args, want, code, out, errOut)
	}
}

func TestListsExpensesInTheOrderAdded(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "", "add", "Ana", "30.00", "Dinner", "Ana", "Ben", "Cem")
	expectOutput(t, "", "add", "Ben", "5", "Taxi home", "Cem")
	expectOutput(t, "1. Ana paid €30.00 for Dinner (Ana, Ben, Cem)\n2. Ben paid €5.00 for Taxi home (Cem)\n", "list")
}

func TestShowsSignedBalances(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "", "add", "Ana", "30.00", "Dinner", "Ana", "Ben", "Cem")
	expectOutput(t, "", "add", "Cem", "10.00", "Taxi", "Ana")
	expectOutput(t, "Ana +€10.00\nBen -€10.00\nCem €0.00\n", "balance")
}

func TestPrintsNothingWithoutExpenses(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "", "list")
	expectOutput(t, "", "balance")
}

func TestReportsAWrongCommandAndLeavesTheFile(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "", "add", "Ana", "1", "Tea", "Ana")
	before, _ := os.ReadFile("expenses.json")
	for _, args := range [][]string{
		{}, {"remove"}, {"list", "all"}, {"balance", "Ana"}, {"settle", "Ana"},
		{"add"}, {"add", "Ana", "1", "Tea"},
		{"add", "Ana", "ten", "Tea", "Ana"},
		{"add", "Ana", "1", "Tea", "Ben", "Ben"},
	} {
		code, out, errOut := run(args...)
		after, _ := os.ReadFile("expenses.json")
		if code != 1 || out != "" || errOut == "" || string(after) != string(before) {
			t.Errorf("cli: %q: expected code 1, a message on stderr and the same file, found code %d, %q, %q, file %q",
				args, code, out, errOut, after)
		}
	}
}

func TestReportsADamagedFile(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("expenses.json", []byte("oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"list"}, {"balance"}, {"settle"}} {
		code, out, errOut := run(args...)
		if code != 1 || out != "" || !strings.Contains(errOut, "expenses.json") {
			t.Errorf("cli: %q: expected code 1 and a message naming the file, found code %d, %q, %q", args, code, out, errOut)
		}
	}
}

func TestSaysWhoPaysWhomAndLeavesTheFile(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "", "add", "Ana", "30.00", "Dinner", "Ana", "Ben", "Cem")
	before, _ := os.ReadFile("expenses.json")
	expectOutput(t, "Ben pays Ana €10.00\nCem pays Ana €10.00\n", "settle")
	if after, _ := os.ReadFile("expenses.json"); string(after) != string(before) {
		t.Errorf("cli: settle: expected the file %q, found %q", before, after)
	}
}

func TestSaysThatEverybodyIsEven(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "Everybody is even\n", "settle")
	if _, err := os.Stat("expenses.json"); !os.IsNotExist(err) {
		t.Errorf("cli: settle without a file: expected no file, found %v", err)
	}
	expectOutput(t, "", "add", "Ana", "1", "Tea", "Ana")
	expectOutput(t, "Everybody is even\n", "settle")
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestReportsOutputThatCannotBeWritten(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "", "add", "Ana", "1", "Tea", "Ana")
	var errOut strings.Builder
	if code := cli.Run([]string{"list"}, brokenWriter{}, &errOut); code != 1 || errOut.Len() == 0 {
		t.Errorf("cli: list to a broken output: expected code 1 and a message, found code %d, %q", code, errOut.String())
	}
}

func TestSharesAndListsByParts(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "", "add", "Ana", "90.00", "Flat", "Ana:1", "Ben:2")
	expectOutput(t, "1. Ana paid €90.00 for Flat (Ana, Ben:2)\n", "list")
	expectOutput(t, "Ana +€60.00\nBen -€60.00\n", "balance")
}

func TestTakesThePartsAfterTheLastColon(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "", "add", "Ana", "3", "Tea", "team:red:2", "team:blue:1")
	expectOutput(t, "1. Ana paid €3.00 for Tea (team:red:2, team:blue)\n", "list")
}

func TestRejectsPartsThatAreNotAWholeNumberFromOne(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, person := range []string{"Ben:", "Ben:0", "Ben:-1", "Ben:+2", "Ben:1.5", "Ben:two", ":2", "Ben:1000001", "Ben:99999999999999999999"} {
		code, out, errOut := run("add", "Ana", "1", "Tea", person)
		_, err := os.Stat("expenses.json")
		if code != 1 || out != "" || errOut == "" || !os.IsNotExist(err) {
			t.Errorf("cli: add for %q: expected code 1, a message and no file, found code %d, %q, %q, %v", person, code, out, errOut, err)
		}
	}
}

func TestRemovesAnExpenseByItsNumber(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "", "add", "Ana", "1", "Tea", "Ben")
	expectOutput(t, "", "add", "Cem", "2", "Taxi", "Dia")
	expectOutput(t, "", "add", "Ana", "3", "Cake", "Ben")
	expectOutput(t, "", "remove", "2")
	expectOutput(t, "1. Ana paid €1.00 for Tea (Ben)\n3. Ana paid €3.00 for Cake (Ben)\n", "list")
	expectOutput(t, "Ana +€4.00\nBen -€4.00\n", "balance")
}

func TestReportsANumberThatCannotBeRemoved(t *testing.T) {
	t.Chdir(t.TempDir())
	expectOutput(t, "", "add", "Ana", "1", "Tea", "Ana")
	before, _ := os.ReadFile("expenses.json")
	for _, number := range []string{"0", "2", "-1", "one", "1.5", ""} {
		code, out, errOut := run("remove", number)
		after, _ := os.ReadFile("expenses.json")
		if code != 1 || out != "" || errOut == "" || string(after) != string(before) {
			t.Errorf("cli: remove %q: expected code 1, a message and the same file, found code %d, %q, %q, file %q",
				number, code, out, errOut, after)
		}
	}
}

func TestSharesExpensesSavedEarlierWithTheLeftoverCentsForThePayer(t *testing.T) {
	t.Chdir(t.TempDir())
	saved := `[{"payer":"Cem","cents":1001,"what":"Dinner","for":["Ana","Ben","Cem"]}]` + "\n"
	if err := os.WriteFile("expenses.json", []byte(saved), 0o644); err != nil {
		t.Fatal(err)
	}
	expectOutput(t, "Ana -€3.33\nBen -€3.33\nCem +€6.66\n", "balance")
}
