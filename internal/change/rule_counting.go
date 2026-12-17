package change

import (
	"fmt"
	"maps"
	"slices"
)

//sumtype:decl
type RuleCounting interface {
	ruleCounting()
}

type Unbudgeted struct{}

type Budgeted struct {
	Budget RuleCount
	Stop   RuleCount
}

type RuleCount struct {
	Violations int
	Runs       int
}

var defaultCounts = Budgeted{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}

var defaultEditCounts = Budgeted{Budget: RuleCount{Violations: 10, Runs: 20}, Stop: RuleCount{Violations: 8, Runs: 10}}

func (Unbudgeted) ruleCounting() {}
func (Budgeted) ruleCounting()   {}

func parseCounting(rule string, guarded []Transition, fields map[string]any) (RuleCounting, RuleCounting, error) {
	known := []Transition{OnEdit, OnTask, OnPR, OnMilestone}
	task, edit := defaultCounts, defaultEditCounts
	budgeted := map[Transition]*Budgeted{OnTask: &task, OnEdit: &edit}
	counted := map[Transition]bool{}
	limits := []struct {
		key   string
		least int
		pick  func(*Budgeted) *RuleCount
	}{{key: "budget", least: 0, pick: func(b *Budgeted) *RuleCount { return &b.Budget }}, {key: "stop", least: 1, pick: func(b *Budgeted) *RuleCount { return &b.Stop }}}
	for _, limit := range limits {
		value, given := fields[limit.key]
		if !given {
			continue
		}
		table, isTable := value.(map[string]any)
		if !isTable {
			return nil, nil, fmt.Errorf("the %s of the rule %q is %#v, neither a table of violations and runs nor a table of transitions to them", limit.key, rule, value)
		}
		counts := map[Transition]any{}
		for _, transition := range guarded {
			counts[transition] = value
		}
		if len(table) > 0 && !slices.ContainsFunc(slices.Collect(maps.Keys(table)), func(key string) bool { return !slices.Contains(known, Transition(key)) }) {
			counts = map[Transition]any{}
			for key, count := range table {
				if !slices.Contains(guarded, Transition(key)) {
					return nil, nil, fmt.Errorf("the %s of the rule %q counts the transition %q, which the rule does not guard", limit.key, rule, key)
				}
				counts[Transition(key)] = count
			}
		}
		for _, transition := range slices.Sorted(maps.Keys(counts)) {
			keys, isTable := counts[transition].(map[string]any)
			if !isTable || len(keys) != 2 {
				return nil, nil, fmt.Errorf("the %s of the rule %q at %s is %#v, not a table of violations and runs alone", limit.key, rule, transition, counts[transition])
			}
			violations, integer := keys["violations"].(int64)
			runs, alsoInteger := keys["runs"].(int64)
			if !integer || !alsoInteger {
				return nil, nil, fmt.Errorf("the %s of the rule %q at %s is %#v, not a table of violations and runs, both integers", limit.key, rule, transition, keys)
			}
			if runs < 1 || violations < int64(limit.least) || violations > runs {
				return nil, nil, fmt.Errorf("the %s of the rule %q at %s is %d violations in the latest %d runs, but runs must be at least 1 and violations from %d to runs", limit.key, rule, transition, violations, runs, limit.least)
			}
			if counts, counting := budgeted[transition]; counting {
				*limit.pick(counts) = RuleCount{Violations: int(violations), Runs: int(runs)}
				counted[transition] = true
			}
		}
	}
	at := func(transition Transition) RuleCounting {
		if !counted[transition] {
			return Unbudgeted{}
		}
		return *budgeted[transition]
	}
	return at(OnTask), at(OnEdit), nil
}
