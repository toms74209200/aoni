package change

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

//sumtype:decl
type Decision interface {
	decision()
}

type Settled struct {
	State State
}

type MergeNow struct {
	Number PullRequestNumber
}

type Waiting struct {
	Approval Approval
	Since    time.Time
}

func (Settled) decision()  {}
func (MergeNow) decision() {}
func (Waiting) decision()  {}

func ParseMerge(approval Approval, created Known, push Push, headCommit func() (string, error), workflows func() ([]WorkflowFile, error), runs func() ([]byte, error), list []byte) (Decision, error) {
	var pullRequests []struct {
		State               string `json:"state"`
		IsCrossRepository   bool   `json:"isCrossRepository"`
		HeadRepositoryOwner struct {
			Login string `json:"login"`
		} `json:"headRepositoryOwner"`
		HeadRepository *struct {
			Name string `json:"name"`
		} `json:"headRepository"`
		CreatedAt time.Time `json:"createdAt"`
		Commits   []struct {
			OID           string    `json:"oid"`
			CommittedDate time.Time `json:"committedDate"`
		} `json:"commits"`
		BaseRefName string `json:"baseRefName"`
		Files       []struct {
			Path string `json:"path"`
		} `json:"files"`
		Number    PullRequestNumber `json:"number"`
		Mergeable string            `json:"mergeable"`
	}
	if err := json.Unmarshal(list, &pullRequests); err != nil {
		return nil, fmt.Errorf("gh gave no list of pull requests: %w", err)
	}
	var counted CountedPullRequest = NoPullRequest{}
	for _, pullRequest := range pullRequests {
		counts := !pullRequest.IsCrossRepository
		switch p := push.(type) {
		case PushedTo:
			counts = pullRequest.HeadRepository != nil && strings.EqualFold(pullRequest.HeadRepositoryOwner.Login, p.Owner) && strings.EqualFold(pullRequest.HeadRepository.Name, p.Name)
		case Unpushed:
		}
		if !counts || pullRequest.CreatedAt.Unix() < created.At {
			continue
		}
		commits := make([]CommitID, 0, len(pullRequest.Commits))
		var latest time.Time
		for _, commit := range pullRequest.Commits {
			oid, err := ParseCommitID(commit.OID)
			if err != nil {
				return nil, fmt.Errorf("gh gave no commit of a pull request: %w", err)
			}
			commits = append(commits, oid)
			latest = commit.CommittedDate
		}
		changed := Changed{Base: pullRequest.BaseRefName, Paths: make([]string, 0, len(pullRequest.Files))}
		for _, file := range pullRequest.Files {
			changed.Paths = append(changed.Paths, file.Path)
		}
		mergeability, err := ParseMergeable(pullRequest.Mergeable)
		if err != nil {
			return nil, fmt.Errorf("gh gave no pull request: %w", err)
		}
		parsed, err := ParsePullRequest(pullRequest.State, pullRequest.Number, commits, latest, changed, mergeability)
		if err != nil {
			return nil, fmt.Errorf("gh gave no pull request: %w", err)
		}
		switch p := parsed.(type) {
		case MergedPullRequest:
			return Settled{State: Merged{Approval: approval}}, nil
		case OpenPullRequest:
			if _, open := counted.(OpenPullRequest); !open {
				counted = p
			}
		case ClosedPullRequest:
			if _, none := counted.(NoPullRequest); none {
				counted = p
			}
		}
	}
	var commits []CommitID
	var changed Changed
	failed := func(c ChecksFailed) Fault { return c }
	var passed Decision
	var pending Decision
	switch c := counted.(type) {
	case NoPullRequest:
		return Settled{State: PR{Approval: approval, Action: OpenPR{}}}, nil
	case OpenPullRequest:
		commits, changed = c.Commits, c.Changed
		waiting := Waiting{Approval: approval, Since: c.Latest}
		switch c.Mergeability.(type) {
		case Mergeable:
			passed, pending = MergeNow{Number: c.Number}, waiting
		case Conflicting:
			back := Settled{State: Failing{Fault: Conflicted{Base: c.Changed.Base, Failures: []Failure{}}}}
			failed = func(f ChecksFailed) Fault {
				return Conflicted{Base: c.Changed.Base, Failures: append([]Failure{f.First}, f.Rest...)}
			}
			passed, pending = back, back
		case MergeUnknown:
			passed, pending = waiting, waiting
		}
	case ClosedPullRequest:
		commits, changed, passed, pending = c.Commits, c.Changed, Settled{State: PR{Approval: approval, Action: Wait{}}}, Waiting{Approval: approval, Since: c.Latest}
	}
	id, err := headCommit()
	if err != nil {
		return nil, fmt.Errorf("cannot read the commit of the branch head: %w", err)
	}
	head, err := ParseCommitID(id)
	if err != nil {
		return nil, fmt.Errorf("git gave no commit of the branch head: %w", err)
	}
	switch slices.Index(commits, head) {
	case -1:
		return Settled{State: PR{Approval: approval, Action: OpenPR{}}}, nil
	case len(commits) - 1:
	default:
		return Settled{State: Overtaken{}}, nil
	}
	files, err := workflows()
	if err != nil {
		return nil, fmt.Errorf("cannot read the workflows: %w", err)
	}
	expected, err := ParseWorkflows(files, changed)
	if err != nil {
		return nil, err
	}
	runList, err := runs()
	if err != nil {
		return nil, fmt.Errorf("cannot read the runs of the branch: %w", err)
	}
	checks, err := ParseWorkflowRuns(expected, commits, runList)
	if err != nil {
		return nil, err
	}
	switch c := checks.(type) {
	case ChecksFailed:
		return Settled{State: Failing{Fault: failed(c)}}, nil
	case ChecksPending:
		return pending, nil
	case ChecksPassed:
	}
	return passed, nil
}

func (w Waiting) Within(branch string, now time.Time, limit MaxWait) error {
	if now.Sub(w.Since) >= time.Duration(limit) {
		return fmt.Errorf("%s has waited for its checks since %s, longer than [orchestrator] max-wait-minutes (%d)", branch, w.Since.Format(time.RFC3339), time.Duration(limit)/time.Minute)
	}
	return nil
}
