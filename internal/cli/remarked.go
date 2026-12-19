package cli

import (
	"fmt"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func (o outside) remarked(changeLedger ledger.Ledger, s change.HumanReview, remark change.Remark) (change.Recording, error) {
	switch r := remark.(type) {
	case change.Abandoning:
		return changeLedger.Direct(s.Direction, change.Direction{Answer: r.Answer, Choice: change.Abandon{}}), nil
	case change.Commenting:
		return changeLedger.Comment(s.Review, s.Threads.NextThread(), r.Comment), nil
	case change.Following:
		next, err := s.Threads.NextEntry(r.Thread)
		if err != nil {
			return nil, err
		}
		return changeLedger.Add(s.Review, r.Thread, next, r.Turn), nil
	}
	return change.RecordFailed{Err: fmt.Errorf("the answer says nothing HumanReview takes: %v", remark)}, nil
}
