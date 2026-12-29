//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"testing/quick"
	"time"
)

func TestParseRunsProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseRuns with every check judged by default exiting 0 then returns Passed", property: func(names []string, output []byte) bool {
			judged := make([]Judged, 0, len(names))
			for _, name := range names {
				judged = append(judged, DefaultJudged{Check: name, Exited: Exited{Code: 0, Output: output}})
			}
			return reflect.DeepEqual(ParseRuns(judged), Passed{})
		}},
		{name: "when ParseRuns with checks judged by default exiting 0 or 1 and one exiting 1 then returns Failed naming each check that exited 1 in order", property: func(before []bool, name string, output []byte, after []bool) bool {
			judged := make([]Judged, 0, len(before)+len(after)+1)
			var want []string
			for i, failed := range append(append(before, true), after...) {
				j := DefaultJudged{Check: fmt.Sprint(name, i), Exited: Exited{Code: 0, Output: output}}
				if failed {
					j.Exited.Code = 1
					want = append(want, fmt.Sprintf("the check %q failed:\n%s\nwarning: no rule is set for the check %q", j.Check, output, j.Check))
				}
				judged = append(judged, j)
			}
			got, ok := ParseRuns(judged).(Failed)
			return ok && got.Err.Error() == strings.Join(want, "\n")
		}},
		{name: "when ParseRuns with a check judged by default exiting neither 0 nor 1 among checks exiting 0 or 1 then returns Misbehaved naming every check that did not exit 0 in order", property: func(before []bool, above uint16, output []byte, after []bool) bool {
			code := 2 + int(above)
			judged := make([]Judged, 0, len(before)+len(after)+1)
			var want []string
			for i, failed := range before {
				j := DefaultJudged{Check: fmt.Sprint(i), Exited: Exited{Code: 0, Output: output}}
				if failed {
					j.Exited.Code = 1
					want = append(want, fmt.Sprintf("the check %q failed:\n%s\nwarning: no rule is set for the check %q", j.Check, output, j.Check))
				}
				judged = append(judged, j)
			}
			judged = append(judged, DefaultJudged{Check: "misbehaving", Exited: Exited{Code: code, Output: output}})
			want = append(want, fmt.Sprintf("the check %q exited %d, which is neither 0 nor 1, so it misbehaved:\n%s\nwarning: no rule is set for the check %q", "misbehaving", code, output, "misbehaving"))
			for i, failed := range after {
				j := DefaultJudged{Check: fmt.Sprint(len(before) + i), Exited: Exited{Code: 0, Output: output}}
				if failed {
					j.Exited.Code = 1
					want = append(want, fmt.Sprintf("the check %q failed:\n%s\nwarning: no rule is set for the check %q", j.Check, output, j.Check))
				}
				judged = append(judged, j)
			}
			got, ok := ParseRuns(judged).(Misbehaved)
			return ok && got.Err.Error() == strings.Join(want, "\n")
		}},
		{name: "when ParseRuns with an exit a rule judges applies, not-applies or budget then returns Passed", property: func(name string, rule string, code int, output []byte, pick uint8, byCommand bool, command string) bool {
			judgments := []Judgment{Applies{}, NotApplies{}, Charges{}}
			exit := Exit{Codes: map[int]Judgment{code: judgments[int(pick)%len(judgments)]}, Other: judgments[(int(pick)+1)%len(judgments)]}
			judged := map[bool]Judged{false: ExitJudged{Check: name, Judge: ByExit{Rule: rule, Exit: exit}, Exited: Exited{Code: code, Output: output}}, true: CommandJudged{Check: name, Judge: ByCommand{Rule: rule, Command: Command(command), Exit: exit}, Verdict: Exited{Code: code, Output: output}}}
			return reflect.DeepEqual(ParseRuns([]Judged{judged[byCommand]}), Passed{})
		}},
		{name: "when ParseRuns with a check whose exit a rule judges task-failure then returns Failed naming the check and the rule", property: func(name string, rule string, code int, output []byte) bool {
			judged := []Judged{ExitJudged{Check: name, Judge: ByExit{Rule: rule, Exit: Exit{Codes: map[int]Judgment{}, Other: TaskFailure{}}}, Exited: Exited{Code: code, Output: output}}}
			got, ok := ParseRuns(judged).(Failed)
			return ok && got.Err.Error() == fmt.Sprintf("the check %q exited %d, which the judge of the rule %q maps to task-failure, so it failed:\n%s", name, code, rule, output)
		}},
		{name: "when ParseRuns with a check whose exit a rule judges workflow-failure then returns Misbehaved naming the rule", property: func(name string, rule string, code int, output []byte) bool {
			judged := []Judged{ExitJudged{Check: name, Judge: ByExit{Rule: rule, Exit: Exit{Codes: map[int]Judgment{}, Other: WorkflowFailure{}}}, Exited: Exited{Code: code, Output: output}}}
			got, ok := ParseRuns(judged).(Misbehaved)
			return ok && got.Err.Error() == fmt.Sprintf("the check %q exited %d, which the judge of the rule %q maps to workflow-failure, so it misbehaved:\n%s", name, code, rule, output)
		}},
		{name: "when ParseRuns with a judge command whose exit its rule judges task-failure then returns Failed naming the rule with the judge's output", property: func(name string, rule string, command string, code int, output []byte) bool {
			judged := []Judged{CommandJudged{Check: name, Judge: ByCommand{Rule: rule, Command: Command(command), Exit: Exit{Codes: map[int]Judgment{}, Other: TaskFailure{}}}, Verdict: Exited{Code: code, Output: output}}}
			got, ok := ParseRuns(judged).(Failed)
			return ok && got.Err.Error() == fmt.Sprintf("the judge of the rule %q exited %d after the check %q, which it maps to task-failure, so the check failed:\n%s", rule, code, name, output)
		}},
		{name: "when ParseRuns with a judge command whose exit its rule judges workflow-failure then returns Misbehaved naming the rule with the judge's output", property: func(name string, rule string, command string, code int, output []byte) bool {
			judged := []Judged{CommandJudged{Check: name, Judge: ByCommand{Rule: rule, Command: Command(command), Exit: Exit{Codes: map[int]Judgment{}, Other: WorkflowFailure{}}}, Verdict: Exited{Code: code, Output: output}}}
			got, ok := ParseRuns(judged).(Misbehaved)
			return ok && got.Err.Error() == fmt.Sprintf("the judge of the rule %q exited %d after the check %q, which it maps to workflow-failure, so the judge misbehaved:\n%s", rule, code, name, output)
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
		name   string
		judged []Judged
		want   Outcome
	}{
		{name: "when ParseRuns with nothing judged then returns Passed", judged: nil, want: Passed{}},
		{name: "when ParseRuns with a check judged by default exiting 0 then returns Passed", judged: []Judged{DefaultJudged{Check: "lint", Exited: Exited{Code: 0, Output: []byte("ok\n")}}}, want: Passed{}},
		{name: "when ParseRuns with a check judged by default exiting 1 then returns Failed naming it with its output, warning that it has no rule", judged: []Judged{DefaultJudged{Check: "lint", Exited: Exited{Code: 1, Output: []byte("found TODO\n")}}}, want: Failed{Err: errors.New("the check \"lint\" failed:\nfound TODO\n\nwarning: no rule is set for the check \"lint\"")}},
		{name: "when ParseRuns with a check judged by default exiting 2 then returns Misbehaved naming it with its code", judged: []Judged{DefaultJudged{Check: "lint", Exited: Exited{Code: 2, Output: []byte("usage\n")}}}, want: Misbehaved{Err: errors.New("the check \"lint\" exited 2, which is neither 0 nor 1, so it misbehaved:\nusage\n\nwarning: no rule is set for the check \"lint\"")}},
		{name: "when ParseRuns with a check judged by default exiting 127 of a missing command then returns Misbehaved naming it with its code", judged: []Judged{DefaultJudged{Check: "lint", Exited: Exited{Code: 127, Output: []byte("sh: 1: scripts/lint.sh: not found\n")}}}, want: Misbehaved{Err: errors.New("the check \"lint\" exited 127, which is neither 0 nor 1, so it misbehaved:\nsh: 1: scripts/lint.sh: not found\n\nwarning: no rule is set for the check \"lint\"")}},
		{name: "when ParseRuns with a check judged by default exiting -1 of a signal then returns Misbehaved naming it with its code", judged: []Judged{DefaultJudged{Check: "lint", Exited: Exited{Code: -1}}}, want: Misbehaved{Err: errors.New("the check \"lint\" exited -1, which is neither 0 nor 1, so it misbehaved:\n\nwarning: no rule is set for the check \"lint\"")}},
		{name: "when ParseRuns with a misbehaving check before a failing one then returns Misbehaved naming both", judged: []Judged{DefaultJudged{Check: "lint", Exited: Exited{Code: 3, Output: []byte("crashed\n")}}, DefaultJudged{Check: "test", Exited: Exited{Code: 1, Output: []byte("1 failed\n")}}}, want: Misbehaved{Err: errors.New("the check \"lint\" exited 3, which is neither 0 nor 1, so it misbehaved:\ncrashed\n\nwarning: no rule is set for the check \"lint\"\nthe check \"test\" failed:\n1 failed\n\nwarning: no rule is set for the check \"test\"")}},
		{name: "when ParseRuns with a check exiting 1 that a rule judges not-applies then returns Passed", judged: []Judged{ExitJudged{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1, Output: []byte("major bump\n")}}}, want: Passed{}},
		{name: "when ParseRuns with a check exiting 0 that a rule judges passes then returns Passed", judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "no-todo", Exit: Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 0}}}, want: Passed{}},
		{name: "when ParseRuns with a check exiting 1 that a rule judges task-failure then returns Failed naming the rule with the check's output", judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "no-todo", Exit: Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1, Output: []byte("found TODO\n")}}}, want: Failed{Err: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n")}},
		{name: "when ParseRuns with a check exiting 3 that a rule judges a charge to its budget then returns Passed", judged: []Judged{ExitJudged{Check: "test", Judge: ByExit{Rule: "coverage", Exit: Exit{Codes: map[int]Judgment{0: Passes{}, 3: Charges{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 3}}}, want: Passed{}},
		{name: "when ParseRuns with a check exiting 2 that a rule judges workflow-failure by other then returns Misbehaved naming the rule", judged: []Judged{ExitJudged{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 2, Output: []byte("usage\n")}}}, want: Misbehaved{Err: errors.New("the check \"dependency-bump\" exited 2, which the judge of the rule \"dependency-updates\" maps to workflow-failure, so it misbehaved:\nusage\n")}},
		{name: "when ParseRuns with a check exiting 0 that a rule judges workflow-failure by its code then returns Misbehaved naming the rule", judged: []Judged{ExitJudged{Check: "c", Judge: ByExit{Rule: "r", Exit: Exit{Codes: map[int]Judgment{0: WorkflowFailure{}}, Other: Applies{}}}, Exited: Exited{Code: 0}}}, want: Misbehaved{Err: errors.New("the check \"c\" exited 0, which the judge of the rule \"r\" maps to workflow-failure, so it misbehaved:\n")}},
		{name: "when ParseRuns with a judge command exiting 1 that its rule judges task-failure then returns Failed naming the rule with the judge's output", judged: []Judged{CommandJudged{Check: "test", Judge: ByCommand{Rule: "coverage", Command: "scripts/judge-coverage.sh", Exit: Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}}, Verdict: Exited{Code: 1, Output: []byte("too low\n")}}}, want: Failed{Err: errors.New("the judge of the rule \"coverage\" exited 1 after the check \"test\", which it maps to task-failure, so the check failed:\ntoo low\n")}},
		{name: "when ParseRuns with a judge command exiting 0 then returns Passed", judged: []Judged{CommandJudged{Check: "test", Judge: ByCommand{Rule: "coverage", Command: "scripts/judge-coverage.sh", Exit: Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}}, Verdict: Exited{Code: 0, Output: []byte("high enough\n")}}}, want: Passed{}},
		{name: "when ParseRuns with a judge command killed by a signal then returns Misbehaved by other naming the rule", judged: []Judged{CommandJudged{Check: "test", Judge: ByCommand{Rule: "coverage", Command: "scripts/judge-coverage.sh", Exit: Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}}, Verdict: Exited{Code: -1, Output: []byte("cannot measure\n")}}}, want: Misbehaved{Err: errors.New("the judge of the rule \"coverage\" exited -1 after the check \"test\", which it maps to workflow-failure, so the judge misbehaved:\ncannot measure\n")}},
		{name: "when ParseRuns with a check that did not write the exceptions file of its rule then returns Misbehaved naming the rule and the file", judged: []Judged{UnwrittenJudged{Check: "lint", Rule: "linter", File: "out/lint.txt"}}, want: Misbehaved{Err: errors.New("the check \"lint\" did not write \"out/lint.txt\", the exceptions file of the rule \"linter\", so the judgment of the rule is workflow-failure")}},
		{name: "when ParseRuns with a check skipped for a misbehaving one then returns Misbehaved naming both", judged: []Judged{UnwrittenJudged{Check: "build", Rule: "compiles", File: "out/build.txt"}, SkippedCheck{Check: "acceptance", Failed: "build"}}, want: Misbehaved{Err: errors.New("the check \"build\" did not write \"out/build.txt\", the exceptions file of the rule \"compiles\", so the judgment of the rule is workflow-failure\nthe check \"acceptance\" is skipped: the check \"build\" failed")}},
		{name: "when ParseRuns with a check that one rule judges not-applies and another workflow-failure then returns Misbehaved naming the second rule", judged: []Judged{ExitJudged{Check: "c", Judge: ByExit{Rule: "a", Exit: Exit{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}, ExitJudged{Check: "c", Judge: ByExit{Rule: "b", Exit: Exit{Codes: map[int]Judgment{}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Misbehaved{Err: errors.New("the check \"c\" exited 1, which the judge of the rule \"b\" maps to workflow-failure, so it misbehaved:\n")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseRuns(tt.judged)

			if reflect.TypeOf(got) != reflect.TypeOf(tt.want) || fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestMisbehave(t *testing.T) {
	tests := []struct {
		name    string
		outcome interface{ Misbehave(error) Outcome }
		err     error
		want    string
	}{
		{name: "when Misbehave with a failed outcome then returns misbehaved with both errors", outcome: Failed{Err: errors.New("the check \"lint\" failed")}, err: errors.New("cannot read .shampoo/settings.toml"), want: "the check \"lint\" failed\ncannot read .shampoo/settings.toml"},
		{name: "when Misbehave with a misbehaved outcome then returns misbehaved with both errors", outcome: Misbehaved{Err: errors.New("the check \"test\" exited 3")}, err: errors.New("cannot read .shampoo/settings.toml"), want: "the check \"test\" exited 3\ncannot read .shampoo/settings.toml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, misbehaved := tt.outcome.Misbehave(tt.err).(Misbehaved)

			if !misbehaved || got.Err.Error() != tt.want {
				t.Errorf("got %#v, want Misbehaved with %q", got, tt.want)
			}
		})
	}
}

func TestParseExited(t *testing.T) {
	tests := []struct {
		name   string
		status syscall.WaitStatus
		want   Exited
	}{
		{name: "when ParseExited with a shell that exited 0 then returns the code 0 with no signal", status: 0, want: Exited{Code: 0, end: ShellExited{Code: 0}}},
		{name: "when ParseExited with a shell that exited 3 then returns the code 3 with no signal", status: 3 << 8, want: Exited{Code: 3, end: ShellExited{Code: 3}}},
		{name: "when ParseExited with a shell killed by the first signal then returns the signal with no exit code", status: 1, want: Exited{Code: -1, end: ShellKilled{Signal: syscall.SIGHUP}}},
		{name: "when ParseExited with a shell killed by a signal then returns the signal with no exit code", status: 9, want: Exited{Code: -1, end: ShellKilled{Signal: syscall.SIGKILL}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(output []byte, started int64, took time.Duration) bool {
				tt.want.Output, tt.want.Started, tt.want.Took = output, time.UnixMilli(started), took
				return reflect.DeepEqual(ParseExited(tt.status, output, time.UnixMilli(started), took), tt.want)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
