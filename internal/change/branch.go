package change

import (
	"errors"
	"strings"
)

type Branch string

func ParseBranch(output []byte) (Branch, error) {
	name := strings.TrimSuffix(string(output), "\n")
	if name == "" {
		return "", errors.New("no branch is checked out")
	}
	return Branch(name), nil
}
