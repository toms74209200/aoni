package change

import "fmt"

//sumtype:decl
type PullRequest interface {
	pullRequest()
}

//sumtype:decl
type CountedPullRequest interface {
	countedPullRequest()
}

type OpenPullRequest struct {
	Number  PullRequestNumber
	Commits []CommitID
	Changed Changed
}

type ClosedPullRequest struct {
	Commits []CommitID
	Changed Changed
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

func ParsePullRequest(state string, number PullRequestNumber, commits []CommitID, changed Changed) (PullRequest, error) {
	switch state {
	case "OPEN":
		return OpenPullRequest{Number: number, Commits: commits, Changed: changed}, nil
	case "CLOSED":
		return ClosedPullRequest{Commits: commits, Changed: changed}, nil
	case "MERGED":
		return MergedPullRequest{}, nil
	}
	return nil, fmt.Errorf("%q is not the state of a pull request", state)
}
