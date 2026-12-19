package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func (o outside) agree(state change.State, changeLedger ledger.Ledger, _ change.Facts, _ change.Known, _ string) (int, error) {
	agree := func(record func(change.Decisions) change.Recording) (int, error) {
		input, err := io.ReadAll(o.stdin)
		if err != nil {
			return 2, fmt.Errorf("cannot read the decisions: %w", err)
		}
		decisions, err := change.ParseDecisions(input)
		if err != nil {
			return 1, err
		}
		recording := record(decisions)
		switch r := recording.(type) {
		case change.Recorded:
			return 0, nil
		case change.Preempted:
			return 1, errors.New("another aoni agree recorded the scope of this change first; its decisions stay in the ledger")
		case change.RecordFailed:
			return 2, fmt.Errorf("cannot record the decisions: %w", r.Err)
		}
		return 2, fmt.Errorf("the decisions were not recorded: %v", recording)
	}
	switch s := state.(type) {
	case change.Scoping:
		switch a := s.Agreeing.(type) {
		case change.FirstScope:
			return agree(changeLedger.Record)
		case change.Rescoped:
			return agree(func(decisions change.Decisions) change.Recording {
				return changeLedger.Rescope(a.Direction, decisions)
			})
		}
		return 2, fmt.Errorf("the scope of this change is agreed in no way: %v", s.Agreeing)
	case change.Editing:
		return 1, errors.New("the scope of this change is already agreed; aoni agree leaves Scoping only")
	case change.Asking:
		return 1, fmt.Errorf("a question asked in %s is open; aoni agree waits for aoni answer", s.From)
	case change.AgentReview:
		return 1, errors.New("the work of this change is declared done and it is in AgentReview; aoni agree leaves Scoping only")
	case change.HumanReview:
		return 1, errors.New("the review of this change found no findings and it is in HumanReview; aoni agree leaves Scoping only")
	case change.PR, change.Failing, change.Overtaken:
		return 1, errors.New("the change is approved and in PR; aoni agree leaves Scoping only")
	case change.Merged:
		return 1, errors.New("the pull request of this change is merged; aoni agree leaves Scoping only")
	case change.Stuck:
		return 1, fmt.Errorf("%s and it is in Stuck; aoni agree leaves Scoping only", s.Cause)
	case change.Abandoned:
		return 1, errors.New("the change is abandoned and in Abandoned; aoni agree leaves Scoping only")
	}
	return 2, fmt.Errorf("the change is in no state: %v", state)
}
