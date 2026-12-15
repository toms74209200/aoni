package change

import (
	"encoding/json"
	"fmt"
	"time"
)

func ParseMerge(approved PR, created Known, list []byte) (State, error) {
	var pullRequests []struct {
		State             string    `json:"state"`
		IsCrossRepository bool      `json:"isCrossRepository"`
		CreatedAt         time.Time `json:"createdAt"`
	}
	if err := json.Unmarshal(list, &pullRequests); err != nil {
		return nil, fmt.Errorf("gh gave no list of pull requests: %w", err)
	}
	for _, pullRequest := range pullRequests {
		if pullRequest.State == "MERGED" && !pullRequest.IsCrossRepository && pullRequest.CreatedAt.Unix() >= created.At {
			return Merged{}, nil
		}
	}
	return approved, nil
}
