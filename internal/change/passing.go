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
	return RoundPassed{}, nil
}

func settle(reviewed Saw, round Round, rounds int, questions int, answers int, headTree func() (string, error)) (Passing, Progress, error) {
	switch s := reviewed.(type) {
	case Kept:
		advanced, err := progressOf(rounds, round+1, questions, answers)
		if err != nil {
			return nil, nil, err
		}
		passing, err := passingAt(s.Tree, advanced, headTree)
		if err != nil {
			return nil, nil, err
		}
		switch passing.(type) {
		case RoundHeld:
			return passing, Finished{}, nil
		case RoundPassed:
			return passing, advanced, nil
		}
		return nil, nil, fmt.Errorf("the round reaches no passing: %v", passing)
	case Unkept:
		unadvanced, err := progressOf(rounds, round, questions, answers)
		return RoundHeld{}, unadvanced, err
	}
	return nil, nil, fmt.Errorf("the review saw no tree: %v", reviewed)
}
