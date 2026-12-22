//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"testing"
	"testing/quick"
)

func TestParsePlanProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParsePlan with checks no rule points to then returns each judged by default in their order", property: func(names []string, commands []string, unchecked uint8, diff string) bool {
			checks := make([]Check, 0, len(names))
			want := []Step{}
			for i := range min(len(names), len(commands)) {
				check := Check{Name: fmt.Sprint(i, names[i]), Command: Command(commands[i])}
				checks = append(checks, check)
				want = append(want, Step{Check: check, Judges: []Judge{ByDefault{}}})
			}
			rules := make([]Rule, 0, unchecked)
			for range unchecked {
				rules = append(rules, Unchecked{})
			}
			got, err := ParsePlan(checks, rules, "task", diff, func() (CostCheck, error) { return Uncosted{}, nil })
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParsePlan with a rule guarding the transition without paths then returns its check judged by the rule exactly when something changed", property: func(check string, rule string, names []string) bool {
			judge := ByExit{Rule: rule, Exit: Exit{Codes: map[int]Judgment{}, Other: WorkflowFailure{}}}
			diff := ""
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			want := []Step{}
			if len(names) > 0 {
				want = []Step{{Check: Check{Name: check}, Judges: []Judge{judge}}}
			}
			got, err := ParsePlan([]Check{{Name: check}}, []Rule{Checked{Check: check, Transitions: []Transition{"task"}, Judge: judge}}, "task", diff, func() (CostCheck, error) { return Uncosted{}, nil })
			return err == nil && reflect.DeepEqual(got, want)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParsePlan(t *testing.T) {
	tests := []struct {
		name       string
		checks     []Check
		rules      []Rule
		transition Transition
		diff       string
		want       []Step
		wantErr    string
	}{
		{name: "when ParsePlan with a rule guarding task then returns its check judged by the rule", checks: []Check{{Name: "lint", Command: "scripts/lint.sh"}}, rules: []Rule{Checked{Check: "lint", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "no-todo", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}}}, transition: "task", diff: "main.go\x00", want: []Step{{Check: Check{Name: "lint", Command: "scripts/lint.sh"}, Judges: []Judge{ByExit{Rule: "no-todo", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a judged rule with exceptions then returns its check with the exceptions of the rule", checks: []Check{{Name: "lint", Command: "scripts/lint.sh"}}, rules: []Rule{Checked{Name: "linter", Check: "lint", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "linter", Exit: Exit{Other: WorkflowFailure{}}}, Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 3}}, Checked{Name: "mocks", Check: "lint", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "mocks", Exit: Exit{Other: WorkflowFailure{}}}, Exceptions: Unexcepted{}}}, transition: "task", diff: "main.go\x00", want: []Step{{Check: Check{Name: "lint", Command: "scripts/lint.sh"}, Judges: []Judge{ByExit{Rule: "linter", Exit: Exit{Other: WorkflowFailure{}}}, ByExit{Rule: "mocks", Exit: Exit{Other: WorkflowFailure{}}}}, Exceptions: []RuleExceptions{{Rule: "linter", Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 3}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a rule with exceptions not judged then returns its check without them", checks: []Check{{Name: "lint", Command: "scripts/lint.sh"}}, rules: []Rule{Checked{Name: "linter", Check: "lint", Transitions: []Transition{"pr"}, Judge: ByExit{Rule: "linter", Exit: Exit{Other: WorkflowFailure{}}}, Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 3}}, Checked{Name: "mocks", Check: "lint", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "mocks", Exit: Exit{Other: WorkflowFailure{}}}, Exceptions: Unexcepted{}}}, transition: "task", diff: "main.go\x00", want: []Step{{Check: Check{Name: "lint", Command: "scripts/lint.sh"}, Judges: []Judge{ByExit{Rule: "mocks", Exit: Exit{Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a rule guarding pr only then returns no step for its check", checks: []Check{{Name: "commit-message"}}, rules: []Rule{Checked{Check: "commit-message", Transitions: []Transition{"pr"}, Judge: ByExit{Rule: "commit-message", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "task", diff: "main.go\x00", want: []Step{}, wantErr: "<nil>"},
		{name: "when ParsePlan with a rule without paths and nothing changed then returns no step for its check", checks: []Check{{Name: "test"}}, rules: []Rule{Checked{Check: "test", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "task", diff: "", want: []Step{}, wantErr: "<nil>"},
		{name: "when ParsePlan with a double star path covering a file in a directory then returns its check", checks: []Check{{Name: "vet"}}, rules: []Rule{Checked{Check: "vet", Transitions: []Transition{"task"}, Paths: []*regexp.Regexp{regexp.MustCompile(`^.*\.go$`)}, Judge: ByExit{Rule: "vet", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "task", diff: "README.md\x00internal/x.go\x00", want: []Step{{Check: Check{Name: "vet"}, Judges: []Judge{ByExit{Rule: "vet", Exit: Exit{Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a single star path missing a file in a directory then returns no step for its check", checks: []Check{{Name: "lint"}}, rules: []Rule{Checked{Check: "lint", Transitions: []Transition{"task"}, Paths: []*regexp.Regexp{regexp.MustCompile(`^[^/]*\.go$`)}, Judge: ByExit{Rule: "lint", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "task", diff: "internal/x.go\x00", want: []Step{}, wantErr: "<nil>"},
		{name: "when ParsePlan with a path covering a changed name holding a space then returns its check", checks: []Check{{Name: "spelling"}}, rules: []Rule{Checked{Check: "spelling", Transitions: []Transition{"task"}, Paths: []*regexp.Regexp{regexp.MustCompile(`^.*\.md$`)}, Judge: ByExit{Rule: "spelling", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "task", diff: "docs/read me.md\x00", want: []Step{{Check: Check{Name: "spelling"}, Judges: []Judge{ByExit{Rule: "spelling", Exit: Exit{Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with two rules pointing to one check then returns one step judged by both", checks: []Check{{Name: "lint"}}, rules: []Rule{Checked{Check: "lint", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "lint", Exit: Exit{Other: WorkflowFailure{}}}}, Checked{Check: "lint", Transitions: []Transition{"edit", "task"}, Judge: ByCommand{Rule: "mocks", Command: "scripts/judge.sh", Exit: Exit{Other: TaskFailure{}}}}}, transition: "task", diff: "main.go\x00", want: []Step{{Check: Check{Name: "lint"}, Judges: []Judge{ByExit{Rule: "lint", Exit: Exit{Other: WorkflowFailure{}}}, ByCommand{Rule: "mocks", Command: "scripts/judge.sh", Exit: Exit{Other: TaskFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a check no rule points to beside a ruled one then returns it judged by default", checks: []Check{{Name: "lint"}, {Name: "test"}}, rules: []Rule{Checked{Check: "test", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "task", diff: "main.go\x00", want: []Step{{Check: Check{Name: "lint"}, Judges: []Judge{ByDefault{}}}, {Check: Check{Name: "test"}, Judges: []Judge{ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan on edit with a check no rule points to beside a ruled one then returns only the ruled one", checks: []Check{{Name: "format"}, {Name: "lint"}}, rules: []Rule{Checked{Check: "lint", Transitions: []Transition{"edit"}, Judge: ByExit{Rule: "no-todo", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "edit", diff: "main.go\x00", want: []Step{{Check: Check{Name: "lint"}, Judges: []Judge{ByExit{Rule: "no-todo", Exit: Exit{Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a check needing a check after it then returns the needed check first", checks: []Check{{Name: "acceptance", Needs: []string{"build"}}, {Name: "build"}}, rules: []Rule{Checked{Check: "acceptance", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "task", diff: "main.go\x00", want: []Step{{Check: Check{Name: "build"}, Judges: []Judge{ByDefault{}}}, {Check: Check{Name: "acceptance", Needs: []string{"build"}}, Judges: []Judge{ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a check run only because another needs it then returns it judged by all its rules with their exceptions", checks: []Check{{Name: "acceptance", Needs: []string{"build"}}, {Name: "build"}}, rules: []Rule{Checked{Check: "acceptance", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}, Checked{Name: "compiles", Check: "build", Transitions: []Transition{"pr"}, Judge: ByExit{Rule: "compiles", Exit: Exit{Other: WorkflowFailure{}}}, Exceptions: ExceptionsFile{File: "out/build.txt", Limit: 3}}, Checked{Name: "links", Check: "build", Transitions: []Transition{"task"}, Paths: []*regexp.Regexp{regexp.MustCompile(`^.*\.md$`)}, Judge: ByExit{Rule: "links", Exit: Exit{Other: WorkflowFailure{}}}, Exceptions: Unexcepted{}}}, transition: "task", diff: "main.go\x00", want: []Step{{Check: Check{Name: "build"}, Judges: []Judge{ByExit{Rule: "compiles", Exit: Exit{Other: WorkflowFailure{}}}, ByExit{Rule: "links", Exit: Exit{Other: WorkflowFailure{}}}}, Exceptions: []RuleExceptions{{Rule: "compiles", Exceptions: ExceptionsFile{File: "out/build.txt", Limit: 3}}}}, {Check: Check{Name: "acceptance", Needs: []string{"build"}}, Judges: []Judge{ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a check another needs that a rule covers then returns it judged by the covering rule alone", checks: []Check{{Name: "acceptance", Needs: []string{"build"}}, {Name: "build"}}, rules: []Rule{Checked{Check: "acceptance", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}, Checked{Name: "compiles", Check: "build", Transitions: []Transition{"pr"}, Judge: ByExit{Rule: "compiles", Exit: Exit{Other: WorkflowFailure{}}}, Exceptions: ExceptionsFile{File: "out/build.txt", Limit: 3}}, Checked{Name: "vet", Check: "build", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "vet", Exit: Exit{Other: WorkflowFailure{}}}, Exceptions: Unexcepted{}}}, transition: "task", diff: "main.go\x00", want: []Step{{Check: Check{Name: "build"}, Judges: []Judge{ByExit{Rule: "vet", Exit: Exit{Other: WorkflowFailure{}}}}}, {Check: Check{Name: "acceptance", Needs: []string{"build"}}, Judges: []Judge{ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan on edit with a check another needs and no rule points to then returns it judged by default", checks: []Check{{Name: "acceptance", Needs: []string{"build"}}, {Name: "build"}}, rules: []Rule{Checked{Check: "acceptance", Transitions: []Transition{"edit"}, Judge: ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "edit", diff: "main.go\x00", want: []Step{{Check: Check{Name: "build"}, Judges: []Judge{ByDefault{}}}, {Check: Check{Name: "acceptance", Needs: []string{"build"}}, Judges: []Judge{ByExit{Rule: "regressions", Exit: Exit{Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a check that two running checks need then returns it once", checks: []Check{{Name: "a", Needs: []string{"c"}}, {Name: "b", Needs: []string{"c"}}, {Name: "c"}}, rules: nil, transition: "task", diff: "", want: []Step{{Check: Check{Name: "c"}, Judges: []Judge{ByDefault{}}}, {Check: Check{Name: "a", Needs: []string{"c"}}, Judges: []Judge{ByDefault{}}}, {Check: Check{Name: "b", Needs: []string{"c"}}, Judges: []Judge{ByDefault{}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a rule pointing to a check not configured then returns the steps as without it", checks: []Check{{Name: "lint"}}, rules: []Rule{Checked{Check: "dependency-bump", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "task", diff: "main.go\x00", want: []Step{{Check: Check{Name: "lint"}, Judges: []Judge{ByDefault{}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a check needing a check not configured then returns an error naming both", checks: []Check{{Name: "acceptance", Needs: []string{"build"}}}, rules: nil, transition: "task", diff: "", want: nil, wantErr: `the check "acceptance" needs the check "build", which is not configured`},
		{name: "when ParsePlan with checks needing each other then returns an error naming them", checks: []Check{{Name: "a", Needs: []string{"b"}}, {Name: "b", Needs: []string{"a"}}, {Name: "c"}}, rules: nil, transition: "task", diff: "", want: nil, wantErr: `the checks "a", "b" need each other in a cycle`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePlan(tt.checks, tt.rules, tt.transition, tt.diff, func() (CostCheck, error) { return Uncosted{}, nil })

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParsePlanOfCostCheck(t *testing.T) {
	tests := []struct {
		name       string
		checks     []Check
		rules      []Rule
		transition Transition
		diff       string
		cost       CostCheck
		costErr    error
		want       []Step
		wantErr    string
	}{
		{name: "when ParsePlan with the cost check no rule points to beside another then returns only the other judged by default", checks: []Check{{Name: "lint"}, {Name: "costly"}}, rules: nil, transition: "task", diff: "main.go\x00", cost: CostedBy{Check: Check{Name: "costly"}}, costErr: nil, want: []Step{{Check: Check{Name: "lint"}, Judges: []Judge{ByDefault{}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan with a cost check that cannot be read and a check no rule points to then returns the error", checks: []Check{{Name: "lint"}}, rules: nil, transition: "task", diff: "main.go\x00", cost: nil, costErr: errors.New("[state-machine.workflow-review] cost-check of .shampoo/settings.toml is empty"), want: nil, wantErr: "[state-machine.workflow-review] cost-check of .shampoo/settings.toml is empty"},
		{name: "when ParsePlan with a cost check that cannot be read and every check ruled then returns the steps without reading it", checks: []Check{{Name: "lint"}}, rules: []Rule{Checked{Check: "lint", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "lint", Exit: Exit{Other: WorkflowFailure{}}}}}, transition: "task", diff: "main.go\x00", cost: nil, costErr: errors.New("unread"), want: []Step{{Check: Check{Name: "lint"}, Judges: []Judge{ByExit{Rule: "lint", Exit: Exit{Other: WorkflowFailure{}}}}}}, wantErr: "<nil>"},
		{name: "when ParsePlan on edit with a cost check that cannot be read and a check no rule points to then returns no step without reading it", checks: []Check{{Name: "lint"}}, rules: nil, transition: "edit", diff: "main.go\x00", cost: nil, costErr: errors.New("unread"), want: []Step{}, wantErr: "<nil>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePlan(tt.checks, tt.rules, tt.transition, tt.diff, func() (CostCheck, error) { return tt.cost, tt.costErr })

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseReviewPlan(t *testing.T) {
	tests := []struct {
		name    string
		checks  []Check
		rules   []Rule
		want    []Step
		wantErr string
	}{
		{name: "when ParseReviewPlan with two rules on a check needing another then returns the need unjudged first and the check once judged by both", checks: []Check{{Name: "lint"}, {Name: "bump", Needs: []string{"build"}}, {Name: "build"}}, rules: []Rule{Checked{Check: "bump", Transitions: []Transition{"pr"}, Judge: ByExit{Rule: "a", Exit: Exit{Other: Applies{}}}}, Unchecked{}, Checked{Check: "bump", Judge: ByExit{Rule: "b", Exit: Exit{Other: NotApplies{}}}}}, want: []Step{{Check: Check{Name: "build"}}, {Check: Check{Name: "bump", Needs: []string{"build"}}, Judges: []Judge{ByExit{Rule: "a", Exit: Exit{Other: Applies{}}}, ByExit{Rule: "b", Exit: Exit{Other: NotApplies{}}}}}}, wantErr: "<nil>"},
		{name: "when ParseReviewPlan with checks needing each other then returns an error naming them", checks: []Check{{Name: "a", Needs: []string{"b"}}, {Name: "b", Needs: []string{"a"}}}, rules: []Rule{Checked{Check: "a"}}, want: nil, wantErr: `the checks "a", "b" need each other in a cycle`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReviewPlan(tt.checks, tt.rules)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
