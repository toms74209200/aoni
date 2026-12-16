package change

import "fmt"

//sumtype:decl
type Passing interface {
	passing()
}

type RoundHeld struct{}

type RoundPassed struct{}

func (RoundHeld) passing()   {}
func (RoundPassed) passing() {}

func passingAt(tree Tree, progress Progress, headTree func() (string, error)) (Passing, error) {
	switch progress.(type) {
	case Asked, Finished:
		return RoundPassed{}, nil
	case Working:
	}
	id, err := headTree()
	if err != nil {
		return nil, fmt.Errorf("cannot read the tree of the branch head: %w", err)
	}
	head, err := ParseTree(id)
	if err != nil {
		return nil, fmt.Errorf("git gave no tree of the branch head: %w", err)
	}
	if head != tree {
		return RoundPassed{}, nil
	}
	return RoundHeld{}, nil
}
