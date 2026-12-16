package change

import "fmt"

//sumtype:decl
type Passing interface {
	passing()
}

type RoundHeld struct{}

type RoundPassed struct {
	Progress Progress
}

func (RoundHeld) passing()   {}
func (RoundPassed) passing() {}

func passingAt(tree Tree, advanced Progress, headTree func() (string, error)) (Passing, error) {
	switch advanced.(type) {
	case Working:
		id, err := headTree()
		if err != nil {
			return nil, fmt.Errorf("cannot read the tree of the branch head: %w", err)
		}
		head, err := ParseTree(id)
		if err != nil {
			return nil, fmt.Errorf("git gave no tree of the branch head: %w", err)
		}
		if head == tree {
			return RoundHeld{}, nil
		}
	case Asked, Finished:
	}
	return RoundPassed{Progress: advanced}, nil
}
