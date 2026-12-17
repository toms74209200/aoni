package change

import "fmt"

//sumtype:decl
type EditEntry interface{ editEntry() }

type Unentered struct{}

func (EditPass) editEntry()    {}
func (EditFailure) editEntry() {}
func (Unentered) editEntry()   {}

type EditVerdict struct {
	Code  int
	Cause error
	Entry EditEntry
}

func ParseEditVerdict(tree Tree, outcome Outcome) (EditVerdict, error) {
	switch o := outcome.(type) {
	case Passed:
		return EditVerdict{Code: 0, Cause: nil, Entry: EditPass{Tree: tree}}, nil
	case Failed:
		return EditVerdict{Code: 1, Cause: o.Err, Entry: EditFailure{Tree: tree, Report: o.Err.Error()}}, nil
	case Misbehaved:
		return EditVerdict{Code: 2, Cause: o.Err, Entry: Unentered{}}, nil
	}
	return EditVerdict{}, fmt.Errorf("the edit checks came to no outcome: %v", outcome)
}
