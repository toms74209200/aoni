package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func (o outside) answer(state change.State, changeLedger ledger.Ledger, _ change.Facts, _ change.Known, _ string) (int, error) {
	answer := func(record func([]byte) (change.Recording, error)) (int, error) {
		input, err := io.ReadAll(o.stdin)
		if err != nil {
			return 2, fmt.Errorf("cannot read the answer: %w", err)
		}
		recording, err := record(input)
		if err != nil {
			return 1, err
		}
		switch r := recording.(type) {
		case change.Recorded:
			return 0, nil
		case change.Preempted:
			return 1, errors.New("another aoni answer recorded its answer first; that answer stays in the ledger")
		case change.RecordFailed:
			return 2, fmt.Errorf("cannot record the answer: %w", r.Err)
		}
		return 2, fmt.Errorf("the answer was not recorded: %v", recording)
	}
	switch s := state.(type) {
	case change.Asking:
		return answer(func(input []byte) (change.Recording, error) {
			parsed, err := change.ParseAnswer(input)
			if err != nil {
				return nil, err
			}
			return changeLedger.Answer(s.Question, parsed), nil
		})
	case change.Stuck:
		return answer(func(input []byte) (change.Recording, error) {
			parsed, err := change.ParseDirection(input)
			if err != nil {
				return nil, err
			}
			return changeLedger.Direct(s.Direction, parsed), nil
		})
	case change.Scoping, change.Editing:
		return 1, errors.New("no question is open; aoni answer leaves Asking, Stuck and HumanReview only")
	case change.AgentReview:
		return 1, errors.New("the work of this change is declared done and it is in AgentReview; no question is open; aoni answer leaves Asking, Stuck and HumanReview only")
	case change.HumanReview:
		return answer(func(input []byte) (change.Recording, error) {
			remark, err := change.ParseRemark(input)
			if err != nil {
				return nil, err
			}
			return o.remarked(changeLedger, s, remark)
		})
	case change.PR, change.Failing, change.Overtaken:
		return 1, errors.New("the change is approved and in PR; no question is open; aoni answer leaves Asking, Stuck and HumanReview only")
	case change.Merged:
		return 1, errors.New("the pull request of this change is merged; no question is open; aoni answer leaves Asking, Stuck and HumanReview only")
	case change.Abandoned:
		return 1, errors.New("the change is abandoned and in Abandoned; no question is open; aoni answer leaves Asking, Stuck and HumanReview only")
	}
	return 2, fmt.Errorf("the change is in no state: %v", state)
}
