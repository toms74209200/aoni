//go:build small

package cli

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func TestRunRecordingCheckRuns(t *testing.T) {
	tests := []struct {
		name       string
		of         change.ChangeName
		decisions  string
		edited     change.Edited
		args       []string
		checks     []change.CheckFile
		rules      []change.RuleFile
		exited     map[change.Command]change.Exited
		unrun      map[change.Command]error
		settings   string
		recordErr  error
		stderr     io.Writer
		want       int
		wantErr    string
		wantRuns   []change.CheckRun
		wantStderr string
		wantStdout string
	}{
		{name: "when Run with guard task then returns 0 recording the run of each check for the change", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\n")}, {Name: "test", Content: []byte("command = \"test\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.UnixMilli(1000), time.Second), "test": change.ParseExited(0, nil, time.UnixMilli(2000), time.Minute)}, want: 0, wantErr: "<nil>", wantRuns: []change.CheckRun{
			{Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, Started: time.UnixMilli(1000), Check: "lint", Transition: "task", End: change.ShellExited{Code: 0}, Took: time.Second},
			{Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, Started: time.UnixMilli(2000), Check: "test", Transition: "task", End: change.ShellExited{Code: 0}, Took: time.Minute},
		}},
		{name: "when Run with guard edit then returns 0 recording the run of the check at edit", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "edit"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\n")}, {Name: "test", Content: []byte("command = \"test\"\n")}}, rules: []change.RuleFile{{Name: "lint", Content: []byte("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.Time{}, 0)}, want: 0, wantErr: "<nil>", wantRuns: []change.CheckRun{
			{Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, Check: "lint", Transition: "edit", End: change.ShellExited{Code: 0}},
		}},
		{name: "when Run with guard task and a check another one needs failing then returns 1 recording no run of the one skipped", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\n")}, {Name: "test", Content: []byte("command = \"test\"\nneeds = [\"lint\"]\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(1<<8, nil, time.Time{}, 0)}, want: 1, wantErr: "the check \"lint\" failed:\n\nwarning: no rule is set for the check \"lint\"\nthe check \"test\" is skipped: the check \"lint\" failed", wantRuns: []change.CheckRun{
			{Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, Check: "lint", Transition: "task", End: change.ShellExited{Code: 1}},
		}},
		{name: "when Run with guard task and a judge command then returns 0 recording the run of the check without that of the judge", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\n")}}, rules: []change.RuleFile{{Name: "few-todos", Content: []byte("check = \"lint\"\ntransitions = [\"task\"]\njudge = { command = \"count\", exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(1<<8, nil, time.Time{}, 0), "count": {}}, want: 0, wantErr: "<nil>", wantRuns: []change.CheckRun{
			{Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, Check: "lint", Transition: "task", End: change.ShellExited{Code: 1}},
		}},
		{name: "when Run with guard task and a check whose shell cannot be started then returns 2 recording no run", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\n")}}, unrun: map[change.Command]error{"lint": errors.New("no sh")}, want: 2, wantErr: "cannot run the check \"lint\": no sh"},
		{name: "when Run with guard task and settings that are broken after the check ran then returns 2 having recorded the run", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\nsize = \"small\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.Time{}, 0)}, settings: "test-sizes = 1\n", want: 2, wantErr: "[test-sizes] of .shampoo/settings.toml is not a table", wantRuns: []change.CheckRun{
			{Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, Check: "lint", Transition: "task", End: change.ShellExited{Code: 0}},
		}},
		{name: "when Run with guard task and a run that cannot be recorded then returns 0 as without the failure telling it on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.Time{}, 0)}, recordErr: errors.New("disk full"), want: 0, wantErr: "<nil>", wantStderr: "cannot record the run of the check \"lint\" in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with guard task and a failing check whose run cannot be recorded then returns 1 as without the failure telling it on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(1<<8, nil, time.Time{}, 0)}, recordErr: errors.New("disk full"), want: 1, wantErr: "the check \"lint\" failed:\n\nwarning: no rule is set for the check \"lint\"", wantStderr: "cannot record the run of the check \"lint\" in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with guard task and neither the telemetry nor stderr to write to then returns 2 with the write error", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.Time{}, 0)}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), want: 2, wantErr: "cannot report the run of a check left out of the telemetry: invalid argument"},
		{name: "when Run with hook edit then returns 0 recording the run of the check at edit", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"hook", "edit"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\n")}}, rules: []change.RuleFile{{Name: "lint", Content: []byte("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.Time{}, 0)}, want: 0, wantErr: "<nil>", wantRuns: []change.CheckRun{
			{Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, Check: "lint", Transition: "edit", End: change.ShellExited{Code: 0}},
		}, wantStdout: "{\"code\":0,\"report\":\"\"}\n"},
		{name: "when Run with hook edit and a run that cannot be recorded then returns 0 with the failure in the report alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"hook", "edit"}, checks: []change.CheckFile{{Name: "lint", Content: []byte("command = \"lint\"\n")}}, rules: []change.RuleFile{{Name: "lint", Content: []byte("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.Time{}, 0)}, recordErr: errors.New("disk full"), want: 0, wantErr: "<nil>", wantStdout: "{\"code\":0,\"report\":\"cannot record the run of the check \\\"lint\\\" in the telemetry, which changes nothing else: disk full\\n\"}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			none := func() change.Count {
				return change.Counted{}
			}
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Name: tt.of.ID,
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return change.Present{Content: []byte(tt.decisions)}
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked:    none,
					Answered: none,
					Stopped:  none,
					Directed: none,
					Rounds:   none,
					Reviewed: none,
					Unchecked: func() (change.Edit, error) {
						return tt.edited, nil
					},
					PassEdit: func(change.EditPass) error {
						return nil
					},
					RuleRuns: ledger.RuleRuns{
						Count: func(change.NextDirection) change.Count {
							return change.Counted{}
						},
						Record: func(change.NextDirection, change.RuleRunIndex, change.TransitionRun) change.Recording {
							return change.Recorded{}
						},
					},
					Declare: func(change.Round) change.Recording {
						return change.Recorded{}
					},
					Failures: func(change.Round, change.NextDirection) change.Count {
						return change.Counted{}
					},
					Fail: func(change.Round, change.NextDirection, change.FailedRun) change.Recording {
						return change.Recorded{}
					},
				}
			}
			head := func() (change.Branches, error) {
				return change.Branches{Current: tt.of.Branch}, nil
			}
			commonDir := func() (string, error) {
				return tt.name, nil
			}
			creation := func(string) (change.Creation, error) {
				return change.Known{}, nil
			}
			tree := func() (string, error) {
				return string(tt.edited.Tree), nil
			}
			readSettings := func(string) ([]byte, error) {
				return []byte(tt.settings), nil
			}
			readChecks := func(string) ([]change.CheckFile, error) {
				return tt.checks, nil
			}
			readRules := func(string) ([]change.RuleFile, error) {
				return tt.rules, nil
			}
			changed := func(change.Known, change.Tree) (string, error) {
				return tt.edited.Changed, nil
			}
			runCheck := func(_ string, command change.Command) (change.Exited, error) {
				return tt.exited[command], tt.unrun[command]
			}
			var runs []change.CheckRun
			recordCheckRun := func(dir string, run change.CheckRun) error {
				if tt.recordErr == nil && dir == tt.name {
					runs = append(runs, run)
				}
				return tt.recordErr
			}
			var stdout, stderr bytes.Buffer

			got, err := Run(tt.args, head, commonDir, creation, commonDir, tree, nil, nil, nil, nil, readSettings, open, readChecks, readRules, changed, nil, nil, nil, nil, runCheck, nil, recordCheckRun, func(string, change.ChangeName, change.Sighting) error { return nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, time.Now, nil, nil, nil, nil, nil, nil, nil, strings.NewReader(tt.settings), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(runs, tt.wantRuns) || stderr.String() != tt.wantStderr || stdout.String() != tt.wantStdout {
				t.Errorf("got %d, %v, runs %+v, stderr %q, stdout %q, want %d, %s, runs %+v, stderr %q, stdout %q", got, err, runs, stderr.String(), stdout.String(), tt.want, tt.wantErr, tt.wantRuns, tt.wantStderr, tt.wantStdout)
			}
		})
	}
}

