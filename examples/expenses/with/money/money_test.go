package money_test

import (
	"testing"

	"expenses/money"
)

func TestParse(t *testing.T) {
	t.Run("reads an amount with up to two decimals", func(t *testing.T) {
		for text, want := range map[string]money.Cents{"30.00": 3000, "30": 3000, "0.5": 50, "0.05": 5} {
			got, err := money.Parse(text)
			if err != nil || got != want {
				t.Errorf("money.Parse(%q): want %d cents, got %d, %v", text, want, got, err)
			}
		}
	})
	t.Run("refuses what is not such an amount", func(t *testing.T) {
		for _, text := range []string{"", "abc", "-5", "+5", "1.005", "1,50", "1e3", "NaN", ".5", "5.", " 5", "92233720368547758.08", "99999999999999999999"} {
			if got, err := money.Parse(text); err == nil {
				t.Errorf("money.Parse(%q): want an error, got %d cents", text, got)
			}
		}
	})
}

func TestString(t *testing.T) {
	t.Run("writes the euro sign and two decimals, the minus first", func(t *testing.T) {
		for cents, want := range map[money.Cents]string{3000: "€30.00", 5: "€0.05", 0: "€0.00", -5: "-€0.05", -1000: "-€10.00"} {
			if got := cents.String(); got != want {
				t.Errorf("money: Cents(%d).String(): want %q, got %q", int64(cents), want, got)
			}
		}
	})
}
