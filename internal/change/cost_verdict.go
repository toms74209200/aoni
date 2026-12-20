package change

import "fmt"

//sumtype:decl
type CostVerdict interface {
	IsZero() bool
	costVerdict()
}

type Cheap struct{}

type Costly struct {
	Change string `json:"change"`
	Check  string `json:"check"`
	Output string `json:"output"`
}

func (Cheap) costVerdict()  {}
func (Costly) costVerdict() {}

func (Cheap) IsZero() bool {
	return true
}

func (Costly) IsZero() bool {
	return false
}

func ParseCostVerdict(cost CostCheck, branch string, run func(Command) (Exited, error)) (CostVerdict, error) {
	switch c := cost.(type) {
	case CostedBy:
		exited, err := run(c.Check.Command)
		if err != nil {
			return nil, fmt.Errorf("cannot run the cost check %q: %w", c.Check.Name, err)
		}
		switch exited.Code {
		case 0:
			return Cheap{}, nil
		case 1:
			return Costly{Change: branch, Check: c.Check.Name, Output: string(exited.Output)}, nil
		}
		return nil, fmt.Errorf("the cost check %q exited %d, which is neither 0 nor 1, so it judged nothing of the change; the change stays Merged, and aoni next runs the check again once it is repaired:\n%s", c.Check.Name, exited.Code, exited.Output)
	case Uncosted:
	}
	return Cheap{}, nil
}
