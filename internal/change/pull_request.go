package change

import (
	"fmt"
	"time"
)

//sumtype:decl
type PullRequest interface {
	pullRequest()
}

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

type MergedPullRequest struct{}

type NoPullRequest struct{}

func (OpenPullRequest) pullRequest()   {}
func (ClosedPullRequest) pullRequest() {}
func (MergedPullRequest) pullRequest() {}

func (NoPullRequest) countedPullRequest()     {}
func (OpenPullRequest) countedPullRequest()   {}
func (ClosedPullRequest) countedPullRequest() {}

func ParsePullRequest(state string, number PullRequestNumber, commits []CommitID, latest time.Time, changed Changed, mergeability Mergeability, requested []string, author string, opened time.Time) (PullRequest, error) {
	switch state {
	case "OPEN":
		return OpenPullRequest{Number: number, Commits: commits, Latest: latest, Changed: changed, Mergeability: mergeability, Requested: requested, Author: author, Opened: opened}, nil
	case "CLOSED":
		return ClosedPullRequest{Number: number, Commits: commits, Latest: latest, Changed: changed, Requested: requested, Author: author, Opened: opened}, nil
	case "MERGED":
		return MergedPullRequest{}, nil
	}
	return nil, fmt.Errorf("%q is not the state of a pull request", state)
}
