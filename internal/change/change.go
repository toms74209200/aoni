package change

import "fmt"

type Change struct {
	State    State
	Answered int
}

func ParseChange(decisions LedgerRead, asked Count, answered Count) (Change, error) {
	var from State
	switch r := decisions.(type) {
	case Absent:
		from = Scoping{}
	case Unreadable:
		return Change{}, fmt.Errorf("cannot read the ledger: %w", r.Err)
	case Present:
		if _, err := ParseDecisions(r.Content); err != nil {
			return Change{}, fmt.Errorf("the ledger is broken: %w", err)
		}
		from = Editing{}
	default:
		return Change{}, fmt.Errorf("the ledger was not read: %v", decisions)
	}
	questions, err := entries("questions", asked)
	if err != nil {
		return Change{}, err
	}
	answers, err := entries("answers", answered)
	if err != nil {
		return Change{}, err
	}
	switch questions - answers {
	case 0:
		return Change{State: from, Answered: answers}, nil
	case 1:
		return Change{State: Asking{From: from}, Answered: answers}, nil
	}
	return Change{}, fmt.Errorf("the ledger is broken: it holds %d questions but %d answers", questions, answers)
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
