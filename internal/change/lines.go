package change

import (
	"fmt"
	"strconv"
	"strings"
)

type Lines map[FileLine]struct{}

func parseLines(diff string) (Lines, error) {
	changed := Lines{}
	paths := map[string]string{"--- ": "a/", "+++ ": "b/"}
	named := map[string]string{}
	left := 0
	for raw := range strings.Lines(diff) {
		line := strings.TrimSuffix(raw, "\n")
		if left > 0 {
			if !strings.HasPrefix(line, `\`) {
				left--
			}
			continue
		}
		marker := line[:min(len(line), 4)]
		if prefix, header := paths[marker]; header {
			path := strings.TrimSuffix(line[4:], "\t")
			if strings.HasPrefix(path, `"`) {
				unquoted, err := strconv.Unquote(path)
				if err != nil {
					return nil, fmt.Errorf("the line %q of git diff names no path: %w", line, err)
				}
				path = unquoted
			}
			named[marker] = strings.TrimPrefix(path, prefix)
			continue
		}
		if !strings.HasPrefix(line, "@@ ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			return nil, fmt.Errorf("the hunk header %q of git diff has no ranges", line)
		}
		for _, side := range []struct {
			text   string
			marker string
			sign   string
			side   Side
		}{{text: fields[1], marker: "--- ", sign: "-", side: OldSide{}}, {text: fields[2], marker: "+++ ", sign: "+", side: NewSide{}}} {
			lines, given := strings.CutPrefix(side.text, side.sign)
			if !given {
				return nil, fmt.Errorf("the hunk header %q of git diff has no range %q", line, side.sign)
			}
			first, count, counted := strings.Cut(lines, ",")
			if !counted {
				count = "1"
			}
			start, err := strconv.ParseUint(first, 10, 31)
			if err != nil {
				return nil, fmt.Errorf("the hunk header %q of git diff starts at no line: %w", line, err)
			}
			length, err := strconv.ParseUint(count, 10, 31)
			if err != nil {
				return nil, fmt.Errorf("the hunk header %q of git diff counts no lines: %w", line, err)
			}
			for at := start; at < start+length; at++ {
				changed[FileLine{File: named[side.marker], Line: int(at), Side: side.side}] = struct{}{}
			}
			left += int(length)
		}
	}
	return changed, nil
}
