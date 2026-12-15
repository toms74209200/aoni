package change

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseChangedLines(numstat string) (Tally, error) {
	lines := Tally(0)
	for line := range strings.Lines(numstat) {
		added, rest, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		deleted, _, found := strings.Cut(rest, "\t")
		if !found {
			return 0, fmt.Errorf("the line %q of git diff --numstat has no path", line)
		}
		for _, count := range []string{added, deleted} {
			if count == "-" {
				continue
			}
			parsed, err := strconv.ParseUint(count, 10, 31)
			if err != nil {
				return 0, fmt.Errorf("the line %q of git diff --numstat counts no lines: %w", line, err)
			}
			lines += Tally(parsed)
		}
	}
	return lines, nil
}
