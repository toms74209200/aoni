package change

import (
	"fmt"
	"maps"
	"slices"
)

type RuleCharge struct {
	Burnt []RuleTally
	Stop  RuleStop
}

//sumtype:decl
type Tallied interface {
	tallied()
}

type OfViolations struct{}

type OfWorkflowFailures struct{}

//sumtype:decl
type Bound interface {
	fmt.Stringer
	bound()
}

type AtBudget struct{}

type AtStop struct{}

type RuleTally struct {
	Rule    string
	Of      Tallied
	Bound   Bound
	Hits    int
	Counted int
	Count   RuleCount
}

//sumtype:decl
type Reached interface {
	fmt.Stringer
	RuleName() string
	reached()
}

//sumtype:decl
type RuleStop interface {
	ruleStop()
}

type WithinRules struct{}

type OverRules struct {
	First Reached
	Rest  []Reached
}

func (OfViolations) tallied()       {}
func (OfWorkflowFailures) tallied() {}

func (AtBudget) bound() {}
func (AtStop) bound()   {}

func (AtBudget) String() string { return "budget" }
func (AtStop) String() string   { return "stop" }

func (RuleTally) reached() {}
func (Exceeded) reached()  {}

func (t RuleTally) RuleName() string { return t.Rule }
func (e Exceeded) RuleName() string  { return e.Rule }

func (t RuleTally) String() string {
	var subject, limit string
	switch t.Of.(type) {
	case OfViolations:
		subject, limit = fmt.Sprintf("the rule %q was violated", t.Rule), fmt.Sprintf("its %s", t.Bound)
	case OfWorkflowFailures:
		subject, limit = fmt.Sprintf("the workflow of the rule %q failed", t.Rule), fmt.Sprintf("the %s of [workflow-failure]", t.Bound)
	}
	return fmt.Sprintf("%s in %d of its latest %d runs, which reaches %s, { violations = %d, runs = %d }", subject, t.Hits, t.Counted, limit, t.Count.Violations, t.Count.Runs)
}

func (e Exceeded) String() string {
	over := e.Exceptions - e.Limit
	return fmt.Sprintf("the check of the rule %q wrote %d exceptions to %q, %d more than the limit of its exceptions, %d", e.Rule, e.Exceptions, e.File, over, e.Limit)
}

func (WithinRules) ruleStop() {}
func (OverRules) ruleStop()   {}

func ParseRuleCharge(earlier []TransitionRun, current TransitionRun, rules []Rule, at func(Checked) RuleCounting, watch FailureWatch, exceeded []Exceeded) RuleCharge {
	countings := map[string]RuleCounting{}
	for _, r := range rules {
		switch rule := r.(type) {
		case Checked:
			countings[rule.Name] = at(rule)
		case Unchecked:
		}
	}
	watched := map[string]RuleCounting{}
	for rule := range current.Rules {
		switch w := watch.(type) {
		case Watched:
			watched[rule] = Budgeted(w)
		case Unwatched:
			watched[rule] = Unbudgeted{}
		}
	}
	kinds := []struct {
		of       Tallied
		judgment RuleJudgment
		limits   map[string]RuleCounting
		window   func(TransitionRun) bool
	}{
		{of: OfViolations{}, judgment: RuleViolated{}, limits: countings, window: func(run TransitionRun) bool { return run.Transition == current.Transition }},
		{of: OfWorkflowFailures{}, judgment: RuleWorkflowFailed{}, limits: watched, window: func(TransitionRun) bool { return true }},
	}
	charge, reached := RuleCharge{Burnt: []RuleTally{}, Stop: WithinRules{}}, []Reached{}
	for _, kind := range kinds {
		for _, rule := range slices.Sorted(maps.Keys(current.Rules)) {
			if current.Rules[rule] != kind.judgment {
				continue
			}
			switch limits := kind.limits[rule].(type) {
			case Budgeted:
				history := []bool{}
				for _, run := range earlier {
					if judgment, judged := run.Rules[rule]; judged && kind.window(run) {
						history = append(history, judgment == kind.judgment)
					}
				}
				history = append(history, true)
				tally := func(bound Bound, count RuleCount) RuleTally {
					counted := history[len(history)-min(len(history), count.Runs):]
					tallied := RuleTally{Rule: rule, Of: kind.of, Bound: bound, Counted: len(counted), Count: count}
					for _, hit := range counted {
						if hit {
							tallied.Hits++
						}
					}
					return tallied
				}
				budget, stop := tally(AtBudget{}, limits.Budget), tally(AtStop{}, limits.Stop)
				switch {
				case budget.Hits < budget.Count.Violations:
				case budget.Count.Violations == 0:
					reached = append(reached, budget)
				default:
					charge.Burnt = append(charge.Burnt, budget)
				}
				if stop.Hits >= stop.Count.Violations {
					reached = append(reached, stop)
				}
			case Unbudgeted:
			}
		}
	}
	for _, e := range exceeded {
		reached = append(reached, e)
	}
	if len(reached) > 0 {
		charge.Stop = OverRules{First: reached[0], Rest: reached[1:]}
	}
	return charge
}
