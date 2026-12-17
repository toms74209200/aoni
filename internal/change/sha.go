package change

import (
	"fmt"
	"strings"
)

type Sha string

func ParseSha(sha string) (Sha, error) {
	lowered := strings.ToLower(sha)
	if len(lowered) < 7 || strings.Trim(lowered, "0123456789abcdef") != "" {
		return "", fmt.Errorf("%q is not a sha of 7 or more hex digits", sha)
	}
	return Sha(lowered), nil
}
