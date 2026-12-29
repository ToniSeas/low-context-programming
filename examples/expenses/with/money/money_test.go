package money_test

import (
	"testing"

	"expenses/money"
)

func TestReadsAmountsWithUpToTwoDecimals(t *testing.T) {
	cases := map[string]int64{"30.00": 3000, "30": 3000, "30.5": 3050, "0.01": 1, "007.10": 710, "9999999999.99": money.Max}
	for text, want := range cases {
		got, err := money.Parse(text)
		if err != nil || got != want {
			t.Errorf("money: Parse(%q): expected %d, found %d, %v", text, want, got, err)
		}
	}
}

func TestRejectsWhatIsNotAPositiveAmount(t *testing.T) {
	for _, text := range []string{"", "abc", "0", "0.00", "-5", "+5", "1.234", "1,50", "1.", ".5", "1.-5", "1e3", "NaN", " 5", "1.2.3",
		"10000000000.00", "99999999999999999999"} {
		if got, err := money.Parse(text); err == nil {
			t.Errorf("money: Parse(%q): expected an error, found %d", text, got)
		}
	}
}

func TestWritesCentsWithTwoDecimals(t *testing.T) {
	cases := map[int64]string{3000: "€30.00", 5: "€0.05", 0: "€0.00", -5: "-€0.05", -1000: "-€10.00"}
	for cents, want := range cases {
		if got := money.Format(cents); got != want {
			t.Errorf("money: Format(%d): expected %q, found %q", cents, want, got)
		}
	}
}

func TestNamesTheLimitInEurosWhenRejectingAnAmount(t *testing.T) {
	want := `"ten" is not an amount from €0.01 to €9999999999.99, such as 30.00`
	if _, err := money.Parse("ten"); err == nil || err.Error() != want {
		t.Errorf("money: Parse: expected %q, found %v", want, err)
	}
}
