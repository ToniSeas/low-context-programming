package main

import (
	"os"
	"strings"
	"testing"
)

func output(t *testing.T, args ...string) string {
	t.Helper()
	var out strings.Builder
	if err := run(args, &out); err != nil {
		t.Fatalf("%q: %v", args, err)
	}
	return out.String()
}

func TestCommands(t *testing.T) {
	t.Chdir(t.TempDir())
	if got := output(t, "list") + output(t, "balance"); got != "" {
		t.Errorf("empty: %q", got)
	}
	output(t, "add", "Ana", "30.00", "Dinner", "Ana", "Ben", "Cem")
	if got, want := output(t, "list"), "1. Ana paid €30.00 for Dinner (Ana, Ben, Cem)\n"; got != want {
		t.Errorf("list = %q, want %q", got, want)
	}
	if got, want := output(t, "balance"), "Ana +€20.00\nBen -€10.00\nCem -€10.00\n"; got != want {
		t.Errorf("balance = %q, want %q", got, want)
	}

	output(t, "add", "Ben", "10", "Taxi & <tip>", "Cem", "Ana", "Ben")
	if got, want := output(t, "balance"), "Ana +€16.67\nBen -€3.34\nCem -€13.33\n"; got != want {
		t.Errorf("balance = %q, want %q", got, want)
	}
	saved, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(saved), `"Taxi & <tip>"`) {
		t.Errorf("saved file: %s", saved)
	}
}

func TestParseCents(t *testing.T) {
	for s, want := range map[string]int64{"30": 3000, "30.5": 3050, "0.01": 1, "92233720368547758.07": 9223372036854775807} {
		if got, err := parseCents(s); err != nil || got != want {
			t.Errorf("parseCents(%q) = %d, %v", s, got, err)
		}
	}
	for _, s := range []string{"", "x", "0", "0.00", "-1", "+1", "1.", ".5", "1.005", "1,50", "1e3", "NaN", " 1", "92233720368547758.08"} {
		if got, err := parseCents(s); err == nil {
			t.Errorf("parseCents(%q) = %d, want error", s, got)
		}
	}
}

func TestErrorsLeaveFileAlone(t *testing.T) {
	t.Chdir(t.TempDir())
	good := `[{"payer":"Ana","cents":9223372036854775807,"what":"x","for":["Ana"]}]`
	for _, c := range []struct {
		content string
		args    []string
	}{
		{good, []string{"add", "Ana", "abc", "x", "Ana"}},
		{good, []string{"add", "Ana", "1", "x"}},
		{good, []string{"add", "Ana", "1", "x", "Ben", "Ben"}},
		{good, []string{"add", "Ana", "1", "a\nb", "Ben"}},
		{good, []string{"add", "", "1", "x", "Ben"}},
		{good, []string{"add", "Ana", "0.01", "x", "Ana"}}, // total overflows
		{good, []string{"list", "extra"}},
		{good, []string{"remove"}},
		{"", []string{"list"}},
		{"null", []string{"add", "Ana", "1", "x", "Ana"}},
		{"[] []", []string{"add", "Ana", "1", "x", "Ana"}},
		{"[{}]", []string{"balance"}},
		{`[{"payer":"Ana","cents":1,"what":"x","for":["Ana"],"note":"n"}]`, []string{"add", "Ana", "1", "x", "Ana"}},
	} {
		if err := os.WriteFile(file, []byte(c.content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run(c.args, &strings.Builder{}); err == nil {
			t.Errorf("%q with %q: no error", c.args, c.content)
		}
		if got, _ := os.ReadFile(file); string(got) != c.content {
			t.Errorf("%q changed the file to %q", c.args, got)
		}
	}
}
