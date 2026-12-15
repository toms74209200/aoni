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
	Commits []CommitID
}

type ClosedPullRequest struct {
	Commits []CommitID
}

type MergedPullRequest struct{}

type NoPullRequest struct{}

func (OpenPullRequest) pullRequest()   {}
func (ClosedPullRequest) pullRequest() {}
func (MergedPullRequest) pullRequest() {}

func (NoPullRequest) countedPullRequest()     {}
func (OpenPullRequest) countedPullRequest()   {}
func (ClosedPullRequest) countedPullRequest() {}

func ParsePullRequest(state string, commits []CommitID) (PullRequest, error) {
	switch state {
	case "OPEN":
		return OpenPullRequest{Commits: commits}, nil
	case "CLOSED":
		return ClosedPullRequest{Commits: commits}, nil
	case "MERGED":
		return MergedPullRequest{}, nil
	}
	return nil, fmt.Errorf("%q is not the state of a pull request", state)
}
