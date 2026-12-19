package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func (o outside) ask(state change.State, changeLedger ledger.Ledger, _ change.Facts, _ change.Known, _ string) (int, error) {
	ask := func(next change.NextQuestion) (int, error) {
		input, err := io.ReadAll(o.stdin)
		if err != nil {
			return 2, fmt.Errorf("cannot read the question: %w", err)
		}
		question, err := change.ParseQuestion(input)
		if err != nil {
			return 1, err
		}
		recording := changeLedger.Ask(next, question)
		switch r := recording.(type) {
		case change.Recorded:
			return 0, nil
		case change.Preempted:
			return 1, errors.New("another aoni ask recorded a question for this change first; its question stays open")
		case change.RecordFailed:
			return 2, fmt.Errorf("cannot record the question: %w", r.Err)
		}
		return 2, fmt.Errorf("the question was not recorded: %v", recording)
	}
	switch s := state.(type) {
	case change.Scoping:
		return ask(s.Next)
	case change.Editing:
		return ask(s.Next)
	case change.Asking:
		return 1, fmt.Errorf("a question asked in %s is already open; aoni ask waits for aoni answer", s.From)
	case change.AgentReview:
		return 1, errors.New("the work of this change is declared done and it is in AgentReview; aoni ask leaves Scoping and Editing only")
	case change.HumanReview:
		return 1, errors.New("the review of this change found no findings and it is in HumanReview; aoni ask leaves Scoping and Editing only")
	case change.PR, change.Failing, change.Overtaken:
		return 1, errors.New("the change is approved and in PR; aoni ask leaves Scoping and Editing only")
	case change.Merged:
		return 1, errors.New("the pull request of this change is merged; aoni ask leaves Scoping and Editing only")
	case change.Stuck:
		return 1, fmt.Errorf("%s and it is in Stuck; aoni ask leaves Scoping and Editing only", s.Cause)
	case change.Abandoned:
		return 1, errors.New("the change is abandoned and in Abandoned; aoni ask leaves Scoping and Editing only")
	}
	return 2, fmt.Errorf("the change is in no state: %v", state)
}
