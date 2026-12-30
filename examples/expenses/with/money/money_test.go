package money

import "testing"

func TestParseReadsAmountsAsCents(t *testing.T) {
	for text, want := range map[string]int64{"30.00": 3000, "30": 3000, "30.5": 3050, "0.07": 7, "0": 0} {
		if got, err := Parse(text); err != nil || got != want {
			t.Errorf("money.Parse(%q): expected %d, found %d, error %v", text, want, got, err)
		}
	}
}

func TestParseRejectsWhatIsNotAnAmount(t *testing.T) {
	for _, text := range []string{"", "abc", "-5", "+5", "1.234", "30,00", "30.", ".50", "1e3", "NaN", " 3", "1.-5", "99999999999999999999"} {
		if got, err := Parse(text); err == nil {
			t.Errorf("money.Parse(%q): expected an error, found %d", text, got)
		}
	}
}

func TestParseWritesATooLargeAmountWithTheEuroSign(t *testing.T) {
	want := "the amount €99999999999999999999 is too large"
	if _, err := Parse("99999999999999999999"); err == nil || err.Error() != want {
		t.Errorf("money.Parse: expected the error %q, found %v", want, err)
	}
}

func TestFormatWritesTheEuroSignAndTwoDecimals(t *testing.T) {
	for cents, want := range map[int64]string{3000: "€30.00", 7: "€0.07", 0: "€0.00", -1005: "-€10.05", -5: "-€0.05"} {
		if got := Format(cents); got != want {
			t.Errorf("money.Format(%d): expected %q, found %q", cents, want, got)
		}
	}
}
