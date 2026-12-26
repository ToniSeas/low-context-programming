package main

import (
	"os"
	"testing"
)

func TestSettle(t *testing.T) {
	for _, c := range []struct {
		name, content, want string
	}{
		{"no file", "", "Everybody is even\n"},
		{"all removed", `[{"payer":"Ana","cents":1,"what":"x","for":["Ben"],"removed":true}]`, "Everybody is even\n"},
		{"paid for self", `[{"payer":"Ana","cents":1,"what":"x","for":["Ana"]}]`, "Everybody is even\n"},
		{"one", `[{"payer":"Ana","cents":2000,"what":"x","for":["Ana","Ben"]}]`, "Ben pays Ana €10.00\n"},
		// Ties go to the first in the alphabet, regardless of case.
		{"ties", `[{"payer":"dan","cents":500,"what":"x","for":["cem"]},
			{"payer":"Ana","cents":500,"what":"x","for":["Ben"]}]`,
			"Ben pays Ana €5.00\ncem pays dan €5.00\n"},
		// After each payment the largest amounts are looked up again.
		{"reorder", `[{"payer":"Ana","cents":1000,"what":"x","for":["Cem"]},
			{"payer":"Ben","cents":700,"what":"x","for":["Dan"]},
			{"payer":"Ana","cents":100,"what":"x","for":["Dan"]}]`,
			"Cem pays Ana €10.00\nDan pays Ben €7.00\nDan pays Ana €1.00\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if c.content != "" {
				if err := os.WriteFile(file, []byte(c.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := output(t, "settle"); got != c.want {
				t.Errorf("settle = %q, want %q", got, c.want)
			}
			if got, _ := os.ReadFile(file); string(got) != c.content {
				t.Errorf("file changed to %q", got)
			}
		})
	}
}
