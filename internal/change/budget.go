package change

import (
	"errors"
	"fmt"

	"github.com/BurntSushi/toml"
)

type Budget int

type FailedRun int

//sumtype:decl
type Charge interface {
	charge()
}

type Charged struct {
	Failure FailedRun
}

type Spent struct{}

func (Charged) charge() {}
func (Spent) charge()   {}

func ParseBudget(settings []byte) (Budget, error) {
	var fields struct {
		StateMachine struct {
			HarnessRepair struct {
				MaxFailedAttempts any `toml:"max-failed-attempts"`
			} `toml:"harness-repair"`
		} `toml:"state-machine"`
	}
	fields.StateMachine.HarnessRepair.MaxFailedAttempts = int64(3)
	if _, err := toml.Decode(string(settings), &fields); err != nil {
		return 0, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.harness-repair] a table: %w", err)
	}
	attempts, integer := fields.StateMachine.HarnessRepair.MaxFailedAttempts.(int64)
	if !integer {
		return 0, errors.New("[state-machine.harness-repair] max-failed-attempts of .shampoo/settings.toml is not an integer")
	}
	if attempts < 0 {
		return 0, fmt.Errorf("[state-machine.harness-repair] max-failed-attempts %d of .shampoo/settings.toml is negative", attempts)
	}
	return Budget(attempts), nil
}

func ParseCharge(failures Count, budget Budget) (Charge, error) {
	failed, err := entries("failed runs", failures)
	if err != nil {
		return nil, err
	}
	if failed < int(budget) {
		return Charged{Failure: FailedRun(failed)}, nil
	}
	return Spent{}, nil
}
