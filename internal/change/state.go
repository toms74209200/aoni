package change

import (
	"encoding"
	"fmt"
)

//sumtype:decl
type State interface {
	encoding.TextMarshaler
	fmt.Stringer
	state()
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
	From     State
	Question OpenQuestion
}

func (Scoping) state() {}
func (Editing) state() {}
func (Asking) state()  {}

func (s Scoping) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

func (s Editing) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

func (s Asking) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

func (Scoping) String() string {
	return "Scoping"
}

func (Editing) String() string {
	return "Editing"
}

func (Asking) String() string {
	return "Asking"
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
	from, err := agreed(decisions, NextQuestion(answers))
	if err != nil {
		return nil, err
	}
	switch questions - answers {
	case 0:
		return from, nil
	case 1:
		return Asking{From: from, Question: OpenQuestion(answers)}, nil
	}
	return nil, fmt.Errorf("the ledger is broken: it holds %d questions but %d answers", questions, answers)
}

func agreed(decisions LedgerRead, next NextQuestion) (State, error) {
	switch r := decisions.(type) {
	case Absent:
		return Scoping{Next: next}, nil
	case Unreadable:
		return nil, fmt.Errorf("cannot read the ledger: %w", r.Err)
	case Present:
		if _, err := ParseDecisions(r.Content); err != nil {
			return nil, fmt.Errorf("the ledger is broken: %w", err)
		}
		return Editing{Next: next}, nil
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
