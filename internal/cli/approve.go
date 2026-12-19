package cli

import (
	"errors"
	"fmt"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func (o outside) approve(state change.State, changeLedger ledger.Ledger, _ change.Facts, created change.Known, branch string) (int, error) {
	switch s := state.(type) {
	case change.HumanReview:
		switch s.Threads.(type) {
		case change.OpenThreads:
			return 1, errors.New("a thread of this round of HumanReview is open; aoni approve waits until aoni answer resolves every thread")
		case change.UnfiledThreads:
			return 1, errors.New("a task to file of this round of HumanReview is not filed; aoni approve waits until aoni review --resolve <thread> accepted files every task that aoni next lists")
		case change.SettledThreads:
		}
		id, err := o.headTree()
		if err != nil {
			return 2, fmt.Errorf("cannot read the tree of the branch head: %w", err)
		}
		tree, err := change.ParseTree(id)
		if err != nil {
			return 2, fmt.Errorf("git gave no tree of the branch head: %w", err)
		}
		return o.squashed(created, func() (int, error) {
			recording := changeLedger.Approve(s.Review, change.Approval{Tree: tree, By: change.ApprovedByHuman{}})
			switch r := recording.(type) {
			case change.Recorded:
				return o.kept(changeLedger, branch, change.KeepingApproval{Review: s.Review}, "the approval", func() (int, error) {
					return 0, nil
				})
			case change.Preempted:
				return 1, errors.New("another aoni approve recorded the approval of this change first; it is in PR")
			case change.RecordFailed:
				return 2, fmt.Errorf("cannot record the approval: %w", r.Err)
			}
			return 2, fmt.Errorf("the approval was not recorded: %v", recording)
		})
	case change.Scoping:
		return 1, errors.New("the scope of this change is not agreed; aoni approve leaves HumanReview only")
	case change.Editing:
		return 1, errors.New("the work of this change is not declared done; aoni approve leaves HumanReview only")
	case change.Asking:
		return 1, fmt.Errorf("a question asked in %s is open; aoni approve waits for aoni answer", s.From)
	case change.AgentReview:
		return 1, errors.New("the work of this change is declared done and it is in AgentReview; aoni approve leaves HumanReview only")
	case change.PR, change.Failing, change.Overtaken:
		return 1, errors.New("the change is already approved and in PR; aoni approve leaves HumanReview only")
	case change.Merged:
		return 1, errors.New("the pull request of this change is merged; aoni approve leaves HumanReview only")
	case change.Stuck:
		return 1, fmt.Errorf("%s and it is in Stuck; aoni approve leaves HumanReview only", s.Cause)
	case change.Abandoned:
		return 1, errors.New("the change is abandoned and in Abandoned; aoni approve leaves HumanReview only")
	}
	return 2, fmt.Errorf("the change is in no state: %v", state)
}
