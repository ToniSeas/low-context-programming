package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestParts(t *testing.T) {
	t.Chdir(t.TempDir())
	output(t, "add", "Ana", "90.00", "Flat", "Ana", "Ben:2")
	if got, want := output(t, "list"), "1. Ana paid €90.00 for Flat (Ana, Ben:2)\n"; got != want {
		t.Errorf("list = %q, want %q", got, want)
	}
	if got, want := output(t, "balance"), "Ana +€60.00\nBen -€60.00\n"; got != want {
		t.Errorf("balance = %q, want %q", got, want)
	}
	for _, arg := range []string{"Ben:0", "Ben:", "Ben:-1", "Ben:+2", "Ben:1.5", "Ben:x", ":2", "Ana:2", "Ben:9223372036854775807"} {
		if err := run([]string{"add", "Ana", "1", "x", "Ana", arg}, &strings.Builder{}); err == nil {
			t.Errorf("%q: no error", arg)
		}
	}
}

func TestShares(t *testing.T) {
	const most = 9223372036854775807
	for _, c := range []struct {
		e    expense
		want []int64
	}{
		{expense{Cents: 1000, For: []string{"a", "b", "c"}}, []int64{334, 333, 333}},
		{expense{Cents: 100, For: []string{"a", "b"}, Parts: []int64{1, 2}}, []int64{34, 66}},
		{expense{Cents: most, For: []string{"a", "b"}, Parts: []int64{most - 1, 1}}, []int64{most - 1, 1}},
		// The cents left over all go to the payer, if the payer shares.
		{expense{Payer: "c", Cents: 200, For: []string{"a", "b", "c"}}, []int64{66, 66, 68}},
		{expense{Payer: "b", Cents: 100, For: []string{"a", "b"}, Parts: []int64{1, 2}}, []int64{33, 67}},
		{expense{Payer: "d", Cents: 200, For: []string{"a", "b", "c"}}, []int64{67, 67, 66}},
	} {
		if got := c.e.shares(); !slices.Equal(got, c.want) {
			t.Errorf("%+v: shares = %v, want %v", c.e, got, c.want)
		}
	}
}

func TestRemove(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, what := range []string{"a", "b", "c"} {
		output(t, "add", "Ana", "2", what, "Ben")
	}
	output(t, "remove", "2")
	output(t, "remove", "3")
	output(t, "add", "Ana", "1", "d", "Cem")
	if got, want := output(t, "list"), "1. Ana paid €2.00 for a (Ben)\n4. Ana paid €1.00 for d (Cem)\n"; got != want {
		t.Errorf("list = %q, want %q", got, want)
	}
	if got, want := output(t, "balance"), "Ana +€3.00\nBen -€2.00\nCem -€1.00\n"; got != want {
		t.Errorf("balance = %q, want %q", got, want)
	}
	for _, n := range []string{"0", "2", "5", "-1", "x", ""} {
		if err := run([]string{"remove", n}, &strings.Builder{}); err == nil {
			t.Errorf("remove %q: no error", n)
		}
	}
}

// Files saved before there were parts may have colons in their names.
func TestOldFile(t *testing.T) {
	t.Chdir(t.TempDir())
	old := `[{"payer":"Ben","cents":500,"what":"x","for":["Team:A","Ben:2"]}]`
	if err := os.WriteFile(file, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	output(t, "add", "Ben", "3", "y", "Team:A:1", "Ben")
	want := "1. Ben paid €5.00 for x (Team:A, Ben:2)\n2. Ben paid €3.00 for y (Team:A, Ben)\n"
	if got := output(t, "list"); got != want {
		t.Errorf("list = %q, want %q", got, want)
	}
	if got, want := output(t, "balance"), "Ben +€6.50\nBen:2 -€2.50\nTeam:A -€4.00\n"; got != want {
		t.Errorf("balance = %q, want %q", got, want)
	}
}
