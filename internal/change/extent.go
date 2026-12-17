package change

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Extent struct {
	lines   map[FileLine]struct{}
	commits []CommitID
}

func ParseExtent(diff string, subjects string) (Extent, error) {
	extent := Extent{lines: map[FileLine]struct{}{}}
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
					return Extent{}, fmt.Errorf("the line %q of git diff names no path: %w", line, err)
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
			return Extent{}, fmt.Errorf("the hunk header %q of git diff has no ranges", line)
		}
		for _, side := range []struct {
			text   string
			marker string
			sign   string
			side   Side
		}{{text: fields[1], marker: "--- ", sign: "-", side: OldSide{}}, {text: fields[2], marker: "+++ ", sign: "+", side: NewSide{}}} {
			lines, given := strings.CutPrefix(side.text, side.sign)
			if !given {
				return Extent{}, fmt.Errorf("the hunk header %q of git diff has no range %q", line, side.sign)
			}
			first, count, counted := strings.Cut(lines, ",")
			if !counted {
				count = "1"
			}
			start, err := strconv.ParseUint(first, 10, 31)
			if err != nil {
				return Extent{}, fmt.Errorf("the hunk header %q of git diff starts at no line: %w", line, err)
			}
			length, err := strconv.ParseUint(count, 10, 31)
			if err != nil {
				return Extent{}, fmt.Errorf("the hunk header %q of git diff counts no lines: %w", line, err)
			}
			for at := start; at < start+length; at++ {
				extent.lines[FileLine{File: named[side.marker], Line: int(at), Side: side.side}] = struct{}{}
			}
			left += int(length)
		}
	}
	for line := range strings.Lines(subjects) {
		hash, _, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		commit, err := ParseCommitID(hash)
		if err != nil {
			return Extent{}, fmt.Errorf("the line %q of git log names no commit: %w", line, err)
		}
		extent.commits = append(extent.commits, commit)
	}
	return extent, nil
}

func (e Extent) Judge(review Review) error {
	for i, finding := range review.Findings {
		must, isMust := finding.(Must)
		if !isMust {
			continue
		}
		judged, field := must.At, "at"
		if len(must.CausedBy) > 0 {
			judged, field = must.CausedBy, "caused_by"
		}
		for j, place := range judged {
			inside := false
			switch p := place.(type) {
			case FileLine:
				_, inside = e.lines[p]
			case Commit:
				abbreviation := strings.ToLower(p.Sha)
				inside = len(abbreviation) >= 4 && slices.ContainsFunc(e.commits, func(commit CommitID) bool {
					return strings.HasPrefix(string(commit), abbreviation)
				})
			}
			if inside {
				continue
			}
			shown, err := json.Marshal(place)
			if err != nil {
				return fmt.Errorf("findings[%d].%s[%d] cannot be shown: %w", i, field, j, err)
			}
			return fmt.Errorf("findings[%d].%s[%d] %s is outside the change, which is the lines the diff from the commit the branch was created from to its head adds or removes, and the commits the branch stacked since; a must finding is placed in the change, or names in caused_by the places of the change that cause it", i, field, j, shown)
		}
	}
	return nil
}
