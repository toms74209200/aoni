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
	var questions, answers int
	for _, records := range []struct {
		what    string
		count   Count
		entries *int
	}{
		{what: "questions", count: asked, entries: &questions},
		{what: "answers", count: answered, entries: &answers},
	} {
		switch c := records.count.(type) {
		case Counted:
			*records.entries = c.Entries
		case Uncountable:
			return Change{}, fmt.Errorf("cannot count the %s in the ledger: %w", records.what, c.Err)
		default:
			return Change{}, fmt.Errorf("the %s in the ledger were not counted: %v", records.what, records.count)
		}
	}
	switch questions - answers {
	case 0:
		return Change{State: from, Answered: answers}, nil
	case 1:
		return Change{State: Asking{From: from}, Answered: answers}, nil
	}
	return Change{}, fmt.Errorf("the ledger is broken: it holds %d questions but %d answers", questions, answers)
}