func TestRunRecordingStates(t *testing.T) {
	tests := []struct {
		name         string
		of           change.ChangeName
		created      change.Known
		args         []string
		stdin        string
		decisions    []change.LedgerRead
		rounds       change.Count
		reviewed     change.Count
		findings     change.LedgerRead
		approval     change.LedgerRead
		tree         string
		approved     []change.Decision
		approvedErr  error
		already      change.Decision
		mergeErr     error
		settings     string
		recordErr    error
		stderr       io.Writer
		start        time.Time
		tick         time.Duration
		random       float64
		want         int
		wantErr      string
		wantSighting []change.Sighting
		wantStderr   string
		wantStdout   string
	}{
		{name: "when Run with agree in Scoping then returns 0 recording the Scoping it finds since the creation of the branch before the Editing it moves to", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: `{"why":"w","why_not":"n","scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, decisions: []change.LedgerRead{change.Absent{}, change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, want: 0, wantErr: "<nil>", wantSighting: []change.Sighting{change.Found{State: change.Scoping{Agreeing: change.FirstScope{}}, Seen: 1700000000000, Entered: new(change.Instant(1600000000000))}, change.Moved{State: change.Editing{Sent: change.Unsent{}}, At: 1700000001000}}},
		{name: "when Run with agree and decisions that are refused then returns 1 recording the state it finds alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: "{}", decisions: []change.LedgerRead{change.Absent{}}, want: 1, wantErr: "the decisions lack \"approach\"", wantSighting: []change.Sighting{change.Found{State: change.Scoping{Agreeing: change.FirstScope{}}, Seen: 1700000000000, Entered: new(change.Instant(1600000000000))}}},
		{name: "when Run with agree and an argument it does not take then returns 2 recording nothing", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree", "x"}, decisions: []change.LedgerRead{change.Absent{}}, want: 2, wantErr: "usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|init|version|help"},
		{name: "when Run with agree and decisions that cannot be read then returns 2 recording nothing", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, decisions: []change.LedgerRead{change.Unreadable{Err: errors.New("permission denied")}}, want: 2, wantErr: "cannot read the ledger: permission denied"},
		{name: "when Run with agree and a ledger that cannot be read again after it then returns 0 recording the state it finds alone telling the failure on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: `{"why":"w","why_not":"n","scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, decisions: []change.LedgerRead{change.Absent{}, change.Unreadable{Err: errors.New("permission denied")}}, want: 0, wantErr: "<nil>", wantSighting: []change.Sighting{change.Found{State: change.Scoping{Agreeing: change.FirstScope{}}, Seen: 1700000000000, Entered: new(change.Instant(1600000000000))}}, wantStderr: "cannot record the state of the change in the telemetry, which changes nothing else: cannot read the ledger: permission denied\n"},
		{name: "when Run with agree and states that cannot be recorded then returns 0 as without the failures telling them on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: `{"why":"w","why_not":"n","scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, decisions: []change.LedgerRead{change.Absent{}, change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, recordErr: errors.New("disk full"), want: 0, wantErr: "<nil>", wantStderr: "cannot record the state of the change in the telemetry, which changes nothing else: disk full\ndisk full\n"},
		{name: "when Run with agree and neither the telemetry nor stderr to write to then returns 2 with the write error", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: `{"why":"w","why_not":"n","scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, decisions: []change.LedgerRead{change.Absent{}, change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), want: 2, wantErr: "cannot report the state left out of the telemetry: invalid argument"},
		{name: "when Run with guard edit in PR then returns 0 recording nothing as the pull request is not read", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"guard", "edit"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", want: 0, wantErr: "<nil>"},
		{name: "when Run with hook edit in PR then returns 0 recording nothing", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"hook", "edit"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", want: 0, wantErr: "<nil>", wantStdout: "{\"code\":0,\"report\":\"\"}\n"},
		{name: "when Run with hook edit in Scoping and a state that cannot be recorded then returns 0 with the failure in the report alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"hook", "edit"}, decisions: []change.LedgerRead{change.Absent{}}, recordErr: errors.New("disk full"), want: 0, wantErr: "<nil>", wantStdout: "{\"code\":0,\"report\":\"cannot record the state of the change in the telemetry, which changes nothing else: disk full\\n\"}\n"},
		{name: "when Run with next in PR and a pull request it merges then returns 0 recording PR before the Merged it moves to", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.MergeNow{Number: 7, Merged: change.Merged{By: change.ApprovedByUnknown{}}}}, want: 0, wantErr: "<nil>", wantSighting: []change.Sighting{change.Found{State: change.PR{}, Seen: 1700000000000}, change.Moved{State: change.Merged{By: change.ApprovedByUnknown{}}, At: 1700000001000}}, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n"},
		{name: "when Run with next in PR and a merge that is refused then returns 2 recording PR alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.MergeNow{Number: 7, Merged: change.Merged{By: change.ApprovedByUnknown{}}}}, mergeErr: errors.New("exit status 1"), want: 2, wantErr: "cannot merge the pull request 7: exit status 1", wantSighting: []change.Sighting{change.Found{State: change.PR{}, Seen: 1700000000000}}},
		{name: "when Run with next in PR and a wait over its limit then returns 2 recording PR alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", settings: "[orchestrator]\nmax-wait-minutes = 1\n", approved: []change.Decision{change.Waiting{Approval: change.Approval{By: change.ApprovedByUnknown{}}, Since: time.UnixMilli(1600000000000), For: change.MergeUnknown{}}}, want: 2, wantErr: "add-greeting has waited for its checks since 2020-09-13T12:26:40Z, longer than [orchestrator] max-wait-minutes (1)", wantSighting: []change.Sighting{change.Found{State: change.PR{}, Seen: 1700000000000}}},
		{name: "when Run with next in PR and a pull request that cannot be read then returns 2 recording nothing", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approvedErr: errors.New("exit status 1"), want: 2, wantErr: "exit status 1"},
		{name: "when Run with next in PR and a pull request found merged then returns 0 recording Merged as found", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.Settled{State: change.Merged{By: change.ApprovedByUnknown{}}}}, want: 0, wantErr: "<nil>", wantSighting: []change.Sighting{change.Found{State: change.Merged{By: change.ApprovedByUnknown{}}, Seen: 1700000000000}}, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n"},
		{name: "when Run with next --wait in PR and a check that fails at the third look then returns 0 recording the state at each look", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next", "--wait"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.Waiting{Approval: change.Approval{By: change.ApprovedByUnknown{}}, Since: time.UnixMilli(1700000000000), For: change.MergeUnknown{}}, change.Waiting{Approval: change.Approval{By: change.ApprovedByUnknown{}}, Since: time.UnixMilli(1700000000000), For: change.MergeUnknown{}}, change.Settled{State: change.Failing{Fault: change.Conflicted{Base: "master"}}}}, random: 0.5, want: 0, wantErr: "<nil>", wantSighting: []change.Sighting{change.Found{State: change.PR{}, Seen: 1700000001000}, change.Found{State: change.PR{}, Seen: 1700000005000}, change.Found{State: change.Failing{Fault: change.Conflicted{Base: "master"}}, Seen: 1700000009000}}, wantStderr: "waiting for GitHub to find whether the pull request conflicts; checking again in 22.5s\nwaiting for GitHub to find whether the pull request conflicts; checking again in 45s\n", wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":null,\"conflict\":{\"base\":\"master\"},\"reviews\":null,\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
		{name: "when Run with agree in PR and a pull request that merged then returns 1 recording Merged as found", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: `{"why":"w","why_not":"n","scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", already: change.Settled{State: change.Merged{By: change.ApprovedByUnknown{}}}, want: 1, wantErr: "the pull request of this change is merged; aoni agree leaves Scoping only", wantSighting: []change.Sighting{change.Found{State: change.Merged{By: change.ApprovedByUnknown{}}, Seen: 1700000000000}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			none := func() change.Count {
				return change.Counted{}
			}
			nextRead, stopReading := iter.Pull(slices.Values(tt.decisions))
			defer stopReading()
			var read change.LedgerRead
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Name: tt.of.ID,
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						if later, more := nextRead(); more {
							read = later
						}
						return read
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked:    none,
					Answered: none,
					Stopped:  none,
					Directed: none,
					Rounds: func() change.Count {
						return cmp.Or[change.Count](tt.rounds, change.Counted{})
					},
					Reviewed: func() change.Count {
						return cmp.Or[change.Count](tt.reviewed, change.Counted{})
					},
					Findings: func(change.ReviewIndex) change.LedgerRead {
						return tt.findings
					},
					Resolved: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Failures: func(change.Round, change.NextDirection) change.Count {
						return change.Counted{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return tt.approval
					},
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Disputed: func(change.ReviewIndex, change.FindingID) change.LedgerRead {
						return change.Absent{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Record: func(change.Decisions) change.Recording {
						return change.Recorded{}
					},
					Statistics: none,
					Measure: func(change.StatisticIndex, change.Records) change.Recording {
						return change.Recorded{}
					},
					Spent: func() ([][]byte, error) {
						return nil, nil
					},
				}
			}
			head := func() (change.Branches, error) {
				return change.Branches{Current: tt.of.Branch}, nil
			}
			commonDir := func() (string, error) {
				return tt.name, nil
			}
			creation := func(string) (change.Creation, error) {
				return tt.created, nil
			}
			tree := func() (string, error) {
				return tt.tree, nil
			}
			nextDecision, stopDeciding := iter.Pull(slices.Values(tt.approved))
			defer stopDeciding()
			approvedOnTrunk := func(string, change.Known, change.Approval) (change.Decision, change.AttemptsRead, error) {
				decision, _ := nextDecision()
				return decision, change.NoAttempts{}, tt.approvedErr
			}
			alreadyOnTrunk := func(string, change.Known, change.PR) (change.Decision, error) {
				return tt.already, nil
			}
			mergePullRequest := func(change.PullRequestNumber, change.MergeMethod) error {
				return tt.mergeErr
			}
			readSettings := func(string) ([]byte, error) {
				return []byte(tt.settings), nil
			}
			changedLines := func(change.Known) (string, error) {
				return tt.settings, nil
			}
			var sightings []change.Sighting
			recordState := func(dir string, of change.ChangeName, sighting change.Sighting) error {
				if tt.recordErr == nil && dir == tt.name && of == tt.of {
					sightings = append(sightings, sighting)
				}
				return tt.recordErr
			}
			drop := func(string, string) change.Dropping {
				return change.Dropped{}
			}
			clock := tt.start
			now := func() time.Time {
				told := clock
				clock = clock.Add(tt.tick)
				return told
			}
			random := func() float64 {
				return tt.random
			}
			lookupEnv := func(string) (string, bool) {
				return tt.settings, false
			}
			var stdout, stderr bytes.Buffer

			got, err := Run(tt.args, head, commonDir, creation, commonDir, nil, tree, approvedOnTrunk, alreadyOnTrunk, mergePullRequest, readSettings, open, nil, nil, nil, changedLines, nil, nil, nil, nil, nil, nil, recordState, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, drop, now, func(time.Duration) {}, random, lookupEnv, nil, nil, nil, nil, strings.NewReader(tt.stdin), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(sightings, tt.wantSighting) || stderr.String() != tt.wantStderr || stdout.String() != tt.wantStdout {
				t.Errorf("got %d, %v, sightings %+v, stderr %q, stdout %q, want %d, %s, sightings %+v, stderr %q, stdout %q", got, err, sightings, stderr.String(), stdout.String(), tt.want, tt.wantErr, tt.wantSighting, tt.wantStderr, tt.wantStdout)
			}
		})
	}
}

func TestRunTelemetry(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		dir        string
		dirErr     error
		read       map[string]change.LedgerRead
		stdout     io.Writer
		want       int
		wantErr    string
		wantStdout string
		wantStderr string
	}{
		{name: "when Run with telemetry then returns 0 printing each record as one JSON line in the order read", args: []string{"telemetry"}, dir: "/repo/.git", read: map[string]change.LedgerRead{"/repo/.git": change.Present{Content: []byte(`[{"id":"B2","branch":"add-greeting","change":"c0","check_run":{"started_at_ms":1798506123456,"check_name":"lint","transition":"edit","ended_by":"exit","code":0,"duration_ms":12}},{"id":"A1","branch":"add-greeting","change":"c0","check_run":{"started_at_ms":1798506124000,"check_name":"test","transition":"task","ended_by":"signal","code":9,"duration_ms":0}},{"id":"C3","branch":"add-greeting","change":"c0","state_entry":{"state":"Editing","seen_at_ms":1798506125000,"entered_at_ms":1798506125000}}]`)}}, want: 0, wantErr: "<nil>", wantStdout: `{"id":"B2","type":"check-run","change":{"branch":"add-greeting","id":"c0"},"started-at":"2026-12-29T01:02:03.456Z","check":"lint","transition":"edit","outcome":{"exit":0},"duration-ms":12}
{"id":"A1","type":"check-run","change":{"branch":"add-greeting","id":"c0"},"started-at":"2026-12-29T01:02:04.000Z","check":"test","transition":"task","outcome":{"signal":9},"duration-ms":0}
{"id":"C3","type":"state-entry","change":{"branch":"add-greeting","id":"c0"},"state":"Editing","seen-at":"2026-12-29T01:02:05.000Z","entered-at":"2026-12-29T01:02:05.000Z"}
`},
		{name: "when Run with telemetry and no record then returns 0 printing nothing", args: []string{"telemetry"}, dir: "/repo/.git", read: map[string]change.LedgerRead{"/repo/.git": change.Absent{}}, want: 0, wantErr: "<nil>"},
		{name: "when Run with telemetry that cannot be read then returns 2 with the read error printing nothing", args: []string{"telemetry"}, dir: "/repo/.git", read: map[string]change.LedgerRead{"/repo/.git": change.Unreadable{Err: errors.New("disk failure")}}, want: 2, wantErr: "cannot read the telemetry: disk failure"},
		{name: "when Run with telemetry outside a repository then returns 2 with the error of git", args: []string{"telemetry"}, dirErr: errors.New("exit status 128"), want: 2, wantErr: "cannot find the git directory: exit status 128"},
		{name: "when Run with telemetry and an invalid stdout then returns 2 with the write error", args: []string{"telemetry"}, dir: "/repo/.git", read: map[string]change.LedgerRead{"/repo/.git": change.Present{Content: []byte(`[{"id":"A1","check_run":{"ended_by":"exit","code":0}}]`)}}, stdout: (*os.File)(nil), want: 2, wantErr: "cannot write the telemetry: invalid argument"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commonDir := func() (string, error) {
				return tt.dir, tt.dirErr
			}
			readTelemetry := func(dir string) change.LedgerRead {
				return tt.read[dir]
			}
			var stdout, stderr bytes.Buffer

			got, err := Run(tt.args, nil, commonDir, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, readTelemetry, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), cmp.Or[io.Writer](tt.stdout, &stdout), &stderr)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || stdout.String() != tt.wantStdout || stderr.String() != tt.wantStderr {
				t.Errorf("got %d, %v, %q, stderr %q, want %d, %s, %q, stderr %q", got, err, stdout.String(), stderr.String(), tt.want, tt.wantErr, tt.wantStdout, tt.wantStderr)
			}
		})
	}
}

func TestRunRecordingReviewActs(t *testing.T) {
	type noted struct {
		State  string
		Ledger string
		Kept   change.Keeping
		Trace  change.ReviewTrace
		Seen   change.Instant
	}
	tests := []struct {
		name       string
		args       []string
		stdin      string
		rounds     change.Count
		reviews    []string
		disputes   map[change.FindingID]string
		policies   []change.PolicyFile
		readErr    error
		recording  change.Recording
		recordErr  error
		keepErr    error
		stderr     io.Writer
		of         change.ChangeName
		decisions  string
		tree       string
		settings   string
		start      time.Time
		tick       time.Duration
		want       int
		wantErr    string
		wantNoted  []noted
		wantStderr string
		wantStdout string
	}{
		{name: "when Run with review with no findings then returns 0 recording the review between the ledger and the ref that keeps its tree", args: []string{"review"}, stdin: `{"findings": []}`, rounds: change.Counted{Entries: 1}, policies: []change.PolicyFile{{Name: "layout", Content: []byte("text = 't'\n")}, {Name: "tests", Content: []byte("review = true\ntext = 't'\n")}}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Trace: change.ReviewTrace{At: 2000, Review: 0, Act: change.ReviewOutline{Policies: change.MarkedPolicies{"tests"}, Findings: []change.FindingOutline{}}}}, {Kept: change.KeepingReview{Review: 0}}, {State: "HumanReview", Seen: 3000},
		}},
		{name: "when Run with review with a must finding kept after a dispute then returns 0 recording what the policies it was judged by were", args: []string{"review"}, stdin: `{"findings": [{"severity": "must", "policy": "tests", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "repeats": 1}, {"severity": "nit", "fix": "f"}]}`, rounds: change.Counted{Entries: 2}, reviews: []string{`{"findings":[{"severity":"must","policy":"tests","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, disputes: map[change.FindingID]string{1: `{"reason":"r"}`}, policies: []change.PolicyFile{{Name: "tests", Content: []byte("review = true\ntext = 't'\n")}}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Trace: change.ReviewTrace{At: 2000, Review: 1, Act: change.ReviewOutline{Policies: change.MarkedPolicies{"tests"}, Findings: []change.FindingOutline{change.MustOutline{ID: 1, Policy: "tests", Repeats: change.RepeatsDisputed(1)}, change.LesserOutline{ID: 2, Severity: "nit"}}}}}, {Kept: change.KeepingReview{Review: 1}}, {State: "Editing", Seen: 3000},
		}},
		{name: "when Run with review with no must finding and policies that cannot be read then returns 0 recording the review without them telling why on stderr", args: []string{"review"}, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, rounds: change.Counted{Entries: 1}, readErr: errors.New("permission denied"), recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Trace: change.ReviewTrace{At: 2000, Review: 0, Act: change.ReviewOutline{Policies: change.UntoldPolicies{}, Findings: []change.FindingOutline{change.LesserOutline{ID: 1, Severity: "nit"}}}}}, {Kept: change.KeepingReview{Review: 0}},
		}, wantStderr: "cannot record the policies of the review in the telemetry, which changes nothing else: cannot read the policies: permission denied\n"},
		{name: "when Run with review whose tree git cannot keep then returns 2 with the review recorded", args: []string{"review"}, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, rounds: change.Counted{Entries: 1}, recording: change.Recorded{}, keepErr: errors.New("exit status 128"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 2, wantErr: "the review is recorded in the ledger, but git cannot point a ref of aoni's own at its tree, so git gc may drop that tree: exit status 128", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Trace: change.ReviewTrace{At: 2000, Review: 0, Act: change.ReviewOutline{Policies: change.MarkedPolicies{}, Findings: []change.FindingOutline{change.LesserOutline{ID: 1, Severity: "nit"}}}}}, {Kept: change.KeepingReview{Review: 0}},
		}},
		{name: "when Run with review that another recorded first then returns 1 recording no review", args: []string{"review"}, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, rounds: change.Counted{Entries: 1}, recording: change.Preempted{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 1, wantErr: "another aoni review recorded a review of this change first; its findings stay in the ledger", wantNoted: []noted{{State: "AgentReview", Seen: 1000}}},
		{name: "when Run with review and neither its record nor its policies to be had then returns 0 as without the failures telling both on stderr", args: []string{"review"}, stdin: `{"findings": []}`, rounds: change.Counted{Entries: 1}, readErr: errors.New("permission denied"), recording: change.Recorded{}, recordErr: errors.New("disk full"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Kept: change.KeepingReview{Review: 0}}, {State: "HumanReview", Seen: 3000},
		}, wantStderr: "cannot record the policies of the review in the telemetry, which changes nothing else: cannot read the policies: permission denied\ncannot record the review in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with review and neither the telemetry nor stderr to write to then returns 2 with the write error after the change moved", args: []string{"review"}, stdin: `{"findings": []}`, rounds: change.Counted{Entries: 1}, recording: change.Recorded{}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 2, wantErr: "cannot report what the telemetry was left without: invalid argument", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Kept: change.KeepingReview{Review: 0}}, {State: "HumanReview", Seen: 3000},
		}},
		{name: "when Run with review --resolve then returns 0 recording the settlement between the ledger and the state the change moves to", args: []string{"review", "--resolve", "1", "declined"}, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[{"severity":"nit","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.Resolution"}, {Trace: change.ReviewTrace{At: 2000, Review: 0, Act: change.Resolution{ID: 1, Settlement: change.Declined{}}}}, {State: "HumanReview", Seen: 3000},
		}},
		{name: "when Run with review --resolve and a settlement that cannot be recorded then returns 0 as without the failure telling it on stderr", args: []string{"review", "--resolve", "1", "accepted"}, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[{"severity":"nit","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, recording: change.Recorded{}, recordErr: errors.New("disk full"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.Resolution"}, {State: "HumanReview", Seen: 3000},
		}, wantStderr: "cannot record the settlement of the finding 1 in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with review --resolve and neither the telemetry nor stderr to write to then returns 2 with the write error after the change moved", args: []string{"review", "--resolve", "1", "accepted"}, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[{"severity":"nit","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, recording: change.Recorded{}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 2, wantErr: "cannot report the settlement left out of the telemetry: invalid argument", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.Resolution"}, {State: "HumanReview", Seen: 3000},
		}},
		{name: "when Run with review --dispute then returns 0 recording the dispute after the ledger without its reason", args: []string{"review", "--dispute", "2"}, stdin: `{"reason": "r"}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[{"severity":"nit","fix":"f"},{"severity":"must","policy":"tests","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "Editing", Seen: 1000}, {Ledger: "change.Dispute"}, {Trace: change.ReviewTrace{At: 2000, Review: 0, Act: change.DisputedFinding{ID: 2}}},
		}},
		{name: "when Run with review --dispute and a dispute that cannot be recorded then returns 0 as without the failure telling it on stderr", args: []string{"review", "--dispute", "1"}, stdin: `{"reason": "r"}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[{"severity":"must","policy":"tests","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, recording: change.Recorded{}, recordErr: errors.New("disk full"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "Editing", Seen: 1000}, {Ledger: "change.Dispute"},
		}, wantStderr: "cannot record the dispute of the finding 1 in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with review --dispute and neither the telemetry nor stderr to write to then returns 2 with the write error", args: []string{"review", "--dispute", "1"}, stdin: `{"reason": "r"}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[{"severity":"must","policy":"tests","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, recording: change.Recorded{}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 2, wantErr: "cannot report the dispute left out of the telemetry: invalid argument", wantNoted: []noted{
			{State: "Editing", Seen: 1000}, {Ledger: "change.Dispute"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []noted
			none := func() change.Count {
				return change.Counted{}
			}
			reviews := slices.Clone(tt.reviews)
			resolutions := map[change.ReviewIndex][][]byte{}
			record := func(record any, keep func([]byte)) change.Recording {
				content, err := json.Marshal(record)
				if err != nil {
					t.Fatal(err)
				}
				if _, recorded := tt.recording.(change.Recorded); recorded {
					got = append(got, noted{Ledger: reflect.TypeOf(record).String()})
					keep(content)
				}
				return tt.recording
			}
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Name: tt.of.ID,
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return change.Present{Content: []byte(tt.decisions)}
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked:    none,
					Answered: none,
					Stopped:  none,
					Directed: none,
					Rounds: func() change.Count {
						return tt.rounds
					},
					Failures: func(change.Round, change.NextDirection) change.Count {
						return change.Counted{}
					},
					Reviewed: func() change.Count {
						return change.Counted{Entries: len(reviews)}
					},
					Findings: func(index change.ReviewIndex) change.LedgerRead {
						return change.Present{Content: []byte(reviews[index])}
					},
					Resolved: func(index change.ReviewIndex) change.Count {
						return change.Counted{Entries: len(resolutions[index])}
					},
					Settled: func(index change.ReviewIndex, at change.ResolutionIndex) change.LedgerRead {
						return change.Present{Content: resolutions[index][at]}
					},
					Disputed: func(_ change.ReviewIndex, id change.FindingID) change.LedgerRead {
						if dispute, disputed := tt.disputes[id]; disputed {
							return change.Present{Content: []byte(dispute)}
						}
						return change.Absent{}
					},
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Review: func(_ change.ReviewIndex, review change.ReviewRecord) change.Recording {
						return record(review, func(content []byte) {
							reviews = append(reviews, string(content))
						})
					},
					Resolve: func(index change.ReviewIndex, _ change.ResolutionIndex, resolution change.Resolution) change.Recording {
						return record(resolution, func(content []byte) {
							resolutions[index] = append(resolutions[index], content)
						})
					},
					Dispute: func(_ change.ReviewIndex, _ change.FindingID, dispute change.Dispute) change.Recording {
						return record(dispute, func([]byte) {})
					},
				}
			}
			head := func() (change.Branches, error) {
				return change.Branches{Current: tt.of.Branch}, nil
			}
			commonDir := func() (string, error) {
				return tt.name, nil
			}
			creation := func(string) (change.Creation, error) {
				return change.Known{}, nil
			}
			tree := func() (string, error) {
				return tt.tree, nil
			}
			readSettings := func(string) ([]byte, error) {
				return []byte(tt.settings), nil
			}
			writtenByChange := func(change.Known, change.Placement) (change.Locating, error) {
				return change.Locating{Saw: change.Kept{Tree: change.Tree(tt.tree)}}, nil
			}
			writtenSince := func(change.Known, change.Kept, change.Locating) (change.Lateness, error) {
				return change.Lateness{}, nil
			}
			changed := func(change.Known, change.Tree) (string, error) {
				return tt.settings, nil
			}
			recordState := func(_ string, _ change.ChangeName, sighting change.Sighting) error {
				entries, err := sighting.Entries(nil)
				for _, entry := range entries {
					got = append(got, noted{State: entry.State, Seen: entry.Seen})
				}
				return err
			}
			recordReviewAct := func(dir string, of change.ChangeName, trace change.ReviewTrace) error {
				if tt.recordErr == nil && dir == tt.name && of == tt.of {
					got = append(got, noted{Trace: trace})
				}
				return tt.recordErr
			}
			readPolicies := func(string) ([]change.PolicyFile, error) {
				return tt.policies, tt.readErr
			}
			keep := func(_ string, _ string, keeping change.Keeping) error {
				got = append(got, noted{Kept: keeping})
				return tt.keepErr
			}
			clock := tt.start
			now := func() time.Time {
				told := clock
				clock = clock.Add(tt.tick)
				return told
			}
			readChecks := func(string) ([]change.CheckFile, error) { return nil, nil }
			readRules := func(string) ([]change.RuleFile, error) { return nil, nil }
			var stdout, stderr bytes.Buffer

			code, err := Run(tt.args, head, commonDir, creation, commonDir, nil, tree, nil, nil, nil, readSettings, open, readChecks, readRules, changed, nil, nil, writtenByChange, writtenSince, nil, nil, nil, recordState, nil, recordReviewAct, nil, nil, nil, nil, nil, readPolicies, nil, nil, keep, nil, now, nil, nil, nil, nil, nil, nil, nil, strings.NewReader(tt.stdin), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if code != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(got, tt.wantNoted) || stderr.String() != tt.wantStderr || stdout.String() != tt.wantStdout {
				t.Errorf("got %d, %v, noted %+v, stderr %q, stdout %q, want %d, %s, noted %+v, stderr %q, stdout %q", code, err, got, stderr.String(), stdout.String(), tt.want, tt.wantErr, tt.wantNoted, tt.wantStderr, tt.wantStdout)
			}
		})
	}
}

func TestRunRecordingThreadEntries(t *testing.T) {
	type noted struct {
		State  string
		Ledger string
		Trace  change.ThreadTrace
		Seen   change.Instant
	}
	tests := []struct {
		name       string
		args       []string
		stdin      string
		rounds     change.Count
		reviews    []string
		comments   map[change.ThreadID]string
		entries    map[change.ThreadID][]string
		policies   []change.PolicyFile
		readErr    error
		recording  change.Recording
		recordErr  error
		stderr     io.Writer
		of         change.ChangeName
		decisions  string
		tree       string
		start      time.Time
		tick       time.Duration
		want       int
		wantErr    string
		wantNoted  []noted
		wantStderr string
		wantStdout string
	}{
		{name: "when Run with answer that opens a thread then returns 0 recording the comment after the ledger", args: []string{"answer"}, stdin: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Comment"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 1, Entry: change.CommentOutline{}}}}},
		{name: "when Run with answer that opens a second thread then returns 0 recording its number", args: []string{"answer"}, stdin: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Comment"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 2, Entry: change.CommentOutline{}}}}},
		{name: "when Run with answer in a thread then returns 0 recording the answer with what it gives", args: []string{"answer"}, stdin: `{"answer":"a","thread":1,"severity":"imo","shift-right":true}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, entries: map[change.ThreadID][]string{1: {`{"stance":"agree","grounds":"g"}`}}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.ThreadAnswer"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 1, Entry: change.TurnOutline{Position: 3, Kind: "answer", Severity: change.LesserSeverity("imo"), ShiftRight: change.ShiftedRight{}}}}}},
		{name: "when Run with answer that resolves the last thread then returns 0 recording the resolution between the ledger and the state the change moves to", args: []string{"answer"}, stdin: `{"answer":"a","choice":"resolve","thread":1}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, entries: map[change.ThreadID][]string{1: {`{"stance":"agree","grounds":"g"}`}}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Resolve"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 1, Entry: change.TurnOutline{Position: 3, Kind: "resolution", Severity: change.Unread{}, ShiftRight: change.Unmarked{}}}}, {State: "Editing", Seen: 3000}}},
		{name: "when Run with review --reply then returns 0 recording the reply without reading the policies", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g","severity":"must"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, readErr: errors.New("permission denied"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Reply"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 1, Entry: change.TurnOutline{Position: 2, Kind: "reply", Severity: change.MustGiven{Policy: change.NoPolicy{}}, ShiftRight: change.Unmarked{}}}}}},
		{name: "when Run with review --reply that names a policy of the project then returns 0 recording the policy", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g","severity":"must","policy":"tests"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, policies: []change.PolicyFile{{Name: "tests", Content: []byte("text = 't'\n")}}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Reply"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 1, Entry: change.TurnOutline{Position: 2, Kind: "reply", Severity: change.MustGiven{Policy: change.PolicyID("tests")}, ShiftRight: change.Unmarked{}}}}}},
		{name: "when Run with review --reply that names a policy the project does not have then returns 0 recording it as absent", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g","severity":"must","policy":"a b"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Reply"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 1, Entry: change.TurnOutline{Position: 2, Kind: "reply", Severity: change.MustGiven{Policy: change.UntoldPolicy("absent")}, ShiftRight: change.Unmarked{}}}}}},
		{name: "when Run with review --reply that names a policy and policies that cannot be read then returns 0 recording it as unread telling why on stderr", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g","severity":"must","policy":"tests"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, readErr: errors.New("permission denied"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Reply"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 1, Entry: change.TurnOutline{Position: 2, Kind: "reply", Severity: change.MustGiven{Policy: change.UntoldPolicy("unread")}, ShiftRight: change.Unmarked{}}}}}, wantStderr: "cannot record which of the policies an entry of the thread 1 names in the telemetry, which changes nothing else: cannot read the policies: permission denied\n"},
		{name: "when Run with answer whose thread another opened first then returns 1 recording no comment", args: []string{"answer"}, stdin: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`, recording: change.Preempted{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 1, wantErr: "another aoni answer recorded its answer first; that answer stays in the ledger", wantNoted: []noted{{State: "HumanReview", Seen: 1000}}},
		{name: "when Run with review --reply that the ledger cannot record then returns 2 recording no reply", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.RecordFailed{Err: errors.New("disk full")}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 2, wantErr: "cannot record the reply: disk full", wantNoted: []noted{{State: "HumanReview", Seen: 1000}}},
		{name: "when Run with answer that abandons the change then returns 0 recording no entry", args: []string{"answer"}, stdin: `{"answer":"a","choice":"abandon"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Direction"}, {State: "Abandoned", Seen: 2000}}},
		{name: "when Run with review --resolve of the task of a thread then returns 0 recording no entry", args: []string{"review", "--resolve", "1", "accepted"}, stdin: ``, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, entries: map[change.ThreadID][]string{1: {`{"answer":"a","choice":"resolve","severity":"task"}`}}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}}},
		{name: "when Run with answer that opens a thread and no telemetry to record it then returns 0 as without the failure telling it on stderr", args: []string{"answer"}, stdin: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`, recording: change.Recorded{}, recordErr: errors.New("disk full"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Comment"}}, wantStderr: "cannot record the comment that opens the thread 1 in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with review --reply and neither its record nor its policy to be had then returns 0 as without the failures telling both on stderr", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g","severity":"must","policy":"tests"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, readErr: errors.New("permission denied"), recordErr: errors.New("disk full"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Reply"}}, wantStderr: "cannot record which of the policies an entry of the thread 1 names in the telemetry, which changes nothing else: cannot read the policies: permission denied\ncannot record the reply in the thread 1 in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with answer that resolves the last thread and neither the telemetry nor stderr to write to then returns 2 with the write error after the change moved", args: []string{"answer"}, stdin: `{"answer":"a","choice":"resolve","thread":1}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, entries: map[change.ThreadID][]string{1: {`{"stance":"agree","grounds":"g"}`}}, recording: change.Recorded{}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 2, wantErr: "cannot report what the telemetry was left without: invalid argument", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Resolve"}, {State: "Editing", Seen: 3000}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []noted
			none := func() change.Count {
				return change.Counted{}
			}
			comments, entries := map[change.ThreadID]string{}, map[change.ThreadID][]string{}
			maps.Copy(comments, tt.comments)
			maps.Copy(entries, tt.entries)
			var directions []string
			record := func(record any, keep func(string)) change.Recording {
				content, err := json.Marshal(record)
				if err != nil {
					t.Fatal(err)
				}
				if _, recorded := tt.recording.(change.Recorded); recorded {
					got = append(got, noted{Ledger: reflect.TypeOf(record).String()})
					keep(string(content))
				}
				return tt.recording
			}
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Name: tt.of.ID,
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return change.Present{Content: []byte(tt.decisions)}
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked:    none,
					Answered: none,
					Stopped:  none,
					Directed: func() change.Count {
						return change.Counted{Entries: len(directions)}
					},
					Direction: func(index change.NextDirection) change.LedgerRead {
						return change.Present{Content: []byte(directions[index])}
					},
					Rounds: func() change.Count {
						return tt.rounds
					},
					Failures: func(change.Round, change.NextDirection) change.Count {
						return change.Counted{}
					},
					Reviewed: func() change.Count {
						return change.Counted{Entries: len(tt.reviews)}
					},
					Findings: func(index change.ReviewIndex) change.LedgerRead {
						return change.Present{Content: []byte(tt.reviews[index])}
					},
					Resolved: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{Entries: len(comments)}
					},
					Thread: func(_ change.ReviewIndex, thread change.ThreadID) change.LedgerRead {
						return change.Present{Content: []byte(comments[thread])}
					},
					Entries: func(_ change.ReviewIndex, thread change.ThreadID) change.Count {
						return change.Counted{Entries: len(entries[thread])}
					},
					Entry: func(_ change.ReviewIndex, thread change.ThreadID, at change.EntryIndex) change.LedgerRead {
						return change.Present{Content: []byte(entries[thread][at])}
					},
					Filed: func(change.ReviewIndex, change.ThreadID) change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Comment: func(_ change.ReviewIndex, thread change.ThreadID, comment change.Comment) change.Recording {
						return record(comment, func(content string) {
							comments[thread] = content
						})
					},
					Add: func(_ change.ReviewIndex, thread change.ThreadID, _ change.EntryIndex, turn change.Turn) change.Recording {
						return record(turn, func(content string) {
							entries[thread] = append(slices.Clone(entries[thread]), content)
						})
					},
					Direct: func(_ change.NextDirection, direction change.Direction) change.Recording {
						return record(direction, func(content string) {
							directions = append(directions, content)
						})
					},
					File: func(change.ReviewIndex, change.ThreadID) change.Recording {
						return tt.recording
					},
				}
			}
			head := func() (change.Branches, error) {
				return change.Branches{Current: tt.of.Branch}, nil
			}
			commonDir := func() (string, error) {
				return tt.name, nil
			}
			creation := func(string) (change.Creation, error) {
				return change.Known{}, nil
			}
			tree := func() (string, error) {
				return tt.tree, nil
			}
			recordState := func(_ string, _ change.ChangeName, sighting change.Sighting) error {
				entries, err := sighting.Entries(nil)
				for _, entry := range entries {
					got = append(got, noted{State: entry.State, Seen: entry.Seen})
				}
				return err
			}
			recordThreadEntry := func(dir string, of change.ChangeName, trace change.ThreadTrace) error {
				if tt.recordErr == nil && dir == tt.name && of == tt.of {
					got = append(got, noted{Trace: trace})
				}
				return tt.recordErr
			}
			readPolicies := func(string) ([]change.PolicyFile, error) {
				return tt.policies, tt.readErr
			}
			clock := tt.start
			now := func() time.Time {
				told := clock
				clock = clock.Add(tt.tick)
				return told
			}
			var stdout, stderr bytes.Buffer

			code, err := Run(tt.args, head, commonDir, creation, commonDir, nil, tree, nil, nil, nil, nil, open, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, recordState, nil, nil, recordThreadEntry, nil, nil, nil, nil, readPolicies, nil, nil, nil, nil, now, nil, nil, nil, nil, nil, nil, nil, strings.NewReader(tt.stdin), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if code != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(got, tt.wantNoted) || stderr.String() != tt.wantStderr || stdout.String() != tt.wantStdout {
				t.Errorf("got %d, %v, noted %+v, stderr %q, stdout %q, want %d, %s, noted %+v, stderr %q, stdout %q", code, err, got, stderr.String(), stdout.String(), tt.want, tt.wantErr, tt.wantNoted, tt.wantStderr, tt.wantStdout)
			}
		})
	}
}

