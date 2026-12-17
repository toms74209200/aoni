package change

import "slices"

//sumtype:decl
type Ceiling interface {
	ceiling()
}

type UnderCeilings struct{}

type OverCeilings struct {
	Cause  OverBudget
	Checks []TimeReport
	Rules  []Reached
}

func (UnderCeilings) ceiling() {}
func (OverCeilings) ceiling()  {}

func ParseCeiling(time TimeStop, rules RuleStop) Ceiling {
	over := OverCeilings{Checks: []TimeReport{}, Rules: []Reached{}}
	switch t := time.(type) {
	case OutOfTime:
		over.Checks = append([]TimeReport{t.First}, t.Rest...)
	case InTime:
	}
	switch r := rules.(type) {
	case OverRules:
		over.Rules = append([]Reached{r.First}, r.Rest...)
	case WithinRules:
	}
	if len(over.Checks) == 0 && len(over.Rules) == 0 {
		return UnderCeilings{}
	}
	for _, spent := range over.Checks {
		over.Cause.Checks = append(over.Cause.Checks, spent.Check)
	}
	for _, reached := range over.Rules {
		if !slices.Contains(over.Cause.Rules, reached.ruleName()) {
			over.Cause.Rules = append(over.Cause.Rules, reached.ruleName())
		}
	}
	return over
}
