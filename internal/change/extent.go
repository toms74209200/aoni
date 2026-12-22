package change

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

type Extent struct {
	Lines   Lines
	Commits []CommitID
}

func (e Extent) Judge(placed Placed) Violations {
	var violations Violations
	for _, judged := range placed.judged {
		where := order{finding: judged.finding, stage: stageOutside}
		for _, s := range judged.places {
			inside := false
			switch p := s.place.(type) {
			case FileLine:
				_, inside = e.Lines[p]
			case Commit:
				inside = slices.ContainsFunc(e.Commits, func(commit CommitID) bool {
					return strings.HasPrefix(string(commit), string(p.Sha))
				})
			}
			if inside {
				continue
			}
			shown, err := json.Marshal(s.place)
			if err != nil {
				violations = append(violations, violation{order: where, err: fmt.Errorf("findings[%d].%s[%d] cannot be shown: %w", judged.finding, judged.field, s.index, err)})
				continue
			}
			violations = append(violations, violation{order: where, err: fmt.Errorf("findings[%d].%s[%d] %s is outside the change, which is the lines the diff from the commit the branch was created from to its head adds or removes, and the commits the branch stacked since; a must finding is placed in the change, or names in caused_by the places of the change that cause it", judged.finding, judged.field, s.index, shown)})
		}
	}
	return violations
}
