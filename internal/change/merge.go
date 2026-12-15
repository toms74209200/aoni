package change

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func ParseMerge(approval Approval, created Known, push Push, headCommit func() (string, error), list []byte) (State, error) {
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
	}
	if err := json.Unmarshal(list, &pullRequests); err != nil {
		return nil, fmt.Errorf("gh gave no list of pull requests: %w", err)
	}
	counted := -1
	for i, pullRequest := range pullRequests {
		counts := !pullRequest.IsCrossRepository
		switch p := push.(type) {
		case PushedTo:
			counts = pullRequest.HeadRepository != nil && strings.EqualFold(pullRequest.HeadRepositoryOwner.Login, p.Owner) && strings.EqualFold(pullRequest.HeadRepository.Name, p.Name)
		case Unpushed:
		}
		if !counts || pullRequest.CreatedAt.Unix() < created.At {
			continue
		}
		if pullRequest.State == "MERGED" {
			return Merged{}, nil
		}
		if counted < 0 || pullRequest.State == "OPEN" && pullRequests[counted].State != "OPEN" {
			counted = i
		}
	}
	if counted < 0 {
		return PR{Approval: approval, Action: OpenPR{}}, nil
	}
	id, err := headCommit()
	if err != nil {
		return nil, fmt.Errorf("cannot read the commit of the branch head: %w", err)
	}
	head, err := ParseCommitID(id)
	if err != nil {
		return nil, fmt.Errorf("git gave no commit of the branch head: %w", err)
	}
	for _, commit := range pullRequests[counted].Commits {
		oid, err := ParseCommitID(commit.OID)
		if err != nil {
			return nil, fmt.Errorf("gh gave no commit of a pull request: %w", err)
		}
		if oid == head {
			return PR{Approval: approval, Action: Wait{}}, nil
		}
	}
	return PR{Approval: approval, Action: OpenPR{}}, nil
}
