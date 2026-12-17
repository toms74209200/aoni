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
		want   RuleRun
	}{
		{name: "when ParseJudgedRules with nothing judged then returns no rule", judged: nil, want: RuleRun{Violations: map[string]bool{}, WorkflowFailures: map[string]bool{}}},
		{name: "when ParseJudgedRules with a check judged by default then returns no rule", judged: []Judged{DefaultJudged{Check: "lint", Exited: Exited{Code: 1}}}, want: RuleRun{Violations: map[string]bool{}, WorkflowFailures: map[string]bool{}}},
		{name: "when ParseJudgedRules with an exit a rule judges passes then returns the rule neither violated nor failed", judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "no-todo", Exit: Exit{Codes: map[int]Judgment{0: Passes{}}, Other: TaskFailure{}}}, Exited: Exited{Code: 0}}}, want: RuleRun{Violations: map[string]bool{"no-todo": false}, WorkflowFailures: map[string]bool{"no-todo": false}}},
		{name: "when ParseJudgedRules with an exit a rule judges applies then returns the rule neither violated nor failed", judged: []Judged{ExitJudged{Check: "bump", Judge: ByExit{Rule: "updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}, Exited: Exited{Code: 0}}}, want: RuleRun{Violations: map[string]bool{"updates": false}, WorkflowFailures: map[string]bool{"updates": false}}},
		{name: "when ParseJudgedRules with an exit a rule judges not-applies then returns the rule neither violated nor failed", judged: []Judged{ExitJudged{Check: "bump", Judge: ByExit{Rule: "updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}, Exited: Exited{Code: 1}}}, want: RuleRun{Violations: map[string]bool{"updates": false}, WorkflowFailures: map[string]bool{"updates": false}}},
		{name: "when ParseJudgedRules with an exit a rule judges task-failure then returns the rule violated", judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "no-todo", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: RuleRun{Violations: map[string]bool{"no-todo": true}, WorkflowFailures: map[string]bool{"no-todo": false}}},
		{name: "when ParseJudgedRules with an exit a rule judges budget then returns the rule violated", judged: []Judged{ExitJudged{Check: "test", Judge: ByExit{Rule: "coverage", Exit: Exit{Codes: map[int]Judgment{3: Charges{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 3}}}, want: RuleRun{Violations: map[string]bool{"coverage": true}, WorkflowFailures: map[string]bool{"coverage": false}}},
		{name: "when ParseJudgedRules with a judge command its rule judges workflow-failure then returns the rule failed", judged: []Judged{CommandJudged{Check: "test", Judge: ByCommand{Rule: "coverage", Command: "judge.sh", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Verdict: Exited{Code: 2}}}, want: RuleRun{Violations: map[string]bool{"coverage": false}, WorkflowFailures: map[string]bool{"coverage": true}}},
		{name: "when ParseJudgedRules with a judge command its rule judges task-failure then returns the rule violated", judged: []Judged{CommandJudged{Check: "test", Judge: ByCommand{Rule: "coverage", Command: "judge.sh", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Verdict: Exited{Code: 1}}}, want: RuleRun{Violations: map[string]bool{"coverage": true}, WorkflowFailures: map[string]bool{"coverage": false}}},
		{name: "when ParseJudgedRules with a check that did not write the exceptions file of its rule then returns the rule failed", judged: []Judged{UnwrittenJudged{Check: "lint", Rule: "linter", File: "out/lint.txt"}}, want: RuleRun{Violations: map[string]bool{"linter": false}, WorkflowFailures: map[string]bool{"linter": true}}},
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
		{name: "when Faults with no rule then returns Faultless", run: RuleRun{Violations: map[string]bool{}, WorkflowFailures: map[string]bool{}}, want: Faultless{}},
		{name: "when Faults with rules violated whose workflow did not fail then returns Faultless", run: RuleRun{Violations: map[string]bool{"a": true, "b": false}, WorkflowFailures: map[string]bool{"a": false, "b": false}}, want: Faultless{}},
		{name: "when Faults with a rule whose workflow failed then returns Faulted", run: RuleRun{Violations: map[string]bool{"a": false, "b": false}, WorkflowFailures: map[string]bool{"a": false, "b": true}}, want: Faulted{}},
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
		{name: "when ParseRuleRuns with rule runs then returns them in their order", count: Counted{Entries: 2}, records: []LedgerRead{Present{Content: []byte(`{"violations":{"lint":true},"workflow-failures":{"lint":false}}` + "\n")}, Present{Content: []byte(`{"violations":{},"workflow-failures":{}}`)}}, want: []RuleRun{{Violations: map[string]bool{"lint": true}, WorkflowFailures: map[string]bool{"lint": false}}, {Violations: map[string]bool{}, WorkflowFailures: map[string]bool{}}}, wantErr: nil},
		{name: "when ParseRuleRuns with rule runs that cannot be counted then returns the error", count: Uncountable{Err: errors.New("permission denied")}, records: nil, want: nil, wantErr: errors.New("cannot count the rule runs in the ledger: permission denied")},
		{name: "when ParseRuleRuns with a rule run counted but absent then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Absent{}}, want: nil, wantErr: errors.New("the ledger is broken: it counts 1 rule runs but holds no rule run 0")},
		{name: "when ParseRuleRuns with a rule run that cannot be read then returns the error", count: Counted{Entries: 1}, records: []LedgerRead{Unreadable{Err: errors.New("permission denied")}}, want: nil, wantErr: errors.New("cannot read the rule run 0 in the ledger: permission denied")},
		{name: "when ParseRuleRuns with a rule run not read then returns an error", count: Counted{Entries: 1}, records: []LedgerRead{nil}, want: nil, wantErr: errors.New("the rule run 0 in the ledger was not read: <nil>")},
		{name: "when ParseRuleRuns with a rule run that is JSON null then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Present{Content: []byte(`null`)}}, want: nil, wantErr: errors.New("the ledger is broken: the rule run 0 is not one JSON object of the rules violated and of the rules whose workflow failed: null")},
		{name: "when ParseRuleRuns with a rule run without its workflow failures then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Present{Content: []byte(`{"violations":{}}`)}}, want: nil, wantErr: errors.New("the ledger is broken: the rule run 0 is not one JSON object of the rules violated and of the rules whose workflow failed: {\"violations\":{}}")},
		{name: "when ParseRuleRuns with a rule run of the wrong shape then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Present{Content: []byte(`{"violations":{"lint":1},"workflow-failures":{}}`)}}, want: nil, wantErr: errors.New("the ledger is broken: the rule run 0 is not one JSON object of the rules violated and of the rules whose workflow failed: {\"violations\":{\"lint\":1},\"workflow-failures\":{}}")},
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
