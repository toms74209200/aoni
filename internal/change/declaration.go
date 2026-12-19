package change

import "fmt"

//sumtype:decl
type Declaration interface {
	declaration()
}

type Declared struct{}

type Undeclared struct{}

type Unknowable struct {
	Err error
}

func (Declared) declaration()   {}
func (Undeclared) declaration() {}
func (Unknowable) declaration() {}

func declaredRounds(declarations Count, done Declaration) (int, error) {
	rounds, err := entries("rounds declared done", declarations)
	if err != nil {
		return 0, err
	}
	switch d := done.(type) {
	case Declared:
		return rounds + 1, nil
	case Undeclared:
		return rounds, nil
	case Unknowable:
		return 0, fmt.Errorf("cannot read the done record in the ledger: %w", d.Err)
	}
	return 0, fmt.Errorf("the done record in the ledger was not read: %v", done)
}
