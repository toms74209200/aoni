package change

import (
	"fmt"

	"github.com/BurntSushi/toml"
)

//sumtype:decl
type FailureWatch interface {
	failureWatch()
}

type Unwatched struct{}

type Watched struct {
	Budget RuleCount
	Stop   RuleCount
}

func (Unwatched) failureWatch() {}
func (Watched) failureWatch()   {}

func ParseFailureWatch(settings []byte) (FailureWatch, error) {
	var fields struct {
		WorkflowFailure any `toml:"workflow-failure"`
	}
	meta, err := toml.Decode(string(settings), &fields)
	if err != nil {
		return nil, fmt.Errorf(".shampoo/settings.toml is not TOML, so [workflow-failure] cannot be read: %w", err)
	}
	if !meta.IsDefined("workflow-failure") {
		return Unwatched{}, nil
	}
	table, isTable := fields.WorkflowFailure.(map[string]any)
	if !isTable {
		return nil, fmt.Errorf("[workflow-failure] of .shampoo/settings.toml is %#v, not a table", fields.WorkflowFailure)
	}
	watched := Watched{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}
	counts := []struct {
		name  string
		count *RuleCount
	}{{name: "budget", count: &watched.Budget}, {name: "stop", count: &watched.Stop}}
	for _, c := range counts {
		value, given := table[c.name]
		if !given {
			continue
		}
		keys, isTable := value.(map[string]any)
		if !isTable {
			return nil, fmt.Errorf("[workflow-failure] %s of .shampoo/settings.toml is %#v, not a table of violations and runs", c.name, value)
		}
		keyed := []struct {
			key   string
			value *int
		}{{key: "violations", value: &c.count.Violations}, {key: "runs", value: &c.count.Runs}}
		for _, f := range keyed {
			number, given := keys[f.key]
			if !given {
				continue
			}
			whole, integer := number.(int64)
			if !integer {
				return nil, fmt.Errorf("[workflow-failure] %s.%s of .shampoo/settings.toml is %#v, not an integer", c.name, f.key, number)
			}
			*f.value = int(whole)
		}
		if c.count.Runs < 1 || c.count.Violations < 1 || c.count.Violations > c.count.Runs {
			return nil, fmt.Errorf("[workflow-failure] %s of .shampoo/settings.toml is %d in the latest %d runs, but runs must be at least 1 and violations from 1 to runs", c.name, c.count.Violations, c.count.Runs)
		}
	}
	return watched, nil
}
