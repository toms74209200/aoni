package change

import (
	"fmt"
)

//sumtype:decl
type Verdict interface {
	verdict()
}

//sumtype:decl
type Awaiting interface {
	Findings() []Listed
	Resolve(Resolution) (ReviewIndex, ResolutionIndex, error)
	awaiting()
}

//sumtype:decl
type Sent interface {
	Dispute(FindingID) (ReviewIndex, error)
	sent()
}

type Unreviewed struct{}

type Unsent struct{}

type SentBack struct {
	Review ReviewIndex
	Latest ReviewRecord
}

type Unsettled struct {
	Review ReviewIndex
	Next   ResolutionIndex
	Listed []Listed
}

type Clean struct {
	Review  ReviewIndex
	Saw     Saw
	Threads Threads
}

type Fixing struct {
	Saw Saw
}

type Approved struct {
	Approval Approval
}

func (Unreviewed) verdict() {}
func (SentBack) verdict()   {}
func (Unsettled) verdict()  {}
func (Clean) verdict()      {}
func (Approved) verdict()   {}
func (Fixing) verdict()     {}

func (Unsent) sent()   {}
func (SentBack) sent() {}

func (Unreviewed) awaiting() {}
func (Unsettled) awaiting()  {}

func (Unreviewed) Findings() []Listed {
	return []Listed{}
}

func (u Unsettled) Findings() []Listed {
	return u.Listed
}

func (Unreviewed) Resolve(r Resolution) (ReviewIndex, ResolutionIndex, error) {
	return 0, 0, fmt.Errorf("no review of this round has recorded findings, so the id %d names no finding", r.ID)
}

func (u Unsettled) Resolve(r Resolution) (ReviewIndex, ResolutionIndex, error) {
	if int(r.ID) > len(u.Listed) {
		return 0, 0, fmt.Errorf("the latest review holds %d findings, so the id %d names none of them", len(u.Listed), r.ID)
	}
	return u.Review, u.Next, nil
}

func (Unsent) Dispute(id FindingID) (ReviewIndex, error) {
	return 0, fmt.Errorf("no review sent this change back with a must finding, so the id %d names no must finding to dispute", id)
}

func (s SentBack) Dispute(id FindingID) (ReviewIndex, error) {
	listing := s.Latest.Listing()
	if 0 < id && int(id) <= len(listing) {
		switch f := listing[id-1].Finding.(type) {
		case ListedMust:
			switch d := f.Dispute.(type) {
			case Dispute:
				return 0, fmt.Errorf("the must finding %d is disputed already, because %q; a must finding is disputed once", id, d.Reason)
			case KeptAfterDispute:
				return 0, fmt.Errorf("the must finding %d was kept by the review after its dispute; a must finding kept after a dispute is fixed, not disputed again", id)
			case Undisputed:
			}
			return s.Review, nil
		case Task, Imo, Nit:
		}
	}
	return 0, fmt.Errorf("the id %d names no must finding of the latest review; only a must finding is disputed, and aoni review --resolve settles the others in AgentReview", id)
}
