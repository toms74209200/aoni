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

func ParseEditVerdict(tree Tree, outcome Outcome, exceeded []Exceeded) (EditVerdict, error) {
	over := make([]error, 0, len(exceeded))
	for _, e := range exceeded {
		over = append(over, errors.New(e.String()))
	}
	switch o := outcome.(type) {
	case Passed:
		if report := errors.Join(over...); report != nil {
			return EditVerdict{Code: 1, Cause: nil, Entry: EditFailure{Tree: tree, Report: report.Error()}}, nil
		}
		return EditVerdict{Code: 0, Cause: nil, Entry: EditPass{Tree: tree}}, nil
	case Failed:
		return EditVerdict{Code: 1, Cause: o.Err, Entry: EditFailure{Tree: tree, Report: errors.Join(append([]error{o.Err}, over...)...).Error()}}, nil
	case Misbehaved:
		return EditVerdict{Code: 2, Cause: o.Err, Entry: EditMisbehavior{Tree: tree, Report: errors.Join(append([]error{o.Err}, over...)...).Error()}}, nil
	}
	return EditVerdict{}, fmt.Errorf("the edit checks came to no outcome: %v", outcome)
}
