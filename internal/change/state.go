package change

import (
	"encoding"
	"fmt"
)

//sumtype:decl
type State interface {
	encoding.TextMarshaler
	state()
}

type Scoping struct{}

type Editing struct{}

func (Scoping) state() {}
func (Editing) state() {}

func (Scoping) MarshalText() ([]byte, error) {
	return []byte("Scoping"), nil
}

func (Editing) MarshalText() ([]byte, error) {
	return []byte("Editing"), nil
}

func ParseState(read LedgerRead) (State, error) {
	switch r := read.(type) {
	case Absent:
		return Scoping{}, nil
	case Unreadable:
		return nil, fmt.Errorf("cannot read the ledger: %w", r.Err)
	case Present:
		if _, err := ParseDecisions(r.Content); err != nil {
			return nil, fmt.Errorf("the ledger is broken: %w", err)
		}
		return Editing{}, nil
	}
	return nil, fmt.Errorf("the ledger was not read: %v", read)
}
