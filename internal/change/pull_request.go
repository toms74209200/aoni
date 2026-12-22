package change

import "time"

//sumtype:decl
type CountedPullRequest interface {
	countedPullRequest()
}

type OpenPullRequest struct {
	Number       PullRequestNumber
	Commits      []CommitID
	Latest       time.Time
	Changed      Changed
	Mergeability Mergeability
	Requested    []string
	Author       string
	Opened       time.Time
}

type ClosedPullRequest struct {
	Number    PullRequestNumber
	Commits   []CommitID
	Latest    time.Time
	Changed   Changed
	Requested []string
	Author    string
	Opened    time.Time
}

type Changed struct {
	Base  string
	Paths []string
}

type PullRequestNumber int

type NoPullRequest struct{}

func (NoPullRequest) countedPullRequest()     {}
func (OpenPullRequest) countedPullRequest()   {}
func (ClosedPullRequest) countedPullRequest() {}
