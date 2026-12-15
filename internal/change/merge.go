package change

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func ParseMerge(approval Approval, created Known, push Push, headCommit func() (string, error), workflows func() ([]WorkflowFile, error), runs func() ([]byte, error), list []byte) (State, error) {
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
			OID string `json:"oid"`
		} `json:"commits"`
		BaseRefName string `json:"baseRefName"`
		Files       []struct {
			Path string `json:"path"`
		} `json:"files"`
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
		for _, commit := range pullRequest.Commits {
			oid, err := ParseCommitID(commit.OID)
			if err != nil {
				return nil, fmt.Errorf("gh gave no commit of a pull request: %w", err)
			}
			commits = append(commits, oid)
		}
		changed := Changed{Base: pullRequest.BaseRefName, Paths: make([]string, 0, len(pullRequest.Files))}
		for _, file := range pullRequest.Files {
			changed.Paths = append(changed.Paths, file.Path)
		}
		parsed, err := ParsePullRequest(pullRequest.State, commits, changed)
		if err != nil {
			return nil, fmt.Errorf("gh gave no pull request: %w", err)
		}
		switch p := parsed.(type) {
		case MergedPullRequest:
			return Merged{}, nil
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
	switch c := counted.(type) {
	case NoPullRequest:
		return PR{Approval: approval, Action: OpenPR{}}, nil
	case OpenPullRequest:
		commits, changed = c.Commits, c.Changed
	case ClosedPullRequest:
		commits, changed = c.Commits, c.Changed
	}
	id, err := headCommit()
	if err != nil {
		return nil, fmt.Errorf("cannot read the commit of the branch head: %w", err)
	}
	head, err := ParseCommitID(id)
	if err != nil {
		return nil, fmt.Errorf("git gave no commit of the branch head: %w", err)
	}
	for _, commit := range commits {
		if commit == head {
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
			return ParseWorkflowRuns(approval, expected, commits, runList)
		}
	}
	return PR{Approval: approval, Action: OpenPR{}}, nil
}
