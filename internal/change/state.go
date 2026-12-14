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

//sumtype:decl
type AskedFrom interface {
	fmt.Stringer
	Settle(NextQuestion) State
	askedFrom()
}

type NextQuestion int

type OpenQuestion int

type Scoping struct {
	Next NextQuestion
}

type Editing struct {
	Next NextQuestion
}

type Asking struct {
	From     AskedFrom
	Question OpenQuestion
}

type FromScoping struct{}

type FromEditing struct{}

func (Scoping) state() {}
func (Editing) state() {}
func (Asking) state()  {}

func (FromScoping) askedFrom() {}
func (FromEditing) askedFrom() {}

func (Scoping) MarshalText() ([]byte, error) {
	return []byte(FromScoping{}.String()), nil
}

func (Editing) MarshalText() ([]byte, error) {
	return []byte(FromEditing{}.String()), nil
}

func (Asking) MarshalText() ([]byte, error) {
	return []byte("Asking"), nil
}

func (FromScoping) String() string {
	return "Scoping"
}

func (FromEditing) String() string {
	return "Editing"
}

func (FromScoping) Settle(next NextQuestion) State {
	return Scoping{Next: next}
}

func (FromEditing) Settle(next NextQuestion) State {
	return Editing{Next: next}
}

func ParseState(decisions LedgerRead, asked Count, answered Count) (State, error) {
	questions, err := entries("questions", asked)
	if err != nil {
		return nil, err
	}
	answers, err := entries("answers", answered)
	if err != nil {
		return nil, err
	}
	from, err := agreed(decisions)
	if err != nil {
		return nil, err
	}
	switch questions - answers {
	case 0:
		return from.Settle(NextQuestion(answers)), nil
	case 1:
		return Asking{From: from, Question: OpenQuestion(answers)}, nil
	}
	return nil, fmt.Errorf("the ledger is broken: it holds %d questions but %d answers", questions, answers)
}

func agreed(decisions LedgerRead) (AskedFrom, error) {
	switch r := decisions.(type) {
	case Absent:
		return FromScoping{}, nil
	case Unreadable:
		return nil, fmt.Errorf("cannot read the ledger: %w", r.Err)
	case Present:
		if _, err := ParseDecisions(r.Content); err != nil {
			return nil, fmt.Errorf("the ledger is broken: %w", err)
		}
		return FromEditing{}, nil
	}
	return nil, fmt.Errorf("the ledger was not read: %v", decisions)
}

func entries(what string, count Count) (int, error) {
	switch c := count.(type) {
	case Counted:
		return c.Entries, nil
	case Uncountable:
		return 0, fmt.Errorf("cannot count the %s in the ledger: %w", what, c.Err)
	}
	return 0, fmt.Errorf("the %s in the ledger were not counted: %v", what, count)
}
