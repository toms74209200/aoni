package change

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func ParseMerge(approved PR, created Known, push Push, list []byte) (State, error) {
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
	}
	if err := json.Unmarshal(list, &pullRequests); err != nil {
		return nil, fmt.Errorf("gh gave no list of pull requests: %w", err)
	}
	for _, pullRequest := range pullRequests {
		counts := !pullRequest.IsCrossRepository
		switch p := push.(type) {
		case PushedTo:
			counts = pullRequest.HeadRepository != nil && strings.EqualFold(pullRequest.HeadRepositoryOwner.Login, p.Owner) && strings.EqualFold(pullRequest.HeadRepository.Name, p.Name)
		case Unpushed:
		}
		if pullRequest.State == "MERGED" && counts && pullRequest.CreatedAt.Unix() >= created.At {
			return Merged{}, nil
		}
	}
	return approved, nil
}
