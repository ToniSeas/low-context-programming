package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func output(t *testing.T, path string, args ...string) string {
	t.Helper()
	var out strings.Builder
	if err := run(args, path, &out); err != nil {
		t.Fatalf("%q: %v", args, err)
	}
	return out.String()
}

func TestAddListBalance(t *testing.T) {
	path := filepath.Join(t.TempDir(), fileName)
	output(t, path, "add", "Ana", "30.00", "Dinner", "Ana", "Ben", "Cem")

	if got, want := output(t, path, "list"), "1. Ana paid €30.00 for Dinner (Ana, Ben, Cem)\n"; got != want {
		t.Errorf("list = %q, want %q", got, want)
	}
	if got, want := output(t, path, "balance"), "Ana +€20.00\nBen -€10.00\nCem -€10.00\n"; got != want {
		t.Errorf("balance = %q, want %q", got, want)
	}
}

func TestLeftoverCentsAndOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), fileName)
	output(t, path, "add", "dee", "0.05", "Gum", "Cem", "ben", "Ana")

	if got, want := output(t, path, "balance"), "Ana -€0.01\nben -€0.02\nCem -€0.02\ndee +€0.05\n"; got != want {
		t.Errorf("balance = %q, want %q", got, want)
	}
}

func TestZeroBalance(t *testing.T) {
	path := filepath.Join(t.TempDir(), fileName)
	output(t, path, "add", "Cem", "1", "Tea", "Cem")

	if got, want := output(t, path, "balance"), "Cem €0.00\n"; got != want {
		t.Errorf("balance = %q, want %q", got, want)
	}
}

func TestParts(t *testing.T) {
	path := filepath.Join(t.TempDir(), fileName)
	output(t, path, "add", "Ana", "90.00", "Flat", "Ana", "Ben:2")

	if got, want := output(t, path, "list"), "1. Ana paid €90.00 for Flat (Ana, Ben:2)\n"; got != want {
		t.Errorf("list = %q, want %q", got, want)
	}
	if got, want := output(t, path, "balance"), "Ana +€60.00\nBen -€60.00\n"; got != want {
		t.Errorf("balance = %q, want %q", got, want)
	}
}

func TestShares(t *testing.T) {
	const most = 1<<63 - 1
	for _, tt := range []struct {
		e    Expense
		want []int64
	}{
		{Expense{Cents: 101, For: []string{"a", "b"}, Parts: []int64{1, 2}}, []int64{34, 67}},
		// The payer takes all the cents left over, wherever they are named.
		{Expense{Payer: "c", Cents: 101, For: []string{"a", "b", "c"}}, []int64{33, 33, 35}},
		{Expense{Payer: "b", Cents: 101, For: []string{"a", "b"}, Parts: []int64{1, 2}}, []int64{33, 68}},
		// A payer who does not share leaves them to the first persons named.
		{Expense{Payer: "d", Cents: 101, For: []string{"a", "b", "c"}}, []int64{34, 34, 33}},
		{Expense{Cents: 1, For: []string{"a", "b"}, Parts: []int64{1, 9}}, []int64{1, 0}},
		{Expense{Cents: most, For: []string{"a"}, Parts: []int64{most}}, []int64{most}},
		{Expense{Cents: most, For: []string{"a", "b"}, Parts: []int64{2, 2}}, []int64{most/2 + 1, most / 2}},
	} {
		if got := tt.e.shares(); !slices.Equal(got, tt.want) {
			t.Errorf("shares of %+v = %v, want %v", tt.e, got, tt.want)
		}
	}
}

func TestRemoveKeepsNumbers(t *testing.T) {
	path := filepath.Join(t.TempDir(), fileName)
	// As saved before there were parts and removal.
	old := `[{"payer":"Ana","cents":100,"what":"One","for":["Ben:2"]},
		{"payer":"Ben","cents":200,"what":"Two","for":["Ana"]}]`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	output(t, path, "remove", "2")
	output(t, path, "add", "Cem", "3", "Three", "Cem")

	want := "1. Ana paid €1.00 for One (Ben:2)\n3. Cem paid €3.00 for Three (Cem)\n"
	if got := output(t, path, "list"); got != want {
		t.Errorf("list = %q, want %q", got, want)
	}
	if got, want := output(t, path, "balance"), "Ana +€1.00\nBen:2 -€1.00\nCem €0.00\n"; got != want {
		t.Errorf("balance = %q, want %q", got, want)
	}

	// The last number is not used again either.
	output(t, path, "remove", "3")
	output(t, path, "add", "Dee", "4", "Four", "Dee")
	want = "1. Ana paid €1.00 for One (Ben:2)\n4. Dee paid €4.00 for Four (Dee)\n"
	if got := output(t, path, "list"); got != want {
		t.Errorf("list = %q, want %q", got, want)
	}
}

func TestParseAmount(t *testing.T) {
	for s, want := range map[string]int64{"30": 3000, "30.5": 3050, "30.05": 3005, "0.01": 1, "92233720368547758.07": 1<<63 - 1} {
		if got, err := parseAmount(s); err != nil || got != want {
			t.Errorf("parseAmount(%q) = %d, %v; want %d", s, got, err, want)
		}
	}
	for _, s := range []string{"", "abc", "-1", "+1", "0", "0.00", "1.234", "1.", ".5", "1,50", "1e3", "NaN", " 1", "1.-1", "92233720368547758.08"} {
		if got, err := parseAmount(s); err == nil {
			t.Errorf("parseAmount(%q) = %d, want an error", s, got)
		}
	}
}

