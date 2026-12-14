//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseRunsProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseRuns with every check exiting 0 then returns Passed", property: func(names []string, output []byte) bool {
			runs := make([]CheckRun, 0, len(names))
			for _, name := range names {
				runs = append(runs, CheckRun{Check: Check{Name: name}, Exited: Exited{Code: 0, Output: output}})
			}
			return reflect.DeepEqual(ParseRuns(runs, nil), Passed{})
		}},
		{name: "when ParseRuns with checks exiting 0 or 1 and one exiting 1 then returns Failed naming each check that exited 1 in order", property: func(before []bool, name string, output []byte, after []bool) bool {
			runs := make([]CheckRun, 0, len(before)+len(after)+1)
			var want []string
			for i, failed := range append(append(before, true), after...) {
				run := CheckRun{Check: Check{Name: fmt.Sprint(name, i)}, Exited: Exited{Code: 0, Output: output}}
				if failed {
					run.Exited.Code = 1
					want = append(want, fmt.Sprintf("the check %q failed:\n%s", run.Check.Name, output))
				}
				runs = append(runs, run)
			}
			got, ok := ParseRuns(runs, nil).(Failed)
			return ok && got.Err.Error() == strings.Join(want, "\n")
		}},
		{name: "when ParseRuns with a check exiting neither 0 nor 1 among checks exiting 0 or 1 then returns Misbehaved naming every check that did not exit 0 in order", property: func(before []bool, above uint16, output []byte, after []bool) bool {
			code := 2 + int(above)
			runs := make([]CheckRun, 0, len(before)+len(after)+1)
			var want []string
			for i, failed := range before {
				run := CheckRun{Check: Check{Name: fmt.Sprint(i)}, Exited: Exited{Code: 0, Output: output}}
				if failed {
					run.Exited.Code = 1
					want = append(want, fmt.Sprintf("the check %q failed:\n%s", run.Check.Name, output))
				}
				runs = append(runs, run)
			}
			runs = append(runs, CheckRun{Check: Check{Name: "misbehaving"}, Exited: Exited{Code: code, Output: output}})
			want = append(want, fmt.Sprintf("the check %q exited %d, which is neither 0 nor 1, so it misbehaved:\n%s", "misbehaving", code, output))
			for i, failed := range after {
				run := CheckRun{Check: Check{Name: fmt.Sprint(len(before) + i)}, Exited: Exited{Code: 0, Output: output}}
				if failed {
					run.Exited.Code = 1
					want = append(want, fmt.Sprintf("the check %q failed:\n%s", run.Check.Name, output))
				}
				runs = append(runs, run)
			}
			got, ok := ParseRuns(runs, nil).(Misbehaved)
			return ok && got.Err.Error() == strings.Join(want, "\n")
		}},
		{name: "when ParseRuns with a check whose every exit a rule judges applies or not-applies then returns Passed", property: func(name string, rule string, code int, output []byte, applies bool) bool {
			judgments := map[bool]Judgment{true: Applies{}, false: NotApplies{}}
			runs := []CheckRun{{Check: Check{Name: name}, Exited: Exited{Code: code, Output: output}}}
			rules := []Rule{{Name: rule, Check: name, Judge: Judge{Codes: map[int]Judgment{code: judgments[applies]}, Other: judgments[!applies]}}}
			return reflect.DeepEqual(ParseRuns(runs, rules), Passed{})
		}},
		{name: "when ParseRuns with a check whose exit a rule judges workflow-failure then returns Misbehaved naming the rule", property: func(name string, rule string, code int, output []byte) bool {
			runs := []CheckRun{{Check: Check{Name: name}, Exited: Exited{Code: code, Output: output}}}
			rules := []Rule{{Name: rule, Check: name, Judge: Judge{Codes: map[int]Judgment{}, Other: WorkflowFailure{}}}}
			got, ok := ParseRuns(runs, rules).(Misbehaved)
			return ok && got.Err.Error() == fmt.Sprintf("the check %q exited %d, which the judge of the rule %q maps to workflow-failure, so it misbehaved:\n%s", name, code, rule, output)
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

func TestParseRuns(t *testing.T) {
	tests := []struct {
		name  string
		runs  []CheckRun
		rules []Rule
		want  Outcome
	}{
		{name: "when ParseRuns with no runs then returns Passed", runs: nil, want: Passed{}},
		{name: "when ParseRuns with a check exiting 0 then returns Passed", runs: []CheckRun{{Check: Check{Name: "lint"}, Exited: Exited{Code: 0, Output: []byte("ok\n")}}}, want: Passed{}},
		{name: "when ParseRuns with a check exiting 1 then returns Failed naming it with its output", runs: []CheckRun{{Check: Check{Name: "lint"}, Exited: Exited{Code: 1, Output: []byte("found TODO\n")}}}, want: Failed{Err: errors.New("the check \"lint\" failed:\nfound TODO\n")}},
		{name: "when ParseRuns with a check exiting 2 then returns Misbehaved naming it with its code", runs: []CheckRun{{Check: Check{Name: "lint"}, Exited: Exited{Code: 2, Output: []byte("usage\n")}}}, want: Misbehaved{Err: errors.New("the check \"lint\" exited 2, which is neither 0 nor 1, so it misbehaved:\nusage\n")}},
		{name: "when ParseRuns with a check exiting 127 of a missing command then returns Misbehaved naming it with its code", runs: []CheckRun{{Check: Check{Name: "lint"}, Exited: Exited{Code: 127, Output: []byte("sh: 1: scripts/lint.sh: not found\n")}}}, want: Misbehaved{Err: errors.New("the check \"lint\" exited 127, which is neither 0 nor 1, so it misbehaved:\nsh: 1: scripts/lint.sh: not found\n")}},
		{name: "when ParseRuns with a check exiting -1 of a signal then returns Misbehaved naming it with its code", runs: []CheckRun{{Check: Check{Name: "lint"}, Exited: Exited{Code: -1}}}, want: Misbehaved{Err: errors.New("the check \"lint\" exited -1, which is neither 0 nor 1, so it misbehaved:\n")}},
		{name: "when ParseRuns with a misbehaving check before a failing one then returns Misbehaved naming both", runs: []CheckRun{{Check: Check{Name: "lint"}, Exited: Exited{Code: 3, Output: []byte("crashed\n")}}, {Check: Check{Name: "test"}, Exited: Exited{Code: 1, Output: []byte("1 failed\n")}}}, want: Misbehaved{Err: errors.New("the check \"lint\" exited 3, which is neither 0 nor 1, so it misbehaved:\ncrashed\n\nthe check \"test\" failed:\n1 failed\n")}},
		{name: "when ParseRuns with two misbehaving checks then returns Misbehaved naming both", runs: []CheckRun{{Check: Check{Name: "lint"}, Exited: Exited{Code: 2}}, {Check: Check{Name: "test"}, Exited: Exited{Code: 3}}}, want: Misbehaved{Err: errors.New("the check \"lint\" exited 2, which is neither 0 nor 1, so it misbehaved:\n\nthe check \"test\" exited 3, which is neither 0 nor 1, so it misbehaved:\n")}},
		{name: "when ParseRuns with a check exiting 1 that a rule judges not-applies then returns Passed", runs: []CheckRun{{Check: Check{Name: "dependency-bump"}, Exited: Exited{Code: 1, Output: []byte("major bump\n")}}}, rules: []Rule{{Name: "dependency-updates", Check: "dependency-bump", Judge: Judge{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}}, want: Passed{}},
		{name: "when ParseRuns with a check exiting 0 that a rule judges applies then returns Passed", runs: []CheckRun{{Check: Check{Name: "dependency-bump"}, Exited: Exited{Code: 0}}}, rules: []Rule{{Name: "dependency-updates", Check: "dependency-bump", Judge: Judge{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}}, want: Passed{}},
		{name: "when ParseRuns with a check exiting 2 that a rule judges workflow-failure by other then returns Misbehaved naming the rule", runs: []CheckRun{{Check: Check{Name: "dependency-bump"}, Exited: Exited{Code: 2, Output: []byte("usage\n")}}}, rules: []Rule{{Name: "dependency-updates", Check: "dependency-bump", Judge: Judge{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}}, want: Misbehaved{Err: errors.New("the check \"dependency-bump\" exited 2, which the judge of the rule \"dependency-updates\" maps to workflow-failure, so it misbehaved:\nusage\n")}},
		{name: "when ParseRuns with a check exiting 0 that a rule judges workflow-failure by its code then returns Misbehaved naming the rule", runs: []CheckRun{{Check: Check{Name: "c"}, Exited: Exited{Code: 0}}}, rules: []Rule{{Name: "r", Check: "c", Judge: Judge{Codes: map[int]Judgment{0: WorkflowFailure{}}, Other: Applies{}}}}, want: Misbehaved{Err: errors.New("the check \"c\" exited 0, which the judge of the rule \"r\" maps to workflow-failure, so it misbehaved:\n")}},
		{name: "when ParseRuns with a check exiting 1 that one rule judges not-applies and another workflow-failure then returns Misbehaved naming the second rule", runs: []CheckRun{{Check: Check{Name: "c"}, Exited: Exited{Code: 1}}}, rules: []Rule{{Name: "a", Check: "c", Judge: Judge{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}, {Name: "b", Check: "c", Judge: Judge{Codes: map[int]Judgment{}, Other: WorkflowFailure{}}}}, want: Misbehaved{Err: errors.New("the check \"c\" exited 1, which the judge of the rule \"b\" maps to workflow-failure, so it misbehaved:\n")}},
		{name: "when ParseRuns with a check exiting 1 that a rule judges not-applies beside a failing check no rule judges then returns Failed naming the other check", runs: []CheckRun{{Check: Check{Name: "dependency-bump"}, Exited: Exited{Code: 1}}, {Check: Check{Name: "lint"}, Exited: Exited{Code: 1, Output: []byte("found TODO\n")}}}, rules: []Rule{{Name: "dependency-updates", Check: "dependency-bump", Judge: Judge{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}}, want: Failed{Err: errors.New("the check \"lint\" failed:\nfound TODO\n")}},
		{name: "when ParseRuns with a rule pointing to a check that did not run then returns the outcome of the checks as without it", runs: []CheckRun{{Check: Check{Name: "lint"}, Exited: Exited{Code: 1, Output: []byte("found TODO\n")}}}, rules: []Rule{{Name: "dependency-updates", Check: "dependency-bump", Judge: Judge{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}}, want: Failed{Err: errors.New("the check \"lint\" failed:\nfound TODO\n")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseRuns(tt.runs, tt.rules)

			if reflect.TypeOf(got) != reflect.TypeOf(tt.want) || fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
