package change

import (
	"errors"
	"fmt"
	"time"
)

type Settings struct {
	Merge        MergeMethod
	MaxWait      MaxWait
	Requirements map[string]any
}

type MaxWait time.Duration

func ParseSettings(settings SettingsFile) (Settings, error) {
	var fields struct {
		Orchestrator struct {
			Merge   string `toml:"merge"`
			MaxWait any    `toml:"max-wait-minutes"`
		}
		StateMachine struct{ Review struct{ Requirements any } }
	}
	fields.Orchestrator.Merge = "merge"
	fields.Orchestrator.MaxWait = int64(60)
	fields.StateMachine.Review.Requirements = map[string]any(nil)
	keyed := []struct {
		key  settingsKey
		into any
	}{{key: "orchestrator", into: &fields.Orchestrator}, {key: "state-machine", into: &fields.StateMachine}}
	for _, k := range keyed {
		if err := settings.decode(k.key, k.into); err != nil {
			return Settings{}, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [orchestrator] a table and its merge a string, and [state-machine.review] a table: %w", err)
		}
	}
	method, known := map[string]MergeMethod{"merge": MergeCommit{}, "squash": SquashMerge{}, "rebase": RebaseMerge{}}[fields.Orchestrator.Merge]
	if !known {
		return Settings{}, fmt.Errorf("[orchestrator] merge %q of .shampoo/settings.toml is not merge, squash or rebase", fields.Orchestrator.Merge)
	}
	minutes, integer := fields.Orchestrator.MaxWait.(int64)
	if !integer {
		return Settings{}, errors.New("[orchestrator] max-wait-minutes of .shampoo/settings.toml is not an integer")
	}
	if minutes < 0 {
		return Settings{}, fmt.Errorf("[orchestrator] max-wait-minutes %d of .shampoo/settings.toml is negative", minutes)
	}
	requirements, table := fields.StateMachine.Review.Requirements.(map[string]any)
	if !table {
		return Settings{}, errors.New("[state-machine.review] requirements of .shampoo/settings.toml is not a table")
	}
	return Settings{Merge: method, MaxWait: MaxWait(time.Duration(minutes) * time.Minute), Requirements: requirements}, nil
}
