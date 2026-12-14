package change

import (
	"fmt"
	"strings"
)

type Tree string

func ParseTree(id string) (Tree, error) {
	if len(id) != 40 && len(id) != 64 || strings.Trim(id, "0123456789abcdef") != "" {
		return "", fmt.Errorf("%q is not a hex object id of 40 or 64 digits", id)
	}
	return Tree(id), nil
}
