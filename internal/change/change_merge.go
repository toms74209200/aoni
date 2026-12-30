package change

type PullRequestMerge struct {
	Seen     Instant
	Number   PullRequestNumber
	Opened   Instant
	Approval Approver
	Merging  Merging
}

//sumtype:decl
type Merging interface {
	merging()
}

type MergeFound struct{}

type MergeMade struct {
	Approvals Approvals
}

type ChangeMerge struct {
	PullRequestMerge
	Lines ChangedLines
}

func (MergeFound) merging() {}
func (MergeMade) merging()  {}

func (m ChangeMerge) Happenings(Course) []Happening {
	return []Happening{m}
}
