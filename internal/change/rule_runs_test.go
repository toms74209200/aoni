//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseJudgedRules(t *testing.T) {
	tests := []struct {
		name   string
		judged []Judged
		want   RuleJudging
	}{
		{name: "when ParseJudgedRules with nothing judged then returns Unruled", judged: nil, want: Unruled{}},
		{name: "when ParseJudgedRules with a check judged by default then returns Unruled", judged: []Judged{DefaultJudged{Check: "lint", Exited: Exited{Code: 1}}}, want: Unruled{}},
		{name: "when ParseJudgedRules with an exit a rule judges passes then returns the rule neither violated nor failed", judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "no-todo", Exit: Exit{Codes: map[int]Judgment{0: Passes{}}, Other: TaskFailure{}}}, Exited: Exited{Code: 0}}}, want: Ruled{Run: RuleRun{"no-todo": RulePassed{}}}},
		{name: "when ParseJudgedRules with an exit a rule judges applies then returns the rule neither violated nor failed", judged: []Judged{ExitJudged{Check: "bump", Judge: ByExit{Rule: "updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}, Exited: Exited{Code: 0}}}, want: Ruled{Run: RuleRun{"updates": RulePassed{}}}},
		{name: "when ParseJudgedRules with an exit a rule judges not-applies then returns the rule neither violated nor failed", judged: []Judged{ExitJudged{Check: "bump", Judge: ByExit{Rule: "updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}, Exited: Exited{Code: 1}}}, want: Ruled{Run: RuleRun{"updates": RulePassed{}}}},
		{name: "when ParseJudgedRules with an exit a rule judges task-failure then returns the rule violated", judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "no-todo", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Ruled{Run: RuleRun{"no-todo": RuleViolated{}}}},
		{name: "when ParseJudgedRules with an exit a rule judges budget then returns the rule violated", judged: []Judged{ExitJudged{Check: "test", Judge: ByExit{Rule: "coverage", Exit: Exit{Codes: map[int]Judgment{3: Charges{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 3}}}, want: Ruled{Run: RuleRun{"coverage": RuleViolated{}}}},
		{name: "when ParseJudgedRules with a judge command its rule judges workflow-failure then returns the rule failed", judged: []Judged{CommandJudged{Check: "test", Judge: ByCommand{Rule: "coverage", Command: "judge.sh", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Verdict: Exited{Code: 2}}}, want: Ruled{Run: RuleRun{"coverage": RuleWorkflowFailed{}}}},
		{name: "when ParseJudgedRules with a judge command its rule judges task-failure then returns the rule violated", judged: []Judged{CommandJudged{Check: "test", Judge: ByCommand{Rule: "coverage", Command: "judge.sh", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Verdict: Exited{Code: 1}}}, want: Ruled{Run: RuleRun{"coverage": RuleViolated{}}}},
		{name: "when ParseJudgedRules with a check that did not write the exceptions file of its rule then returns the rule failed", judged: []Judged{UnwrittenJudged{Check: "lint", Rule: "linter", File: "out/lint.txt"}}, want: Ruled{Run: RuleRun{"linter": RuleWorkflowFailed{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseJudgedRules(tt.judged)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestRuleRunFaults(t *testing.T) {
	tests := []struct {
		name string
		run  RuleRun
		want Faults
	}{
		{name: "when Faults with no rule then returns Faultless", run: RuleRun{}, want: Faultless{}},
		{name: "when Faults with rules violated whose workflow did not fail then returns Faultless", run: RuleRun{"a": RuleViolated{}, "b": RulePassed{}}, want: Faultless{}},
		{name: "when Faults with a rule whose workflow failed then returns Faulted", run: RuleRun{"a": RulePassed{}, "b": RuleWorkflowFailed{}}, want: Faulted{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.run.Faults()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseRuleRuns(t *testing.T) {
	tests := []struct {
		name    string
		count   Count
		records []LedgerRead
		want    []RuleRun
		wantErr error
	}{
		{name: "when ParseRuleRuns with no rule run then returns none", count: Counted{}, records: nil, want: []RuleRun{}, wantErr: nil},
		{name: "when ParseRuleRuns with rule runs then returns them in their order", count: Counted{Entries: 2}, records: []LedgerRead{Present{Content: []byte(`{"lint":"violated","test":"passed"}` + "\n")}, Present{Content: []byte(`{"lint":"workflow-failure"}`)}}, want: []RuleRun{{"lint": RuleViolated{}, "test": RulePassed{}}, {"lint": RuleWorkflowFailed{}}}, wantErr: nil},
		{name: "when ParseRuleRuns with rule runs that cannot be counted then returns the error", count: Uncountable{Err: errors.New("permission denied")}, records: nil, want: nil, wantErr: errors.New("cannot count the rule runs in the ledger: permission denied")},
		{name: "when ParseRuleRuns with a rule run counted but absent then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Absent{}}, want: nil, wantErr: errors.New("the ledger is broken: it counts 1 rule runs but holds no rule run 0")},
		{name: "when ParseRuleRuns with a rule run that cannot be read then returns the error", count: Counted{Entries: 1}, records: []LedgerRead{Unreadable{Err: errors.New("permission denied")}}, want: nil, wantErr: errors.New("cannot read the rule run 0 in the ledger: permission denied")},
		{name: "when ParseRuleRuns with a rule run not read then returns an error", count: Counted{Entries: 1}, records: []LedgerRead{nil}, want: nil, wantErr: errors.New("the rule run 0 in the ledger was not read: <nil>")},
		{name: "when ParseRuleRuns with a rule run that is JSON null then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Present{Content: []byte(`null`)}}, want: nil, wantErr: errors.New("the ledger is broken: the rule run 0 is not one JSON object of the judgment of each rule judged, passed, violated or workflow-failure: null")},
		{name: "when ParseRuleRuns with a rule run that judges no rule then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Present{Content: []byte(`{}`)}}, want: nil, wantErr: errors.New("the ledger is broken: the rule run 0 is not one JSON object of the judgment of each rule judged, passed, violated or workflow-failure: {}")},
		{name: "when ParseRuleRuns with a rule run of the violations and the workflow failures apart then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Present{Content: []byte(`{"violations":{"lint":true},"workflow-failures":{"lint":true}}`)}}, want: nil, wantErr: errors.New("the ledger is broken: the rule run 0 is not one JSON object of the judgment of each rule judged, passed, violated or workflow-failure: {\"violations\":{\"lint\":true},\"workflow-failures\":{\"lint\":true}}")},
		{name: "when ParseRuleRuns with a rule run judging a rule by an unknown word then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Present{Content: []byte(`{"lint":"failed"}`)}}, want: nil, wantErr: errors.New("the ledger is broken: the rule run 0 judges the rule \"lint\" \"failed\", neither passed, violated nor workflow-failure: {\"lint\":\"failed\"}")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRuleRuns(tt.count, func(index RuleRunIndex) LedgerRead {
				return tt.records[index]
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
