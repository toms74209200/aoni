package change

import "slices"

//sumtype:decl
type Readiness interface{ readiness() }

type Ready struct{}

type SkippedCheck struct {
	Check  string
	Failed string
}

func (Ready) readiness()        {}
func (SkippedCheck) readiness() {}

func ParseReadiness(check Check, judged []Judged) Readiness {
	blamed := slices.Clone(check.Needs)
	for _, judging := range judged {
		switch j := judging.(type) {
		case SkippedCheck:
			if slices.Contains(check.Needs, j.Check) {
				blamed = append(blamed, j.Failed)
			}
		case DefaultJudged, ExitJudged, CommandJudged, UnwrittenJudged:
		}
	}
	for _, judging := range judged {
		var name string
		switch j := judging.(type) {
		case DefaultJudged:
			name = j.Check
		case ExitJudged:
			name = j.Check
		case CommandJudged:
			name = j.Check
		case UnwrittenJudged:
			name = j.Check
		case SkippedCheck:
			continue
		}
		if !slices.Contains(blamed, name) {
			continue
		}
		switch ParseRuns([]Judged{judging}).(type) {
		case Failed, Misbehaved:
			return SkippedCheck{Check: check.Name, Failed: name}
		case Passed:
		}
	}
	return Ready{}
}
