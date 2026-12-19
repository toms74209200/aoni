package change

import (
	"fmt"
	"reflect"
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

func ParseBudget(settings SettingsFile, table string, fallback int64) (Budget, error) {
	type failedAttempts struct {
		MaxFailedAttempts any `toml:"max-failed-attempts"`
	}
	fields := reflect.New(reflect.StructOf([]reflect.StructField{{Name: "Table", Type: reflect.TypeFor[failedAttempts](), Tag: reflect.StructTag(fmt.Sprintf("toml:%q", table))}}))
	fields.Elem().Field(0).Set(reflect.ValueOf(failedAttempts{MaxFailedAttempts: fallback}))
	if err := settings.decode("state-machine", fields.Interface()); err != nil {
		return 0, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.%s] a table: %w", table, err)
	}
	attempts, integer := fields.Elem().Field(0).Interface().(failedAttempts).MaxFailedAttempts.(int64)
	if !integer {
		return 0, fmt.Errorf("[state-machine.%s] max-failed-attempts of .shampoo/settings.toml is not an integer", table)
	}
	if attempts < 0 {
		return 0, fmt.Errorf("[state-machine.%s] max-failed-attempts %d of .shampoo/settings.toml is negative", table, attempts)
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
