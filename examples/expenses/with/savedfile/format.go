package savedfile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"expenses/ledger"
	"expenses/money"
)

// One expense as it is saved. A removed one is saved as null, which keeps
// the numbers of those after it.
type record struct {
	Payer string      `json:"payer"`
	Cents money.Cents `json:"cents"`
	What  string      `json:"what"`
	For   []string    `json:"for"`
	// In the order of For. Left out when each person takes one part, as in
	// every file of earlier versions. Not written into the names, because a
	// saved name may end in ":2".
	Parts []int64 `json:"parts,omitempty"`
}

func toRecord(e ledger.Expense) *record {
	if e.Removed {
		return nil
	}
	r := &record{Payer: e.Payer, Cents: e.Cents, What: e.What}
	onePartEach := true
	for _, s := range e.For {
		r.For = append(r.For, s.Name)
		r.Parts = append(r.Parts, s.Parts)
		onePartEach = onePartEach && s.Parts == 1
	}
	if onePartEach {
		r.Parts = nil
	}
	return r
}

func (r record) expense() (ledger.Expense, error) {
	if r.Parts != nil && len(r.Parts) != len(r.For) {
		return ledger.Expense{}, errors.New(`"parts" and "for" differ in length`)
	}
	e := ledger.Expense{Payer: r.Payer, Cents: r.Cents, What: r.What}
	for i, name := range r.For {
		share := ledger.Share{Name: name, Parts: 1}
		if r.Parts != nil {
			share.Parts = r.Parts[i]
		}
		e.For = append(e.For, share)
	}
	return e, nil
}

func encode(list []ledger.Expense) ([]byte, error) {
	records := make([]*record, len(list))
	for i, e := range list {
		records[i] = toRecord(e)
	}
	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	err := encoder.Encode(records)
	return data.Bytes(), err
}

// Reads token by token, because json.Unmarshal silently drops unknown and
// repeated fields, which the next write would then lose.
func decode(data []byte) ([]ledger.Expense, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("it is not UTF-8 text")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := expect(decoder, '['); err != nil {
		return nil, err
	}
	var list []ledger.Expense
	for decoder.More() {
		number := len(list) + 1
		e, err := decodeExpense(decoder)
		switch {
		case err != nil:
		case e.Removed:
			list = append(list, e)
		default:
			list, err = ledger.Append(list, e)
		}
		if err != nil {
			return nil, fmt.Errorf("expense %d: %w", number, err)
		}
	}
	if err := expect(decoder, ']'); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("something follows the list")
	}
	return list, nil
}

func decodeExpense(decoder *json.Decoder) (ledger.Expense, error) {
	var r record
	start, err := decoder.Token()
	if err != nil {
		return ledger.Expense{}, err
	}
	if start == nil {
		return ledger.Expense{Removed: true}, nil
	}
	if start != json.Delim('{') {
		return ledger.Expense{}, fmt.Errorf("expected { or null, found %v", start)
	}
	unread := map[string]any{"payer": &r.Payer, "cents": &r.Cents, "what": &r.What, "for": &r.For, "parts": &r.Parts}
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return ledger.Expense{}, err
		}
		name, _ := key.(string)
		field, ok := unread[name]
		if !ok {
			return ledger.Expense{}, fmt.Errorf("the field %q is unknown or written twice", name)
		}
		delete(unread, name)
		if err := decoder.Decode(field); err != nil {
			return ledger.Expense{}, err
		}
	}
	if err := expect(decoder, '}'); err != nil {
		return ledger.Expense{}, err
	}
	// Another missing field stays empty, which ledger.Append refuses.
	return r.expense()
}

func expect(decoder *json.Decoder, want json.Delim) error {
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("expected %s: %w", want, err)
	}
	if token != want {
		return fmt.Errorf("expected %s, found %v", want, token)
	}
	return nil
}
