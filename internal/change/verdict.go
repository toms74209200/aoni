package change

import "fmt"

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

type Unreviewed struct{}

type SentBack struct{}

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
