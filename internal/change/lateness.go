package change

import (
	"fmt"
	"slices"
)

type Lateness struct {
	since  Extent
	before Extent
}

func ParseLateness(since string, before string) (Lateness, error) {
	added, err := ParseExtent(since, "")
	if err != nil {
		return Lateness{}, err
	}
	removed, err := ParseExtent(before, "")
	if err != nil {
		return Lateness{}, err
	}
	return Lateness{since: added, before: removed}, nil
}

func (l Lateness) Judge(review Review) error {
	for i, finding := range review.Findings {
		must, isMust := finding.(Must)
		if !isMust {
			continue
		}
		switch must.Repeats.(type) {
		case RepeatsUndisputed, RepeatsDisputed:
			continue
		case RepeatsNothing:
		}
		judged, field := must.At, "at"
		if len(must.CausedBy) > 0 {
			judged, field = must.CausedBy, "caused_by"
		}
		touched := slices.ContainsFunc(judged, func(place Place) bool {
			switch p := place.(type) {
			case FileLine:
				switch p.Side.(type) {
				case NewSide:
					_, added := l.since.lines[p]
					return added
				case OldSide:
					_, removed := l.before.lines[p]
					return !removed
				}
			case Commit:
				return true
			}
			return false
		})
		if !touched {
			return fmt.Errorf("findings[%d].%s is late: none of its places is touched by the change since the latest review, which is the lines the diff from the tree the latest review recorded to the tree of the branch head adds, the lines it removes that were in the file when the branch was created, and the commits of the change; a must finding is found in the round its place is shown, or names in repeats the must finding of the latest review it finds left unfixed", i, field)
		}
	}
	return nil
}
