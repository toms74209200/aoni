package change

import (
	"fmt"
	"strings"
)

type CommitID string

func ParseCommitID(id string) (CommitID, error) {
	if len(id) != 40 && len(id) != 64 || strings.Trim(id, "0123456789abcdef") != "" {
		return "", fmt.Errorf("%q is not a hex object id of 40 or 64 digits", id)
	}
	return CommitID(id), nil
}
