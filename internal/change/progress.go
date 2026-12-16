package change

import "fmt"

//sumtype:decl
type Progress interface {
	progress()
}

type Working struct{}

type Asked struct{}

type Finished struct{}

func (Working) progress()  {}
func (Asked) progress()    {}
func (Finished) progress() {}

func progressOf(rounds int, round Round, questions int, answers int) (Progress, error) {
	switch rounds - int(round) {
	case 0:
		switch questions - answers {
		case 0:
			return Working{}, nil
		case 1:
			return Asked{}, nil
		}
		return nil, fmt.Errorf("the ledger is broken: it holds %d questions but %d answers", questions, answers)
	case 1:
		if questions != answers {
			return nil, fmt.Errorf("the ledger is broken: it records the work done with %d questions but %d answers", questions, answers)
		}
		return Finished{}, nil
	}
	return nil, fmt.Errorf("the ledger is broken: it records the work done in %d rounds but %d reviews sending it back", rounds, round)
}
