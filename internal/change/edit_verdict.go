package change

import (
	"errors"
	"fmt"
)

//sumtype:decl
type EditEntry interface{ editEntry() }

func (EditPass) editEntry()        {}
func (EditFailure) editEntry()     {}
func (EditMisbehavior) editEntry() {}

type EditVerdict struct {
	Code  int
	Cause error
	Entry EditEntry
}

func ParseEditVerdict(edited Edited, outcome Outcome, ceiling Ceiling) (EditVerdict, error) {
	over := []error{}
	switch c := ceiling.(type) {
	case OverCeilings:
		for _, spent := range c.Checks {
			over = append(over, fmt.Errorf("the check %q ran over the time of its size in %d of its latest %d runs, which reaches the stop of its time budget, { violations = %d, runs = %d }", spent.Check, spent.Overruns, spent.Counted, spent.Limit.Violations, spent.Limit.Runs))
		}
		for _, r := range c.Rules {
			over = append(over, errors.New(r.String()))
		}
	case UnderCeilings:
	default:
		return EditVerdict{}, fmt.Errorf("the limits of the edit checks came to no ceiling: %v", ceiling)
	}
	switch o := outcome.(type) {
	case Passed:
		if report := errors.Join(over...); report != nil {
			return EditVerdict{Code: 1, Cause: nil, Entry: EditFailure{Tree: edited.Tree, Report: report.Error()}}, nil
		}
		return EditVerdict{Code: 0, Cause: nil, Entry: EditPass{Tree: edited.Tree}}, nil
	case Failed:
		return EditVerdict{Code: 1, Cause: o.Err, Entry: EditFailure{Tree: edited.Tree, Report: errors.Join(append([]error{o.Err}, over...)...).Error()}}, nil
	case Misbehaved:
		return EditVerdict{Code: 2, Cause: o.Err, Entry: EditMisbehavior{Tree: edited.Tree, Report: errors.Join(append([]error{o.Err}, over...)...).Error()}}, nil
	}
	return EditVerdict{}, fmt.Errorf("the edit checks came to no outcome: %v", outcome)
}
