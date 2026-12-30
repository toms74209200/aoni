package change

import (
	"fmt"
	"strconv"
	"strings"
)

type ChangedLines struct {
	Added   Tally `json:"added"`
	Deleted Tally `json:"deleted"`
}

func ParseChangedLines(numstat string) (ChangedLines, error) {
	lines := ChangedLines{}
	for line := range strings.Lines(numstat) {
		added, rest, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		deleted, _, found := strings.Cut(rest, "\t")
		if !found {
			return ChangedLines{}, fmt.Errorf("the line %q of git diff --numstat has no path", line)
		}
		for _, side := range []struct {
			count string
			lines *Tally
		}{{added, &lines.Added}, {deleted, &lines.Deleted}} {
			if side.count == "-" {
				continue
			}
			parsed, err := strconv.ParseUint(side.count, 10, 31)
			if err != nil {
				return ChangedLines{}, fmt.Errorf("the line %q of git diff --numstat counts no lines: %w", line, err)
			}
			*side.lines += Tally(parsed)
		}
	}
	return lines, nil
}
