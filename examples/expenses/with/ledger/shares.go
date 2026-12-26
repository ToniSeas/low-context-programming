package ledger

import (
	"math/bits"
	"slices"

	"expenses/money"
)

// split gives what each share of e comes to, in the order of e.For.
// Cents left over all go to the payer. A payer who does not share takes none:
// then the first persons named get one each.
func split(e Expense) []money.Cents {
	var total uint64
	for _, s := range e.For {
		total += uint64(s.Parts)
	}
	owed := make([]money.Cents, len(e.For))
	left := e.Cents
	for i, s := range e.For {
		// cents times parts can be larger than 64 bits hold.
		high, low := bits.Mul64(uint64(e.Cents), uint64(s.Parts))
		quotient, _ := bits.Div64(high, low, total)
		owed[i] = money.Cents(quotient)
		left -= owed[i]
	}
	if payer := slices.IndexFunc(e.For, func(s Share) bool { return s.Name == e.Payer }); payer >= 0 {
		owed[payer] += left
		return owed
	}
	// Fewer cents are left than there are persons.
	for i := range int(left) {
		owed[i]++
	}
	return owed
}
