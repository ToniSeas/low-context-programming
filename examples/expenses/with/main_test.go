package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var program string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "expenses")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(dir, "expenses")
	if out, err := exec.Command("go", "build", "-o", program, ".").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func start(dir string, name string, args ...string) (stdout, stderr string, code int) {
	var out, errOut bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, &out, &errOut
	var exit *exec.ExitError
	if err := cmd.Run(); errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		panic(err)
	}
	return out.String(), errOut.String(), code
}

func expectOutput(t *testing.T, dir, want string, args ...string) {
	t.Helper()
	out, errOut, code := start(dir, program, args...)
	if out != want || errOut != "" || code != 0 {
		t.Errorf("expenses %q: expected %q and code 0, found %q, code %d, stderr %q", args, want, out, code, errOut)
	}
}

func dinnerAndTaxi(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	expectOutput(t, dir, "", "add", "Ana", "30.00", "Dinner", "Ana", "Ben", "Cem")
	expectOutput(t, dir, "", "add", "Ben", "10", "Taxi home", "Ben", "Cem")
	return dir
}

func TestListWritesEachExpenseInTheOrderAdded(t *testing.T) {
	expectOutput(t, dinnerAndTaxi(t),
		"1. Ana paid €30.00 for Dinner (Ana, Ben, Cem)\n2. Ben paid €10.00 for Taxi home (Ben, Cem)\n", "list")
}

func TestBalanceWritesEachPersonWithASign(t *testing.T) {
	dir := dinnerAndTaxi(t)
	expectOutput(t, dir, "", "add", "Dee", "1", "Gum", "Dee")
	expectOutput(t, dir, "Ana +€20.00\nBen -€5.00\nCem -€15.00\nDee €0.00\n", "balance")
}

func TestListAndBalanceWriteNothingBeforeTheFirstExpense(t *testing.T) {
	dir := t.TempDir()
	expectOutput(t, dir, "", "list")
	expectOutput(t, dir, "", "balance")
}

func expectFailure(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	path := filepath.Join(dir, "expenses.json")
	before, _ := os.ReadFile(path)
	out, errOut, code := start(dir, name, args...)
	if code != 1 || out != "" || !strings.HasPrefix(errOut, "expenses: ") {
		t.Errorf("%q: expected code 1 and a message on stderr, found code %d, stdout %q, stderr %q", args, code, out, errOut)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Errorf("%q: expected the file unchanged, found %q", args, after)
	}
}

func TestWrongInputFailsAndLeavesTheFile(t *testing.T) {
	dir := dinnerAndTaxi(t)
	for _, args := range [][]string{
		{},
		{"remove"},
		{"list", "Ana"},
		{"balance", "Ana"},
		{"settle", "Ana"},
		{"add", "Ana", "30.00", "Dinner"},
		{"add", "Ana", "thirty", "Dinner", "Ben"},
		{"add", "Ana", "30.00", "Dinner", "Ben", "Ben"},
	} {
		expectFailure(t, dir, program, args...)
	}
}

func TestADamagedFileFails(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "expenses.json"), []byte("oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	expectFailure(t, dir, program, "list")
}

func TestASaveThatCannotFinishFailsAndLeavesTheFile(t *testing.T) {
	dir := t.TempDir()
	expectOutput(t, dir, "", "add", "Ana", "1", strings.Repeat("long ", 1000)+"end", "Ana")
	// The shell limits the size of files the program may write, as a full disk would.
	expectFailure(t, dir, "sh", "-c", `ulimit -f 1; exec "$0" add Ana 1 Tea Ana`, program)
	if left, _ := filepath.Glob(filepath.Join(dir, "*")); len(left) != 1 {
		t.Errorf("expected only expenses.json, found %v", left)
	}
}

func TestPersonsTakeTheirPartsOfAnExpense(t *testing.T) {
	dir := t.TempDir()
	expectOutput(t, dir, "", "add", "Ana", "90.00", "Flat", "Ana", "Ben:2")
	expectOutput(t, dir, "1. Ana paid €90.00 for Flat (Ana, Ben:2)\n", "list")
	expectOutput(t, dir, "Ana +€60.00\nBen -€60.00\n", "balance")
}

func TestOnePartIsNotWritten(t *testing.T) {
	dir := t.TempDir()
	expectOutput(t, dir, "", "add", "Ana", "1", "Tea", "Ana:1", "Ben")
	expectOutput(t, dir, "1. Ana paid €1.00 for Tea (Ana, Ben)\n", "list")
}

func TestPartsFollowTheLastColonSoANameCanHaveOne(t *testing.T) {
	dir := t.TempDir()
	expectOutput(t, dir, "", "add", "Ana", "3", "Tea", "Dr:Who:2", "Ben")
	expectOutput(t, dir, "Ana +€3.00\nBen -€1.00\nDr:Who -€2.00\n", "balance")
}

