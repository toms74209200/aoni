//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestParseRuleCharge(t *testing.T) {
	tests := []struct {
		name     string
		earlier  []RuleRun
		current  RuleRun
		rules    []Rule
		at       func(Checked) RuleCounting
		watch    FailureWatch
		exceeded []Exceeded
		want     RuleCharge
	}{
		{name: "when ParseRuleCharge with no rule judged then returns nothing burnt within the rules", earlier: []RuleRun{}, current: RuleRun{}, rules: nil, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: WithinRules{}}},
		{name: "when ParseRuleCharge with a violation of a rule without counts then returns nothing burnt within the rules", earlier: []RuleRun{{"r": RuleViolated{}}}, current: RuleRun{"r": RuleViolated{}}, rules: []Rule{Checked{Name: "r", AtTask: Unbudgeted{}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: WithinRules{}}},
		{name: "when ParseRuleCharge with a first violation under a budget of 0 then returns the rule over its budget", earlier: []RuleRun{}, current: RuleRun{"r": RuleViolated{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 0, Runs: 1}, Stop: RuleCount{Violations: 2, Runs: 5}}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: OverRules{First: RuleTally{Rule: "r", Of: OfViolations{}, Bound: AtBudget{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 0, Runs: 1}}, Rest: []Reached{}}}},
		{name: "when ParseRuleCharge with a run passing under a budget of 0 then returns nothing burnt within the rules", earlier: []RuleRun{}, current: RuleRun{"r": RulePassed{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 0, Runs: 1}, Stop: RuleCount{Violations: 2, Runs: 5}}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: WithinRules{}}},
		{name: "when ParseRuleCharge with a first violation under a stop of 1 then returns the rule over its stop", earlier: []RuleRun{}, current: RuleRun{"r": RuleViolated{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 1, Runs: 1}}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: OverRules{First: RuleTally{Rule: "r", Of: OfViolations{}, Bound: AtStop{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 1}}, Rest: []Reached{}}}},
		{name: "when ParseRuleCharge with a second violation in the window of the budget then returns the budget burnt", earlier: []RuleRun{{"r": RuleViolated{}}}, current: RuleRun{"r": RuleViolated{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 5, Runs: 20}}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{{Rule: "r", Of: OfViolations{}, Bound: AtBudget{}, Hits: 2, Counted: 2, Count: RuleCount{Violations: 2, Runs: 20}}}, Stop: WithinRules{}}},
		{name: "when ParseRuleCharge with a passing run at a count reaching the budget then returns nothing burnt", earlier: []RuleRun{{"r": RuleViolated{}}, {"r": RuleViolated{}}}, current: RuleRun{"r": RulePassed{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: WithinRules{}}},
		{name: "when ParseRuleCharge with an earlier violation out of the window of the stop then returns the stop not reached", earlier: []RuleRun{{"r": RuleViolated{}}, {"r": RulePassed{}}}, current: RuleRun{"r": RuleViolated{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 5, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 2}}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: WithinRules{}}},
		{name: "when ParseRuleCharge with an earlier violation in the window of the stop then returns the rule over its stop", earlier: []RuleRun{{"r": RuleViolated{}}, {"r": RulePassed{}}}, current: RuleRun{"r": RuleViolated{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 5, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 3}}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: OverRules{First: RuleTally{Rule: "r", Of: OfViolations{}, Bound: AtStop{}, Hits: 2, Counted: 3, Count: RuleCount{Violations: 2, Runs: 3}}, Rest: []Reached{}}}},
		{name: "when ParseRuleCharge with earlier runs that did not judge the rule then returns them out of its count", earlier: []RuleRun{{"r": RuleViolated{}}, {"other": RulePassed{}}}, current: RuleRun{"r": RuleViolated{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 5, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 2}}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: OverRules{First: RuleTally{Rule: "r", Of: OfViolations{}, Bound: AtStop{}, Hits: 2, Counted: 2, Count: RuleCount{Violations: 2, Runs: 2}}, Rest: []Reached{}}}},
		{name: "when ParseRuleCharge with a workflow failure while unwatched then returns nothing burnt within the rules", earlier: []RuleRun{}, current: RuleRun{"r": RuleWorkflowFailed{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 0, Runs: 1}, Stop: RuleCount{Violations: 1, Runs: 1}}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: WithinRules{}}},
		{name: "when ParseRuleCharge with a workflow failure reaching the watched stop then returns the rule over the stop of its workflow failures", earlier: []RuleRun{}, current: RuleRun{"r": RuleWorkflowFailed{}}, rules: []Rule{Checked{Name: "r", AtTask: Unbudgeted{}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Watched{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 1, Runs: 1}}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: OverRules{First: RuleTally{Rule: "r", Of: OfWorkflowFailures{}, Bound: AtStop{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 1}}, Rest: []Reached{}}}},
		{name: "when ParseRuleCharge with a workflow failure reaching the watched budget then returns its budget burnt", earlier: []RuleRun{}, current: RuleRun{"r": RuleWorkflowFailed{}}, rules: []Rule{Checked{Name: "r", AtTask: Unbudgeted{}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Watched{Budget: RuleCount{Violations: 1, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{{Rule: "r", Of: OfWorkflowFailures{}, Bound: AtBudget{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 20}}}, Stop: WithinRules{}}},
		{name: "when ParseRuleCharge with a workflow failure after a violation then returns the violation counted as a run without a workflow failure", earlier: []RuleRun{{"r": RuleViolated{}}, {"other": RuleWorkflowFailed{}}}, current: RuleRun{"r": RuleWorkflowFailed{}}, rules: []Rule{Checked{Name: "r", AtTask: Unbudgeted{}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Watched{Budget: RuleCount{Violations: 1, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{{Rule: "r", Of: OfWorkflowFailures{}, Bound: AtBudget{}, Hits: 1, Counted: 2, Count: RuleCount{Violations: 1, Runs: 20}}}, Stop: WithinRules{}}},
		{name: "when ParseRuleCharge with a violation counted apart from the earlier workflow failures then returns the stop not reached", earlier: []RuleRun{{"r": RuleWorkflowFailed{}}}, current: RuleRun{"r": RuleViolated{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 5, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Watched{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: WithinRules{}}},
		{name: "when ParseRuleCharge with exceptions exceeded then returns them over the rules", earlier: []RuleRun{}, current: RuleRun{"r": RulePassed{}}, rules: []Rule{Checked{Name: "r", AtTask: Unbudgeted{}}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{{Rule: "r", File: "out/r.txt", Exceptions: 4, Limit: 3}}, want: RuleCharge{Burnt: []RuleTally{}, Stop: OverRules{First: Exceeded{Rule: "r", File: "out/r.txt", Exceptions: 4, Limit: 3}, Rest: []Reached{}}}},
		{name: "when ParseRuleCharge with several rules over their limits then returns each in order of the rule with the exceptions last", earlier: []RuleRun{}, current: RuleRun{"b": RuleViolated{}, "a": RuleViolated{}}, rules: []Rule{Checked{Name: "b", AtTask: Budgeted{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 1, Runs: 1}}}, Checked{Name: "a", AtTask: Budgeted{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 1, Runs: 1}}}, Unchecked{Name: "u"}}, at: func(rule Checked) RuleCounting { return rule.AtTask }, watch: Unwatched{}, exceeded: []Exceeded{{Rule: "c", File: "c.txt", Exceptions: 1, Limit: 0}}, want: RuleCharge{Burnt: []RuleTally{}, Stop: OverRules{First: RuleTally{Rule: "a", Of: OfViolations{}, Bound: AtStop{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 1}}, Rest: []Reached{RuleTally{Rule: "b", Of: OfViolations{}, Bound: AtStop{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 1}}, Exceeded{Rule: "c", File: "c.txt", Exceptions: 1, Limit: 0}}}}},
		{name: "when ParseRuleCharge at edit with a violation reaching the stop at edit then returns the rule over its stop", earlier: []RuleRun{{"r": RuleViolated{}}}, current: RuleRun{"r": RuleViolated{}}, rules: []Rule{Checked{Name: "r", AtTask: Unbudgeted{}, AtEdit: Budgeted{Budget: RuleCount{Violations: 10, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}}}, at: func(rule Checked) RuleCounting { return rule.AtEdit }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: OverRules{First: RuleTally{Rule: "r", Of: OfViolations{}, Bound: AtStop{}, Hits: 2, Counted: 2, Count: RuleCount{Violations: 2, Runs: 5}}, Rest: []Reached{}}}},
		{name: "when ParseRuleCharge at edit with a rule counted at task only then returns nothing burnt within the rules", earlier: []RuleRun{{"r": RuleViolated{}}}, current: RuleRun{"r": RuleViolated{}}, rules: []Rule{Checked{Name: "r", AtTask: Budgeted{Budget: RuleCount{Violations: 0, Runs: 1}, Stop: RuleCount{Violations: 1, Runs: 1}}, AtEdit: Unbudgeted{}}}, at: func(rule Checked) RuleCounting { return rule.AtEdit }, watch: Unwatched{}, exceeded: []Exceeded{}, want: RuleCharge{Burnt: []RuleTally{}, Stop: WithinRules{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseRuleCharge(tt.earlier, tt.current, tt.rules, tt.at, tt.watch, tt.exceeded)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestReachedString(t *testing.T) {
	tests := []struct {
		name    string
		reached Reached
		want    string
	}{
		{name: "when String with the violations of a rule at its budget then returns the rule and its budget", reached: RuleTally{Rule: "no-todo", Of: OfViolations{}, Bound: AtBudget{}, Hits: 2, Counted: 3, Count: RuleCount{Violations: 2, Runs: 20}}, want: `the rule "no-todo" was violated in 2 of its latest 3 runs, which reaches its budget, { violations = 2, runs = 20 }`},
		{name: "when String with the violations of a rule at its stop then returns the rule and its stop", reached: RuleTally{Rule: "no-todo", Of: OfViolations{}, Bound: AtStop{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 1}}, want: `the rule "no-todo" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }`},
		{name: "when String with the workflow failures of a rule at their budget then returns the budget of [workflow-failure]", reached: RuleTally{Rule: "coverage", Of: OfWorkflowFailures{}, Bound: AtBudget{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 20}}, want: `the workflow of the rule "coverage" failed in 1 of its latest 1 runs, which reaches the budget of [workflow-failure], { violations = 1, runs = 20 }`},
		{name: "when String with the workflow failures of a rule at their stop then returns the stop of [workflow-failure]", reached: RuleTally{Rule: "coverage", Of: OfWorkflowFailures{}, Bound: AtStop{}, Hits: 2, Counted: 2, Count: RuleCount{Violations: 2, Runs: 5}}, want: `the workflow of the rule "coverage" failed in 2 of its latest 2 runs, which reaches the stop of [workflow-failure], { violations = 2, runs = 5 }`},
		{name: "when String with exceptions exceeded then returns the rule, its file and its limit", reached: Exceeded{Rule: "linter", File: "out/lint.txt", Exceptions: 4, Limit: 3}, want: `the check of the rule "linter" wrote 4 exceptions to "out/lint.txt", 1 more than the limit of its exceptions, 3`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.reached.String()

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
