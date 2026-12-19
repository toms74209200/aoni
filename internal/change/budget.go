package change

import (
	"cmp"
	"fmt"
)

type Budget int

type BudgetTable struct {
	name string
}

var (
	HarnessRepairAttempts  = BudgetTable{name: "harness-repair"}
	ReviewAttempts         = BudgetTable{name: "review"}
	WorkflowReviewAttempts = BudgetTable{name: "workflow-review"}
)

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

func ParseBudget(settings SettingsFile, table BudgetTable, fallback int64) (Budget, error) {
	var machine any = map[string]any{}
	if err := settings.decode("state-machine", &machine); err != nil {
		return 0, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.%s] a table: %w", table.name, err)
	}
	tables, isTable := machine.(map[string]any)
	fields, isFields := cmp.Or(tables[table.name], any(map[string]any{})).(map[string]any)
	if !isTable || !isFields {
		return 0, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.%s] a table", table.name)
	}
	attempts, integer := cmp.Or(fields["max-failed-attempts"], any(fallback)).(int64)
	if !integer {
		return 0, fmt.Errorf("[state-machine.%s] max-failed-attempts of .shampoo/settings.toml is not an integer", table.name)
	}
	if attempts < 0 {
		return 0, fmt.Errorf("[state-machine.%s] max-failed-attempts %d of .shampoo/settings.toml is negative", table.name, attempts)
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