func TestErrorsLeaveFileAlone(t *testing.T) {
	const good = `[{"payer":"Ana","cents":3000,"what":"Dinner","for":["Ana"]}]`
	add := []string{"add", "Ana", "1.00", "Tea", "Ben"}
	tests := []struct {
		name, file string
		args       []string
	}{
		{"no command", good, nil},
		{"unknown command", good, []string{"delete"}},
		{"remove without number", good, []string{"remove"}},
		{"remove two numbers", good, []string{"remove", "1", "1"}},
		{"remove zero", good, []string{"remove", "0"}},
		{"remove unknown number", good, []string{"remove", "2"}},
		{"remove signed number", good, []string{"remove", "+1"}},
		{"remove twice", `[{"payer":"Ana","cents":1,"what":"x","for":["Ana"],"removed":true}]`, []string{"remove", "1"}},
		{"zero parts", good, []string{"add", "Ana", "1.00", "Tea", "Ben:0"}},
		{"negative parts", good, []string{"add", "Ana", "1.00", "Tea", "Ben:-1"}},
		{"fraction of a part", good, []string{"add", "Ana", "1.00", "Tea", "Ben:1.5"}},
		{"no parts after colon", good, []string{"add", "Ana", "1.00", "Tea", "Ben:"}},
		{"parts without name", good, []string{"add", "Ana", "1.00", "Tea", ":2"}},
		{"name twice with parts", good, []string{"add", "Ana", "1.00", "Tea", "Ben", "Ben:2"}},
		{"too many parts", good, []string{"add", "Ana", "1.00", "Tea", "Ben:9223372036854775807", "Cem"}},
		{"parts do not match", `[{"payer":"Ana","cents":1,"what":"x","for":["Ana"],"parts":[1,2]}]`, add},
		{"zero parts in file", `[{"payer":"Ana","cents":1,"what":"x","for":["Ana"],"parts":[0]}]`, []string{"balance"}},
		{"extra argument", good, []string{"list", "all"}},
		{"settle with argument", good, []string{"settle", "all"}},
		{"nobody", good, []string{"add", "Ana", "1.00", "Tea"}},
		{"bad amount", good, []string{"add", "Ana", "ten", "Tea", "Ben"}},
		{"empty name", good, []string{"add", "Ana", "1.00", "Tea", ""}},
		{"newline", good, []string{"add", "Ana", "1.00", "Tea\nTime", "Ben"}},
		{"invalid UTF-8", good, []string{"add", "\xff", "1.00", "Tea", "Ben"}},
		{"name twice", good, []string{"add", "Ana", "1.00", "Tea", "Ben", "Ben"}},
		{"total too large", good, []string{"add", "Ana", "92233720368547758.07", "Tea", "Ben"}},
		{"empty file", "", add},
		{"not JSON", "oops", add},
		{"null", "null", add},
		{"trailing text", good + "x", add},
		{"unknown field", `[{"payer":"Ana","cents":1,"what":"x","for":["Ana"],"note":"y"}]`, add},
		{"nobody in file", `[{"payer":"Ana","cents":1,"what":"x","for":[]}]`, []string{"balance"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, fileName)
			if err := os.WriteFile(path, []byte(tt.file), 0o644); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			if err := run(tt.args, path, &out); err == nil {
				t.Error("no error")
			}
			if out.Len() != 0 {
				t.Errorf("output %q", out.String())
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != tt.file {
				t.Errorf("file = %q, %v; want %q", got, err, tt.file)
			}
			if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
				t.Errorf("directory = %v, %v; want only %s", entries, err, fileName)
			}
		})
	}
}

func TestSettle(t *testing.T) {
	for _, tt := range []struct {
		name string
		adds [][]string
		want string
	}{
		{"no expenses", nil, "Everybody is even\n"},
		{"only own", [][]string{{"Ana", "1", "Tea", "Ana"}}, "Everybody is even\n"},
		{"one payment", [][]string{{"Ana", "20", "Tea", "Ana", "Ben"}}, "Ben pays Ana €10.00\n"},
		{"ties", [][]string{{"dee", "10", "x", "Cem"}, {"Eve", "10", "y", "ben"}},
			"ben pays dee €10.00\nCem pays Eve €10.00\n"},
		// After Dee pays Ana €6.00, Eve owes the most and Ben is owed the most.
		{"largest again each time", [][]string{
			{"Ana", "10", "x", "Dee:6", "Eve:4"},
			{"Ben", "5", "y", "Eve:1", "Fay:4"},
		}, "Dee pays Ana €6.00\nEve pays Ben €5.00\nFay pays Ana €4.00\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), fileName)
			for _, args := range tt.adds {
				output(t, path, append([]string{"add"}, args...)...)
			}
			before, errBefore := os.ReadFile(path)
			if got := output(t, path, "settle"); got != tt.want {
				t.Errorf("settle = %q, want %q", got, tt.want)
			}
			after, errAfter := os.ReadFile(path)
			if string(after) != string(before) || (errAfter == nil) != (errBefore == nil) {
				t.Errorf("file = %q, %v; want %q, %v", after, errAfter, before, errBefore)
			}
		})
	}
}
