package change

import (
	"encoding"
	"errors"
	"fmt"
	"io/fs"
)

//sumtype:decl
type State interface {
	encoding.TextMarshaler
	state()
}

type Scoping struct{}

type Editing struct {
	Decisions Decisions
}

func (Scoping) state() {}
func (Editing) state() {}

func (Scoping) MarshalText() ([]byte, error) {
	return []byte("Scoping"), nil
}

func (Editing) MarshalText() ([]byte, error) {
	return []byte("Editing"), nil
}

func ParseState(ledger []byte, err error) (State, error) {
	if errors.Is(err, fs.ErrNotExist) {
		return Scoping{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read the ledger: %w", err)
	}
	decisions, err := ParseDecisions(ledger)
	if err != nil {
		return nil, fmt.Errorf("the ledger is broken: %w", err)
	}
	return Editing{Decisions: decisions}, nil
}
