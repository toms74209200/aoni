package change

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func ParseAlreadyMerged(branch string, created Known, pr PR, pushRemote func() ([]byte, error), pushURL func(string) ([]byte, error), pullRequests func() ([]byte, error)) (Decision, error) {
	push, err := ParsePush(branch, pushRemote, pushURL)
	if err != nil {
		return nil, err
	}
	list, err := pullRequests()
	if err != nil {
		return nil, fmt.Errorf("cannot read the pull request of the branch %q from gh: %w", branch, err)
	}
	var listed []struct {
		State               string `json:"state"`
		IsCrossRepository   bool   `json:"isCrossRepository"`
		HeadRepositoryOwner struct {
			Login string `json:"login"`
		} `json:"headRepositoryOwner"`
		HeadRepository *struct {
			Name string `json:"name"`
		} `json:"headRepository"`
		CreatedAt time.Time `json:"createdAt"`
	}
	if err := json.Unmarshal(list, &listed); err != nil {
		return nil, fmt.Errorf("gh gave no list of pull requests: %w", err)
	}
	for _, pullRequest := range listed {
		counts := !pullRequest.IsCrossRepository
		switch p := push.(type) {
		case PushedTo:
			counts = pullRequest.HeadRepository != nil && strings.EqualFold(pullRequest.HeadRepositoryOwner.Login, p.Owner) && strings.EqualFold(pullRequest.HeadRepository.Name, p.Name)
		case Unpushed:
		}
		if !counts || pullRequest.CreatedAt.Unix() < created.At {
			continue
		}
		switch pullRequest.State {
		case "OPEN", "CLOSED":
		case "MERGED":
			return Settled{State: Merged{By: pr.Approval.By}}, nil
		default:
			return nil, fmt.Errorf("gh gave no pull request: %q is not the state of a pull request", pullRequest.State)
		}
	}
	return Untold{PR: pr}, nil
}
