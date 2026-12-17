//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestParseCeiling(t *testing.T) {
	tests := []struct {
		name  string
		time  TimeStop
		rules RuleStop
		want  Ceiling
	}{
		{name: "when ParseCeiling with the checks in time and the rules within their limits then returns UnderCeilings", time: InTime{}, rules: WithinRules{}, want: UnderCeilings{}},
		{name: "when ParseCeiling with checks out of time then returns them over the ceilings", time: OutOfTime{First: TimeReport{Check: "lint", Overruns: 1, Counted: 1, Limit: TimeCount{Violations: 1, Runs: 1}}, Rest: []TimeReport{{Check: "test", Overruns: 2, Counted: 5, Limit: TimeCount{Violations: 2, Runs: 5}}}}, rules: WithinRules{}, want: OverCeilings{Cause: OverBudget{Checks: []string{"lint", "test"}}, Checks: []TimeReport{{Check: "lint", Overruns: 1, Counted: 1, Limit: TimeCount{Violations: 1, Runs: 1}}, {Check: "test", Overruns: 2, Counted: 5, Limit: TimeCount{Violations: 2, Runs: 5}}}, Rules: []Reached{}}},
		{name: "when ParseCeiling with rules over their limits then returns each rule once over the ceilings", time: InTime{}, rules: OverRules{First: RuleTally{Rule: "no-todo", Of: OfViolations{}, Bound: AtBudget{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 0, Runs: 1}}, Rest: []Reached{RuleTally{Rule: "no-todo", Of: OfViolations{}, Bound: AtStop{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 1}}, Exceeded{Rule: "linter", File: "out/lint.txt", Exceptions: 4, Limit: 3}}}, want: OverCeilings{Cause: OverBudget{Rules: []string{"no-todo", "linter"}}, Checks: []TimeReport{}, Rules: []Reached{RuleTally{Rule: "no-todo", Of: OfViolations{}, Bound: AtBudget{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 0, Runs: 1}}, RuleTally{Rule: "no-todo", Of: OfViolations{}, Bound: AtStop{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 1}}, Exceeded{Rule: "linter", File: "out/lint.txt", Exceptions: 4, Limit: 3}}}},
		{name: "when ParseCeiling with checks out of time and rules over their limits then returns both in one stop", time: OutOfTime{First: TimeReport{Check: "lint", Overruns: 1, Counted: 1, Limit: TimeCount{Violations: 1, Runs: 1}}, Rest: []TimeReport{}}, rules: OverRules{First: Exceeded{Rule: "linter", File: "out/lint.txt", Exceptions: 1, Limit: 0}, Rest: []Reached{}}, want: OverCeilings{Cause: OverBudget{Checks: []string{"lint"}, Rules: []string{"linter"}}, Checks: []TimeReport{{Check: "lint", Overruns: 1, Counted: 1, Limit: TimeCount{Violations: 1, Runs: 1}}}, Rules: []Reached{Exceeded{Rule: "linter", File: "out/lint.txt", Exceptions: 1, Limit: 0}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseCeiling(tt.time, tt.rules)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
