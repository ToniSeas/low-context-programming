package commands_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"expenses/commands"
)

func run(args ...string) (code int, stdout, stderr string) {
	var out, errs strings.Builder
	code = commands.Run(args, &out, &errs)
	return code, out.String(), errs.String()
}

func succeed(t *testing.T, want string, args ...string) {
	t.Helper()
	code, out, errs := run(args...)
	if code != 0 || out != want || errs != "" {
		t.Errorf("commands.Run(%q): want code 0 and %q, got code %d, %q, stderr %q", args, want, code, out, errs)
	}
}

func add(t *testing.T, args ...string) {
	t.Helper()
	succeed(t, "", append([]string{"add"}, args...)...)
}

type full struct{}

func (full) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestRun(t *testing.T) {
	t.Run("writes who pays whom to get even", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "30.00", "Dinner", "Ana", "Ben", "Cem")
		succeed(t, "Ben pays Ana €10.00\nCem pays Ana €10.00\n", "settle")
	})
	t.Run("writes that everybody is even", func(t *testing.T) {
		t.Chdir(t.TempDir())
		succeed(t, "Everybody is even\n", "settle")
		add(t, "Ana", "1", "a", "Ana")
		succeed(t, "Everybody is even\n", "settle")
	})
	t.Run("settles without changing or creating the file", func(t *testing.T) {
		t.Chdir(t.TempDir())
		run("settle")
		if _, err := os.Stat("expenses.json"); err == nil {
			t.Error("commands.Run(settle) without a file: want no file, got one")
		}
		add(t, "Ana", "1", "a", "Ben")
		before, _ := os.ReadFile("expenses.json")
		run("settle")
		if after, _ := os.ReadFile("expenses.json"); string(after) != string(before) {
			t.Errorf("commands.Run(settle): want the file %s, got %s", before, after)
		}
	})
	t.Run("lists expenses in the order they were added", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "30.00", "Dinner", "Ana", "Ben", "Cem")
		add(t, "Ben", "5", "Taxi", "Ana")
		succeed(t, "1. Ana paid €30.00 for Dinner (Ana, Ben, Cem)\n2. Ben paid €5.00 for Taxi (Ana)\n", "list")
	})
	t.Run("writes the balance of each person", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "30.00", "Dinner", "Ana", "Ben", "Cem")
		succeed(t, "Ana +€20.00\nBen -€10.00\nCem -€10.00\n", "balance")
		add(t, "Cem", "10.00", "Taxi", "Ana")
		succeed(t, "Ana +€10.00\nBen -€10.00\nCem €0.00\n", "balance")
	})
	t.Run("shares by the parts each person takes", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "90.00", "Flat", "Ana", "Ben:2")
		succeed(t, "1. Ana paid €90.00 for Flat (Ana, Ben:2)\n", "list")
		succeed(t, "Ana +€60.00\nBen -€60.00\n", "balance")
	})
	t.Run("lists one part as the name alone", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "1", "a", "Ben:1")
		succeed(t, "1. Ana paid €1.00 for a (Ben)\n", "list")
	})
	t.Run("takes the parts after the last colon", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "3", "a", "Room:2:2", "Ben")
		succeed(t, "Ana +€3.00\nBen -€1.00\nRoom:2 -€2.00\n", "balance")
	})
	t.Run("removes an expense and keeps the numbers of the others", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "1", "a", "Ben")
		add(t, "Ana", "2", "b", "Cem")
		add(t, "Ana", "3", "c", "Ben")
		succeed(t, "", "remove", "2")
		succeed(t, "1. Ana paid €1.00 for a (Ben)\n3. Ana paid €3.00 for c (Ben)\n", "list")
		succeed(t, "Ana +€4.00\nBen -€4.00\n", "balance")
	})
	t.Run("does not use a removed number again", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "1", "a", "Ben")
		succeed(t, "", "remove", "1")
		succeed(t, "", "list")
		succeed(t, "", "balance")
		add(t, "Ana", "2", "b", "Ben")
		succeed(t, "2. Ana paid €2.00 for b (Ben)\n", "list")
	})
	t.Run("gives the leftover cents of a saved expense to the payer who shares it", func(t *testing.T) {
		t.Chdir(t.TempDir())
		// Written by the version before the payer took the leftover cents.
		saved := `[{"payer": "Cem", "cents": 101, "what": "Taxi", "for": ["Ana", "Ben", "Cem"]}]`
		if err := os.WriteFile("expenses.json", []byte(saved), 0o600); err != nil {
			t.Fatal(err)
		}
		succeed(t, "Ana -€0.33\nBen -€0.33\nCem +€0.66\n", "balance")
		succeed(t, "Ana pays Cem €0.33\nBen pays Cem €0.33\n", "settle")
	})
	t.Run("writes the euro sign in what is wrong with an amount", func(t *testing.T) {
		t.Chdir(t.TempDir())
		for amount, want := range map[string]string{"0": "more than €0.00", "99999999999999999999": "€99999999999999999999"} {
			if _, _, errs := run("add", "Ana", amount, "a", "Ben"); !strings.Contains(errs, want) {
				t.Errorf("commands.Run(add %s): want %q in the message of money or ledger, got %q", amount, want, errs)
			}
		}
	})
	t.Run("refuses to remove an expense twice", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "1", "a", "Ben")
		succeed(t, "", "remove", "1")
		if code, _, errs := run("remove", "1"); code != 1 || errs == "" {
			t.Errorf("commands.Run(remove 1) again: want code 1 and a message, got %d, %q", code, errs)
		}
	})
	t.Run("creates no file when there is nothing to remove", func(t *testing.T) {
		t.Chdir(t.TempDir())
		code, _, _ := run("remove", "1")
		if _, err := os.Stat("expenses.json"); code != 1 || err == nil {
			t.Errorf("commands.Run(remove 1) without a file: want code 1 and no file, got %d, %v", code, err)
		}
	})
	t.Run("writes nothing when there are no expenses", func(t *testing.T) {
		t.Chdir(t.TempDir())
		succeed(t, "", "list")
		succeed(t, "", "balance")
	})
	t.Run("says what is wrong and leaves the file", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "1", "a", "Ben")
		before, _ := os.ReadFile("expenses.json")
		for _, args := range [][]string{
			{}, {"remove"}, {"add"}, {"add", "Ana", "1", "a"}, {"list", "x"}, {"balance", "x"}, {"settle", "x"},
			{"add", "Ana", "abc", "a", "Ben"}, {"add", "Ana", "0", "a", "Ben"}, {"add", "Ana", "1", "a", "Ben", "Ben"},
			{"remove", "0"}, {"remove", "2"}, {"remove", "-1"}, {"remove", "x"}, {"remove", "1", "1"},
			{"add", "Ana", "1", "a", "Ben", "Ben:2"}, {"add", "Ana", "1", "a", "Ben:0"}, {"add", "Ana", "1", "a", "Ben:"},
			{"add", "Ana", "1", "a", "Ben:x"}, {"add", "Ana", "1", "a", "Ben:-1"}, {"add", "Ana", "1", "a", "Ben:+2"},
			{"add", "Ana", "1", "a", "Ben:1.5"}, {"add", "Ana", "1", "a", "Ben: 2"}, {"add", "Ana", "1", "a", ":2"},
			{"add", "Ana", "1", "a", "Ben:99999999999999999999"}, {"add", "Ana", "1", "a", "Ben::2"},
		} {
			code, out, errs := run(args...)
			after, _ := os.ReadFile("expenses.json")
			if code != 1 || out != "" || errs == "" || string(after) != string(before) {
				t.Errorf("commands.Run(%q): want code 1, a message on stderr and the file unchanged, got code %d, stdout %q, stderr %q, file %s", args, code, out, errs, after)
			}
		}
	})
	t.Run("fails when its output can't be written", func(t *testing.T) {
		t.Chdir(t.TempDir())
		add(t, "Ana", "1", "a", "Ben")
		for _, command := range []string{"list", "balance", "settle"} {
			var errs strings.Builder
			if code := commands.Run([]string{command}, full{}, &errs); code != 1 || errs.Len() == 0 {
				t.Errorf("commands.Run(%s) to a full disk: want code 1 and a message, got %d, %q", command, code, errs.String())
			}
		}
	})
}
