package change

import (
	"encoding/json"
	"fmt"
)

func ParseMerge(approved PR, list []byte) (State, error) {
	var pullRequests []struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(list, &pullRequests); err != nil {
		return nil, fmt.Errorf("gh gave no list of pull requests: %w", err)
	}
	for _, pullRequest := range pullRequests {
		if pullRequest.State == "MERGED" {
			return Merged{}, nil
		}
	}
	return approved, nil
}
