package change

import (
	"errors"
	"fmt"
	"slices"
)

//sumtype:decl
type CostCheck interface {
	costCheck()
}

type Uncosted struct{}

type CostedBy struct {
	Check Check
}

func (Uncosted) costCheck() {}
func (CostedBy) costCheck() {}

func ParseCostCheck(settings SettingsFile, configured func() ([]Check, error)) (CostCheck, error) {
	var fields struct {
		WorkflowReview struct {
			CostCheck any `toml:"cost-check"`
		} `toml:"workflow-review"`
	}
	if err := settings.decode("state-machine", &fields); err != nil {
		return nil, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.workflow-review] a table: %w", err)
	}
	switch name := fields.WorkflowReview.CostCheck.(type) {
	case nil:
		return Uncosted{}, nil
	case string:
		if name == "" {
			return nil, errors.New("[state-machine.workflow-review] cost-check of .shampoo/settings.toml is empty")
		}
		checks, err := configured()
		if err != nil {
			return nil, err
		}
		at := slices.IndexFunc(checks, func(check Check) bool { return check.Name == name })
		if at < 0 {
			return nil, fmt.Errorf("[state-machine.workflow-review] cost-check %q of .shampoo/settings.toml names no check of .shampoo/checks/", name)
		}
		return CostedBy{Check: checks[at]}, nil
	}
	return nil, errors.New("[state-machine.workflow-review] cost-check of .shampoo/settings.toml is not a string")
}