func TestRemoveTakesOneExpenseOutAndTheOthersKeepTheirNumbers(t *testing.T) {
	dir := dinnerAndTaxi(t)
	expectOutput(t, dir, "", "add", "Dee", "1", "Gum", "Dee")
	expectOutput(t, dir, "", "remove", "2")
	expectOutput(t, dir, "1. Ana paid €30.00 for Dinner (Ana, Ben, Cem)\n3. Dee paid €1.00 for Gum (Dee)\n", "list")
	expectOutput(t, dir, "Ana +€20.00\nBen -€10.00\nCem -€10.00\nDee €0.00\n", "balance")
}

func TestARemovedNumberIsNotUsedAgain(t *testing.T) {
	dir := dinnerAndTaxi(t)
	expectOutput(t, dir, "", "remove", "2")
	expectOutput(t, dir, "", "remove", "1")
	expectOutput(t, dir, "", "list")
	expectOutput(t, dir, "", "balance")
	expectOutput(t, dir, "", "add", "Ana", "1", "Tea", "Ana")
	expectOutput(t, dir, "3. Ana paid €1.00 for Tea (Ana)\n", "list")
}

func TestWrongPartsAndNumbersFailAndLeaveTheFile(t *testing.T) {
	dir := dinnerAndTaxi(t)
	expectOutput(t, dir, "", "remove", "2")
	for _, person := range []string{"Ben:0", "Ben:", "Ben:-1", "Ben:+2", "Ben:1.5", "Ben:two", "Ben:1000001", ":2", "Ana:2"} {
		expectFailure(t, dir, program, "add", "Ana", "1", "Tea", "Ana", person)
	}
	for _, number := range []string{"0", "2", "3", "-1", "x", "1.0", ""} {
		expectFailure(t, dir, program, "remove", number)
	}
	expectFailure(t, dir, program, "remove", "1", "1")
}

func TestRemoveBeforeTheFirstExpenseCreatesNoFile(t *testing.T) {
	dir := t.TempDir()
	expectFailure(t, dir, program, "remove", "1")
	if left, _ := filepath.Glob(filepath.Join(dir, "*")); len(left) != 0 {
		t.Errorf("expected no files, found %v", left)
	}
}

// As version 1 saved it, when "Ben:2" was only a name.
const savedByVersion1 = `[
  {
    "payer": "Ana",
    "cents": 3000,
    "what": "Dinner",
    "for": [
      "Ana",
      "Ben",
      "Cem"
    ]
  },
  {
    "payer": "Ben",
    "cents": 101,
    "what": "Gum",
    "for": [
      "Ben:2",
      "Cem"
    ]
  }
]
`

func TestExpensesSavedByVersion1KeepWorking(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "expenses.json"), []byte(savedByVersion1), 0o644); err != nil {
		t.Fatal(err)
	}
	expectOutput(t, dir, "Ana +€20.00\nBen -€8.99\nBen:2 -€0.51\nCem -€10.50\n", "balance")
	expectOutput(t, dir, "", "add", "Ana", "1", "Tea", "Ana")
	expectOutput(t, dir, "", "remove", "1")
	expectOutput(t, dir, "2. Ben paid €1.01 for Gum (Ben:2, Cem)\n3. Ana paid €1.00 for Tea (Ana)\n", "list")
}

// As the version before saved it, which gave the left cent to Ana, named first.
const savedWithALeftCent = `[
  {
    "payer": "Ben",
    "cents": 100,
    "what": "Gum",
    "for": [
      "Ana",
      "Ben",
      "Cem"
    ]
  }
]
`

func TestThePayerTakesTheLeftCentOfAnExpenseSavedBefore(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "expenses.json"), []byte(savedWithALeftCent), 0o644); err != nil {
		t.Fatal(err)
	}
	expectOutput(t, dir, "Ana -€0.33\nBen +€0.66\nCem -€0.33\n", "balance")
}

func TestSettleWritesWhoPaysWhomAndLeavesTheFile(t *testing.T) {
	dir := dinnerAndTaxi(t)
	path := filepath.Join(dir, "expenses.json")
	before, _ := os.ReadFile(path)
	expectOutput(t, dir, "Cem pays Ana €15.00\nBen pays Ana €5.00\n", "settle")
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Errorf("expenses settle: expected the file unchanged, found %q", after)
	}
}

func TestSettleSaysWhenEverybodyIsEven(t *testing.T) {
	dir := t.TempDir()
	expectOutput(t, dir, "Everybody is even\n", "settle")
	if left, _ := filepath.Glob(filepath.Join(dir, "*")); len(left) != 0 {
		t.Errorf("expenses settle: expected no files, found %v", left)
	}
	expectOutput(t, dir, "", "add", "Ana", "5", "Taxi", "Ana")
	expectOutput(t, dir, "Everybody is even\n", "settle")
}