func TestRunRecordingWorkflowRuns(t *testing.T) {
	type look struct {
		Decision change.Decision
		Attempts change.AttemptsRead
		Err      error
	}
	type noted struct {
		State    string
		Attempts change.Attempts
		Seen     change.Instant
	}
	tests := []struct {
		name       string
		of         change.ChangeName
		start      time.Time
		tick       time.Duration
		args       []string
		decisions  string
		reviews    change.Count
		findings   string
		approval   string
		tree       string
		looks      []look
		mergeErr   error
		recordErr  error
		settings   string
		random     float64
		stderr     io.Writer
		want       int
		wantErr    string
		wantNoted  []noted
		wantStderr string
		wantStdout string
	}{
		{name: "when Run with next and an attempt then returns 0 recording it before the state found from it", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, start: time.UnixMilli(1000), tick: time.Second, args: []string{"next"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, reviews: change.Counted{Entries: 1}, findings: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", looks: []look{{Decision: change.Settled{State: change.Failing{Fault: change.Conflicted{Base: "master"}}}, Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}}}, want: 0, wantErr: "<nil>", wantNoted: []noted{{Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}, Seen: 1000}, {State: "Editing", Seen: 2000}}, wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":null,\"conflict\":{\"base\":\"master\"},\"reviews\":null,\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
		{name: "when Run with next and no attempt then returns 0 recording the state alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, start: time.UnixMilli(1000), tick: time.Second, args: []string{"next"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, reviews: change.Counted{Entries: 1}, findings: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", looks: []look{{Decision: change.Settled{State: change.Failing{Fault: change.Conflicted{Base: "master"}}}, Attempts: change.NoAttempts{}}}, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "Editing", Seen: 1000}}, wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":null,\"conflict\":{\"base\":\"master\"},\"reviews\":null,\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
		{name: "when Run with next --wait then returns 0 recording the attempts of each look before its state", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, start: time.UnixMilli(1000), tick: time.Second, args: []string{"next", "--wait"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, reviews: change.Counted{Entries: 1}, findings: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", looks: []look{{Decision: change.Waiting{Approval: change.Approval{By: change.ApprovedByUnknown{}}, Since: time.UnixMilli(1000), For: change.MergeUnknown{}}, Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}}, {Decision: change.Settled{State: change.Failing{Fault: change.Conflicted{Base: "master"}}}, Attempts: change.Attempts{First: change.RunAttempt{Workflow: "test", Run: 2}}}}, want: 0, wantErr: "<nil>", wantNoted: []noted{{Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}, Seen: 2000}, {State: "PR", Seen: 3000}, {Attempts: change.Attempts{First: change.RunAttempt{Workflow: "test", Run: 2}}, Seen: 7000}, {State: "Editing", Seen: 8000}}, wantStderr: "waiting for GitHub to find whether the pull request conflicts; checking again in 15s\n", wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":null,\"conflict\":{\"base\":\"master\"},\"reviews\":null,\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
		{name: "when Run with next and a failure after the runs were read then returns 2 recording the attempt", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, start: time.UnixMilli(1000), tick: time.Second, args: []string{"next"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, reviews: change.Counted{Entries: 1}, findings: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", looks: []look{{Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}, Err: errors.New("exit status 1")}}, want: 2, wantErr: "exit status 1", wantNoted: []noted{{Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}, Seen: 1000}}},
		{name: "when Run with next and a failed merge then returns 2 recording the attempt", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, start: time.UnixMilli(1000), tick: time.Second, args: []string{"next"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, reviews: change.Counted{Entries: 1}, findings: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", looks: []look{{Decision: change.MergeNow{Number: 7, Merged: change.Merged{By: change.ApprovedByUnknown{}}}, Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}}}, mergeErr: errors.New("exit status 1"), want: 2, wantErr: "cannot merge the pull request 7: exit status 1", wantNoted: []noted{{Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}, Seen: 1000}, {State: "PR", Seen: 2000}}},
		{name: "when Run with next and an attempt that cannot be recorded then returns 0 as without the failure naming the workflow on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, start: time.UnixMilli(1000), tick: time.Second, args: []string{"next"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, reviews: change.Counted{Entries: 1}, findings: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", looks: []look{{Decision: change.Settled{State: change.Failing{Fault: change.Conflicted{Base: "master"}}}, Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}}}, recordErr: errors.New("disk full"), want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "Editing", Seen: 2000}}, wantStderr: "cannot record the runs of the workflows [\"build\"] in the telemetry, which changes nothing else: disk full\n", wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":null,\"conflict\":{\"base\":\"master\"},\"reviews\":null,\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
		{name: "when Run with next and attempts that gh does not tell then returns 0 as without them telling why on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, start: time.UnixMilli(1000), tick: time.Second, args: []string{"next"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, reviews: change.Counted{Entries: 1}, findings: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", looks: []look{{Decision: change.Settled{State: change.Failing{Fault: change.Conflicted{Base: "master"}}}, Attempts: change.UntoldAttempts{Err: errors.New("gh does not give the number")}}}, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "Editing", Seen: 1000}}, wantStderr: "gh does not give the number\n", wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":null,\"conflict\":{\"base\":\"master\"},\"reviews\":null,\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
		{name: "when Run with next and an attempt that cannot be recorded before a failure then returns 2 with the failure naming the workflow on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, start: time.UnixMilli(1000), tick: time.Second, args: []string{"next"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, reviews: change.Counted{Entries: 1}, findings: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", looks: []look{{Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}, Err: errors.New("exit status 1")}}, recordErr: errors.New("disk full"), want: 2, wantErr: "exit status 1", wantStderr: "cannot record the runs of the workflows [\"build\"] in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with next and neither the telemetry nor stderr to write to then returns 2 with the write error", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, start: time.UnixMilli(1000), tick: time.Second, args: []string{"next"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, reviews: change.Counted{Entries: 1}, findings: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", looks: []look{{Decision: change.Settled{State: change.Failing{Fault: change.Conflicted{Base: "master"}}}, Attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}}}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), want: 2, wantErr: "cannot report what the telemetry was left without: invalid argument", wantNoted: []noted{{State: "Editing", Seen: 2000}}, wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":null,\"conflict\":{\"base\":\"master\"},\"reviews\":null,\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			none := func() change.Count {
				return change.Counted{}
			}
			reviewed := func() change.Count {
				return tt.reviews
			}
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Name: tt.of.ID,
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return change.Present{Content: []byte(tt.decisions)}
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked:    none,
					Answered: none,
					Stopped:  none,
					Directed: none,
					Rounds:   reviewed,
					Reviewed: reviewed,
					Findings: func(change.ReviewIndex) change.LedgerRead {
						return change.Present{Content: []byte(tt.findings)}
					},
					Resolved: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Failures: func(change.Round, change.NextDirection) change.Count {
						return change.Counted{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Present{Content: []byte(tt.approval)}
					},
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Disputed: func(change.ReviewIndex, change.FindingID) change.LedgerRead {
						return change.Absent{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Record: func(change.Decisions) change.Recording {
						return change.Recorded{}
					},
					Statistics: none,
					Measure: func(change.StatisticIndex, change.Records) change.Recording {
						return change.Recorded{}
					},
					Spent: func() ([][]byte, error) {
						return nil, nil
					},
				}
			}
			head := func() (change.Branches, error) {
				return change.Branches{Current: tt.of.Branch}, nil
			}
			commonDir := func() (string, error) {
				return tt.name, nil
			}
			creation := func(string) (change.Creation, error) {
				return change.Known{}, nil
			}
			tree := func() (string, error) {
				return tt.tree, nil
			}
			nextLook, stopLooking := iter.Pull(slices.Values(tt.looks))
			defer stopLooking()
			approvedOnTrunk := func(string, change.Known, change.Approval) (change.Decision, change.AttemptsRead, error) {
				seen, _ := nextLook()
				return seen.Decision, seen.Attempts, seen.Err
			}
			mergePullRequest := func(change.PullRequestNumber, change.MergeMethod) error {
				return tt.mergeErr
			}
			readSettings := func(string) ([]byte, error) {
				return []byte(tt.settings), nil
			}
			var got []noted
			recordState := func(_ string, _ change.ChangeName, sighting change.Sighting) error {
				entries, err := sighting.Entries(nil)
				for _, entry := range entries {
					got = append(got, noted{State: entry.State, Seen: entry.Seen})
				}
				return err
			}
			recordWorkflowRuns := func(dir string, of change.ChangeName, seen change.Instant, attempts change.Attempts) error {
				if tt.recordErr == nil && dir == tt.name && of == tt.of {
					got = append(got, noted{Attempts: attempts, Seen: seen})
				}
				return tt.recordErr
			}
			drop := func(string, string) change.Dropping {
				return change.Dropped{}
			}
			clock := tt.start
			now := func() time.Time {
				told := clock
				clock = clock.Add(tt.tick)
				return told
			}
			random := func() float64 {
				return tt.random
			}
			lookupEnv := func(string) (string, bool) {
				return tt.settings, false
			}
			var stdout, stderr bytes.Buffer

			code, err := Run(tt.args, head, commonDir, creation, commonDir, nil, tree, approvedOnTrunk, nil, mergePullRequest, readSettings, open, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, recordState, nil, nil, nil, recordWorkflowRuns, nil, nil, nil, nil, nil, nil, nil, drop, now, func(time.Duration) {}, random, lookupEnv, nil, nil, nil, nil, nil, &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if code != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(got, tt.wantNoted) || stderr.String() != tt.wantStderr || stdout.String() != tt.wantStdout {
				t.Errorf("got %d, %v, noted %+v, stderr %q, stdout %q, want %d, %s, noted %+v, stderr %q, stdout %q", code, err, got, stderr.String(), stdout.String(), tt.want, tt.wantErr, tt.wantNoted, tt.wantStderr, tt.wantStdout)
			}
		})
	}
}
