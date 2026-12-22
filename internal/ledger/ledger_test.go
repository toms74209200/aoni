//go:build medium

package ledger

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestOpen(t *testing.T) {
	tests := []struct {
		name     string
		branch   string
		creation change.Known
		act      func(l Ledger, commonDir string) any
		want     any
	}{
		{name: "when Open with an entry then returns the SHA-256 of the entry as its name", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return l.Name
		}, want: "923fe53966c6cd9343e11af776cd4b05be315ea4b200b02e4d5dfb0f929b73bf"},
		{name: "when Open with no decisions recorded then returns absent", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return l.Read()
		}, want: change.Absent{}},
		{name: "when Open with decisions recorded then returns recorded and reads them back as one JSON line", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.Record(change.Decisions{Scope: "s", DoneWhen: []change.Word{"d"}, Approach: "a", CommitPlan: []change.Word{"c"}, Why: change.Unreasoned{}, WhyNot: change.Unreasoned{}, Skip: change.Unskipped{}}), l.Read()}
		}, want: []any{change.Recorded{}, change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":false}` + "\n")}}},
		{name: "when Open with decisions recorded then returns them in decisions.json under the ledger of the branch in the common directory", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			recording := l.Record(change.Decisions{Scope: "s", Why: change.Unreasoned{}, WhyNot: change.Unreasoned{}, Skip: change.Unskipped{}})
			content, err := os.ReadFile(filepath.Join(commonDir, "aoni", "changes", "feature", "923fe53966c6cd9343e11af776cd4b05be315ea4b200b02e4d5dfb0f929b73bf", "decisions.json"))
			return []any{recording, string(content), err}
		}, want: []any{change.Recorded{}, `{"scope":"s","done_when":null,"approach":"","commit_plan":null,"skip_human_review":false}` + "\n", nil}},
		{name: "when Open with decisions recorded twice then returns preempted for the second and keeps the first", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.Record(change.Decisions{Scope: "first", Why: change.Unreasoned{}, WhyNot: change.Unreasoned{}, Skip: change.Unskipped{}}), l.Record(change.Decisions{Scope: "second", Why: change.Unreasoned{}, WhyNot: change.Unreasoned{}, Skip: change.Skipped{}}), l.Read()}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Present{Content: []byte(`{"scope":"first","done_when":null,"approach":"","commit_plan":null,"skip_human_review":false}` + "\n")}}},
		{name: "when Open with decisions recorded twice then returns no temporary file left beside the record", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			first := l.Record(change.Decisions{Scope: "first", Why: change.Unreasoned{}, WhyNot: change.Unreasoned{}, Skip: change.Unskipped{}})
			second := l.Record(change.Decisions{Scope: "second", Why: change.Unreasoned{}, WhyNot: change.Unreasoned{}, Skip: change.Unskipped{}})
			left, err := filepath.Glob(filepath.Join(commonDir, "aoni", "*", ".record-*"))
			beside, besideErr := filepath.Glob(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name, ".record-*"))
			return []any{first, second, left, err, beside, besideErr}
		}, want: []any{change.Recorded{}, change.Preempted{}, []string(nil), nil, []string(nil), nil}},
		{name: "when Open with decisions recorded under another branch then returns absent", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{Open(commonDir, "other", change.Known{Entry: "entry"}).Record(change.Decisions{Scope: "s", Why: change.Unreasoned{}, WhyNot: change.Unreasoned{}, Skip: change.Unskipped{}}), l.Read()}
		}, want: []any{change.Recorded{}, change.Absent{}}},
		{name: "when Open with decisions recorded under another entry of the branch then returns absent", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{Open(commonDir, "feature", change.Known{Entry: "another"}).Record(change.Decisions{Scope: "s", Why: change.Unreasoned{}, WhyNot: change.Unreasoned{}, Skip: change.Unskipped{}}), l.Read()}
		}, want: []any{change.Recorded{}, change.Absent{}}},
		{name: "when Open with a directory where the decisions are then returns unreadable", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			if err := os.MkdirAll(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name, "decisions.json"), 0o755); err != nil {
				return err
			}
			return reflect.TypeOf(l.Read())
		}, want: reflect.TypeOf(change.Unreadable{})},
		{name: "when Open with a file where the ledger directory goes then returns record failed", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			if err := os.MkdirAll(filepath.Join(commonDir, "aoni", "changes"), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(commonDir, "aoni", "changes", "feature"), nil, 0o644); err != nil {
				return err
			}
			return reflect.TypeOf(l.Record(change.Decisions{Scope: "s", Why: change.Unreasoned{}, WhyNot: change.Unreasoned{}, Skip: change.Unskipped{}}))
		}, want: reflect.TypeOf(change.RecordFailed{})},
		{name: "when Open with no round declared then returns zero rounds", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return l.Rounds()
		}, want: change.Counted{Entries: 0}},
		{name: "when Open with a round declared twice then returns preempted for the second and counts the round once", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.Declare(1), l.Declare(1), l.Rounds()}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Counted{Entries: 1}}},
		{name: "when Open with one round claimed by many at once then returns one recorded and the rest preempted", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			claims := make(chan change.Recording, 16)
			for range cap(claims) {
				go func() { claims <- l.Declare(1) }()
			}
			counted := map[reflect.Type]int{}
			for range cap(claims) {
				counted[reflect.TypeOf(<-claims)]++
			}
			return []any{counted, l.Rounds()}
		}, want: []any{map[reflect.Type]int{reflect.TypeOf(change.Recorded{}): 1, reflect.TypeOf(change.Preempted{}): 15}, change.Counted{Entries: 1}}},
		{name: "when Open with two rounds declared then returns two rounds", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.Declare(1), l.Declare(2), l.Rounds()}
		}, want: []any{change.Recorded{}, change.Recorded{}, change.Counted{Entries: 2}}},
		{name: "when Open with a file where the declarations are then returns uncountable", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			if err := os.MkdirAll(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name, "declarations"), nil, 0o644); err != nil {
				return err
			}
			return reflect.TypeOf(l.Rounds())
		}, want: reflect.TypeOf(change.Uncountable{})},
		{name: "when Open with two failed runs of a round and a direction then returns two failures there and none elsewhere", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.Fail(1, 0, 1), l.Fail(1, 0, 2), l.Fail(1, 0, 2), l.Failures(1, 0), l.Failures(1, 1), l.Failures(2, 0)}
		}, want: []any{change.Recorded{}, change.Recorded{}, change.Preempted{}, change.Counted{Entries: 2}, change.Counted{Entries: 0}, change.Counted{Entries: 0}}},
		{name: "when Open with a question asked then returns it with one question asked and none answered", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.Ask(0, change.Question{Decision: "d", Alternatives: "a", Tradeoffs: "t"}), l.Asked(), l.Answered(), l.AskedQuestion(0), l.GivenAnswer(0)}
		}, want: []any{change.Recorded{}, change.Counted{Entries: 1}, change.Counted{Entries: 0}, change.Present{Content: []byte(`{"decision":"d","alternatives":"a","tradeoffs":"t"}` + "\n")}, change.Absent{}}},
		{name: "when Open with a question answered then returns the answer", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.Answer(0, change.Answer{Answer: "yes"}), l.Answer(0, change.Answer{Answer: "no"}), l.Answered(), l.GivenAnswer(0)}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Counted{Entries: 1}, change.Present{Content: []byte(`{"answer":"yes"}` + "\n")}}},
		{name: "when Open with a stop then returns an empty stop record and one stop", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.Stop(0), l.Stop(0), l.Stopped(), l.Stops(0), l.Stops(1)}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Counted{Entries: 1}, change.Present{Content: []byte{}}, change.Absent{}}},
		{name: "when Open with a task filed twice then returns preempted for the second and reads it filed under its review and thread only", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.File(1, 2), l.File(1, 2), l.Filed(1, 2), l.Filed(1, 1), l.Filed(0, 2)}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Present{Content: []byte{}}, change.Absent{}, change.Absent{}}},
		{name: "when Open with a task filed then returns it under filed in the ledger of the branch", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			recording := l.File(0, 1)
			_, err := os.Stat(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name, "filed", "0", "1"))
			return []any{recording, err}
		}, want: []any{change.Recorded{}, nil}},
		{name: "when Open with a finding disputed twice then returns preempted for the second and reads the first under its review and id only", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.Dispute(1, 2, change.Dispute{Reason: "first"}), l.Dispute(1, 2, change.Dispute{Reason: "second"}), l.Disputed(1, 2), l.Disputed(1, 1), l.Disputed(0, 2)}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Present{Content: []byte(`{"reason":"first"}` + "\n")}, change.Absent{}, change.Absent{}}},
		{name: "when Open with a finding disputed then returns it in disputes/<review>/<id>.json in the ledger of the branch", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			recording := l.Dispute(0, 1, change.Dispute{Reason: "r"})
			content, err := os.ReadFile(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name, "disputes", "0", "1.json"))
			return []any{recording, string(content), err}
		}, want: []any{change.Recorded{}, `{"reason":"r"}` + "\n", nil}},
		{name: "when Open with one finding disputed by many at once then returns one recorded and the rest preempted", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			claims := make(chan change.Recording, 16)
			for range cap(claims) {
				go func() { claims <- l.Dispute(0, 1, change.Dispute{Reason: "r"}) }()
			}
			counted := map[reflect.Type]int{}
			for range cap(claims) {
				counted[reflect.TypeOf(<-claims)]++
			}
			return counted
		}, want: map[reflect.Type]int{reflect.TypeOf(change.Recorded{}): 1, reflect.TypeOf(change.Preempted{}): 15}},
		{name: "when Open with a stop over time then returns the stop with its checks and one stop", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.StopOverBudget(0, change.OverBudget{Checks: []string{"lint"}}), l.Stop(0), l.Stopped(), l.Stops(0)}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Counted{Entries: 1}, change.Present{Content: []byte(`{"checks":["lint"]}` + "\n")}}},
		{name: "when Open with a stop over the budget of a rule then returns the stop with its rules", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.StopOverBudget(0, change.OverBudget{Checks: []string{"lint"}, Rules: []string{"no-todo"}}), l.Stopped(), l.Stops(0)}
		}, want: []any{change.Recorded{}, change.Counted{Entries: 1}, change.Present{Content: []byte(`{"checks":["lint"],"rules":["no-todo"]}` + "\n")}}},
		{name: "when Open with rule runs then returns them counted and read back under their direction", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.RuleRuns.Record(1, 0, change.TransitionRun{Transition: change.OnTask, Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}), l.RuleRuns.Record(1, 0, change.TransitionRun{Transition: change.OnTask, Rules: change.RuleRun{}}), l.RuleRuns.Record(1, 1, change.TransitionRun{Transition: change.OnTask, Rules: change.RuleRun{"no-todo": change.RuleWorkflowFailed{}}}), l.RuleRuns.Count(1), l.RuleRuns.Count(0), l.RuleRuns.Read(1, 0), l.RuleRuns.Read(1, 1), l.RuleRuns.Read(0, 0)}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Recorded{}, change.Counted{Entries: 2}, change.Counted{}, change.Present{Content: []byte(`{"transition":"task","rules":{"no-todo":"violated"}}` + "\n")}, change.Present{Content: []byte(`{"transition":"task","rules":{"no-todo":"workflow-failure"}}` + "\n")}, change.Absent{}}},
		{name: "when Open with a rule run at edit then returns it in one order with the rule runs at task, preempting the same index", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.RuleRuns.Record(1, 0, change.TransitionRun{Transition: change.OnEdit, Rules: change.RuleRun{"no-todo": change.RuleWorkflowFailed{}}}), l.RuleRuns.Record(1, 0, change.TransitionRun{Transition: change.OnTask, Rules: change.RuleRun{"no-todo": change.RulePassed{}}}), l.RuleRuns.Record(1, 1, change.TransitionRun{Transition: change.OnTask, Rules: change.RuleRun{"no-todo": change.RulePassed{}}}), l.RuleRuns.Count(1), l.RuleRuns.Read(1, 0), l.RuleRuns.Read(1, 1)}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Recorded{}, change.Counted{Entries: 2}, change.Present{Content: []byte(`{"transition":"edit","rules":{"no-todo":"workflow-failure"}}` + "\n")}, change.Present{Content: []byte(`{"transition":"task","rules":{"no-todo":"passed"}}` + "\n")}}},
		{name: "when Open with timed runs then returns them counted and read back under their direction", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.Time(1, 0, change.Overruns{"lint": true}), l.Time(1, 0, change.Overruns{"lint": false}), l.Time(1, 1, change.Overruns{"lint": false, "test": true}), l.Timings(1), l.Timings(0), l.Timing(1, 0), l.Timing(1, 1), l.Timing(0, 0)}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Recorded{}, change.Counted{Entries: 2}, change.Counted{Entries: 0}, change.Present{Content: []byte(`{"lint":true}` + "\n")}, change.Present{Content: []byte(`{"lint":false,"test":true}` + "\n")}, change.Absent{}}},
		{name: "when Open with an edit passed twice then returns the last pass", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.EditPassed(), l.PassEdit(change.EditPass{Tree: "first"}), l.PassEdit(change.EditPass{Tree: "second"}), l.EditPassed(), l.EditFailed()}
		}, want: []any{change.Absent{}, nil, nil, change.Present{Content: []byte(`{"tree":"second"}` + "\n")}, change.Absent{}}},
		{name: "when Open with an edit failed twice then returns the last failure", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.FailEdit(change.EditFailure{Tree: "first", Report: "r1"}), l.FailEdit(change.EditFailure{Tree: "second", Report: "r2"}), l.EditFailed(), l.EditPassed()}
		}, want: []any{nil, nil, change.Present{Content: []byte(`{"tree":"second","report":"r2"}` + "\n")}, change.Absent{}}},
		{name: "when Open with an edit misbehaving twice then returns the last misbehavior apart from the failure", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.MisbehaveEdit(change.EditMisbehavior{Tree: "first", Report: "r1"}), l.MisbehaveEdit(change.EditMisbehavior{Tree: "second", Report: "r2"}), l.EditMisbehaved(), l.EditFailed(), l.EditPassed()}
		}, want: []any{nil, nil, change.Present{Content: []byte(`{"tree":"second","report":"r2"}` + "\n")}, change.Absent{}, change.Absent{}}},
		{name: "when Open with statistics recorded by the scoped change of another branch then returns them shared by every ledger", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			other := Open(commonDir, "other", change.Known{Entry: "another"})
			return []any{other.Record(change.Decisions{Scope: "s", Why: change.Unreasoned{}, WhyNot: change.Unreasoned{}, Skip: change.Unskipped{}}), l.Statistics(), other.ReviewWorkflow(0, change.WorkflowReview{Of: change.NamedChange{Change: "other"}}), other.ReviewWorkflow(0, change.WorkflowReview{Of: change.NamedChange{Change: "other"}}), l.Statistics(), l.Statistic(0), l.Statistic(1)}
		}, want: []any{change.Recorded{}, change.Counted{Entries: 0}, change.Recorded{}, change.Preempted{}, change.Counted{Entries: 1}, change.Present{Content: []byte(`{"review":"workflow","change":"other"}` + "\n")}, change.Absent{}}},
		{name: "when Open with statistics recorded before anything of the change then returns recorded", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.ReviewWorkflow(0, change.WorkflowReview{Of: change.NamedChange{Change: "feature"}}), l.Statistic(0)}
		}, want: []any{change.Recorded{}, change.Present{Content: []byte(`{"review":"workflow","change":"feature"}` + "\n")}}},
		{name: "when Open with the direction of a human recorded after a workflow review then returns it beside the review", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return []any{l.ReviewWorkflow(0, change.WorkflowReview{Of: change.NamedChange{Change: "feature"}}), l.DirectProcess(0, change.HumanDirection{Direction: change.Answer{Answer: "a"}}), l.DirectProcess(1, change.HumanDirection{Direction: change.Answer{Answer: "a"}}), l.Statistic(1)}
		}, want: []any{change.Recorded{}, change.Preempted{}, change.Recorded{}, change.Present{Content: []byte(`{"direction":{"answer":"a"}}` + "\n")}}},
		{name: "when Open with a legacy done file then returns declared", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			if err := os.MkdirAll(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name, "done"), nil, 0o644); err != nil {
				return err
			}
			return l.LegacyDone()
		}, want: change.Declared{}},
		{name: "when Open with no legacy done file then returns undeclared", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return l.LegacyDone()
		}, want: change.Undeclared{}},
		{name: "when Open with a legacy approval then returns its content", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			if err := os.MkdirAll(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name, "approval.json"), []byte(`{"tree":"t"}`), 0o644); err != nil {
				return err
			}
			return []any{l.LegacyApproval(), l.Approval(0)}
		}, want: []any{change.Present{Content: []byte(`{"tree":"t"}`)}, change.Absent{}}},
		{name: "when Open with no tokens recorded then returns none", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			records, err := l.Spent()
			return []any{records, err}
		}, want: []any{[][]byte(nil), nil}},
		{name: "when Open with the tokens of two stops recorded then returns recorded for each and reads both back", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			first := l.Spend(change.Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4})
			second := l.Spend(change.Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4})
			records, err := l.Spent()
			return []any{first, second, records, err}
		}, want: []any{change.Recorded{}, change.Recorded{}, [][]byte{[]byte(`{"input":1,"cache-creation":2,"cache-read":3,"output":4}` + "\n"), []byte(`{"input":1,"cache-creation":2,"cache-read":3,"output":4}` + "\n")}, nil}},
		{name: "when Open with tokens that cannot be listed then returns an error", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			if err := os.MkdirAll(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name, "tokens"), nil, 0o644); err != nil {
				return err
			}
			_, err := l.Spent()
			return err != nil
		}, want: true},
		{name: "when Open with a record of tokens that cannot be read then returns an error", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			if err := os.MkdirAll(filepath.Join(commonDir, "aoni", "changes", "feature", l.Name, "tokens", "broken.json"), 0o755); err != nil {
				return err
			}
			_, err := l.Spent()
			return err != nil
		}, want: true},
		{name: "when Open with the common directory then returns a hold whose release succeeds", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			held, ok := l.Hold().(change.Held)
			if !ok {
				return held
			}
			return []any{held.Release(), reflect.TypeOf(l.Hold())}
		}, want: []any{nil, reflect.TypeOf(change.Held{})}},
		{name: "when Open with a common directory that does not exist then returns unheld", branch: "feature", creation: change.Known{Entry: "entry"}, act: func(l Ledger, commonDir string) any {
			return reflect.TypeOf(Open(filepath.Join(commonDir, "missing"), "feature", change.Known{Entry: "entry"}).Hold())
		}, want: reflect.TypeOf(change.Unheld{})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commonDir := t.TempDir()
			l := Open(commonDir, tt.branch, tt.creation)

			got := tt.act(l, commonDir)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Open() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestOpenUnchecked(t *testing.T) {
	tests := []struct {
		name         string
		arrange      *exec.Cmd
		branch       string
		creation     change.Known
		passes       []change.EditPass
		failures     []change.EditFailure
		misbehaviors []change.EditMisbehavior
		want         change.Edit
		wantErr      string
	}{
		{name: "when Open with no edit check recorded and work on the branch head then returns nothing unchecked", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), branch: "feature", creation: change.Known{Entry: "entry"}, want: change.Unedited{}, wantErr: `<nil>`},
		{name: "when Open with no edit check recorded and a changed and an untracked file then returns the working tree with both paths ended by NUL", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second && printf 'z\n' > a.txt && printf 'd\n' > d.txt`), branch: "feature", creation: change.Known{Entry: "entry"}, want: change.Edited{Tree: "7409f9bc6e4466a07312c0cfeaa841fe7c7d912d", Changed: "a.txt\x00d.txt\x00"}, wantErr: `<nil>`},
		{name: "when Open with an edit passed on the working tree then returns nothing unchecked", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second && printf 'z\n' > a.txt && printf 'd\n' > d.txt`), branch: "feature", creation: change.Known{Entry: "entry"}, passes: []change.EditPass{{Tree: "7409f9bc6e4466a07312c0cfeaa841fe7c7d912d"}}, want: change.Unedited{}, wantErr: `<nil>`},
		{name: "when Open with a file added since the edit that passed then returns its path as unchecked", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), branch: "feature", creation: change.Known{Entry: "entry"}, passes: []change.EditPass{{Tree: "08585692ce06452da6f82ae66b90d98b55536fca"}}, want: change.Edited{Tree: "f4b354863caa9cea99b95422c9dab70465757d87", Changed: "b.txt\x00"}, wantErr: `<nil>`},
		{name: "when Open with a file removed since the edit that passed then returns its path as unchecked", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second && git reset -q --hard HEAD~1`), branch: "feature", creation: change.Known{Entry: "entry"}, passes: []change.EditPass{{Tree: "f4b354863caa9cea99b95422c9dab70465757d87"}}, want: change.Edited{Tree: "08585692ce06452da6f82ae66b90d98b55536fca", Changed: "b.txt\x00"}, wantErr: `<nil>`},
		{name: "when Open with a file renamed since the edit that passed then returns the old and the new path as unchecked", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && printf '1\n2\n3\n4\n5\n' > a.txt && git add a.txt && git commit -q -m first && git mv a.txt c.txt && printf '1\n2\n3\n4\n6\n' > c.txt`), branch: "feature", creation: change.Known{Entry: "entry"}, passes: []change.EditPass{{Tree: "c2198acc77776c79895429177e90f30bd09b62df"}}, want: change.Edited{Tree: "2b048cc3d08edcb97637dbefee4cf7a0370f339e", Changed: "a.txt\x00c.txt\x00"}, wantErr: `<nil>`},
		{name: "when Open with an edit passed twice then returns what is unchecked since the last pass", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), branch: "feature", creation: change.Known{Entry: "entry"}, passes: []change.EditPass{{Tree: "f4b354863caa9cea99b95422c9dab70465757d87"}, {Tree: "08585692ce06452da6f82ae66b90d98b55536fca"}}, want: change.Edited{Tree: "f4b354863caa9cea99b95422c9dab70465757d87", Changed: "b.txt\x00"}, wantErr: `<nil>`},
		{name: "when Open with an edit failed twice on the working tree then returns the last failure", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), branch: "feature", creation: change.Known{Entry: "entry"}, failures: []change.EditFailure{{Tree: "f4b354863caa9cea99b95422c9dab70465757d87", Report: "r1"}, {Tree: "f4b354863caa9cea99b95422c9dab70465757d87", Report: "r2"}}, want: change.Refailed{Report: "r2"}, wantErr: `<nil>`},
		{name: "when Open with an edit misbehaving twice on the working tree then returns the last misbehavior apart from the failure of another tree", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), branch: "feature", creation: change.Known{Entry: "entry"}, failures: []change.EditFailure{{Tree: "08585692ce06452da6f82ae66b90d98b55536fca", Report: "r0"}}, misbehaviors: []change.EditMisbehavior{{Tree: "f4b354863caa9cea99b95422c9dab70465757d87", Report: "r1"}, {Tree: "f4b354863caa9cea99b95422c9dab70465757d87", Report: "r2"}}, want: change.Remisbehaved{Report: "r2"}, wantErr: `<nil>`},
		{name: "when Open with an edit passed on a tree the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), branch: "feature", creation: change.Known{Entry: "entry"}, passes: []change.EditPass{{Tree: "c2198acc77776c79895429177e90f30bd09b62df"}}, want: nil, wantErr: `cannot read what changed since the last edit check that passed: exit status 128`},
		{name: "when Open with no commit on the branch and no edit check recorded then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main`), branch: "feature", creation: change.Known{Entry: "entry"}, want: nil, wantErr: `cannot read the tree of the branch head: exit status 128`},
		{name: "when Open with a directory outside a repository then returns an error", arrange: exec.Command("sh", "-c", `true`), branch: "feature", creation: change.Known{Entry: "entry"}, want: nil, wantErr: `cannot compute the hash of the working tree: exit status 128`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			l := Open(t.TempDir(), tt.branch, tt.creation)
			for _, pass := range tt.passes {
				if err := l.PassEdit(pass); err != nil {
					t.Fatalf("arrange: %v", err)
				}
			}
			for _, failure := range tt.failures {
				if err := l.FailEdit(failure); err != nil {
					t.Fatalf("arrange: %v", err)
				}
			}
			for _, misbehavior := range tt.misbehaviors {
				if err := l.MisbehaveEdit(misbehavior); err != nil {
					t.Fatalf("arrange: %v", err)
				}
			}

			got, err := l.Unchecked()

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
