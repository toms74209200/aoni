package change

import (
	"fmt"
	"strings"
)

type Places struct {
	CommonDir string
	TopLevel  string
}

func ParsePlaces(printed string) (Places, error) {
	lines := strings.Split(strings.TrimSuffix(printed, "\n"), "\n")
	if len(lines) != 2 {
		return Places{}, fmt.Errorf("git did not tell the git directory and the root of the working tree on a line each: %q", printed)
	}
	return Places{CommonDir: lines[0], TopLevel: lines[1]}, nil
}
