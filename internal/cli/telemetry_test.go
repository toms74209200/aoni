//go:build small

package cli

import (
	"bytes"
	"cmp"
	"context"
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
		checks     change.DirectoryListed
		rules      change.DirectoryListed
		exited     map[change.Command]change.Exited
		unrun      map[change.Command]error
		settings   string
		recordErr  error
		stderr     io.Writer
		want       int
		wantErr    string
		wantRuns   []change.Happening
		wantStderr string
		wantStdout string
	}{
		{name: "when Run with guard task then returns 0 recording the run of each check for the change", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}, {Name: "test", Reading: change.FileContent("command = \"test\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.UnixMilli(1000), time.Second), "test": change.ParseExited(0, nil, time.UnixMilli(2000), time.Minute)}, want: 0, wantErr: "<nil>", wantRuns: []change.Happening{
			change.CheckRun{Started: 1000, Check: "lint", Transition: "task", End: change.ShellExited{Code: 0}, DurationMS: 1000},
			change.CheckRun{Started: 2000, Check: "test", Transition: "task", End: change.ShellExited{Code: 0}, DurationMS: 60000},
		}},
		{name: "when Run with guard edit then returns 0 recording the run of the check at edit", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "edit"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}, {Name: "test", Reading: change.FileContent("command = \"test\"\n")}}, rules: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.UnixMilli(1000), 0)}, want: 0, wantErr: "<nil>", wantRuns: []change.Happening{
			change.CheckRun{Started: 1000, Check: "lint", Transition: "edit", End: change.ShellExited{Code: 0}},
		}},
		{name: "when Run with guard task and a check another one needs failing then returns 1 recording no run of the one skipped", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}, {Name: "test", Reading: change.FileContent("command = \"test\"\nneeds = [\"lint\"]\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(1<<8, nil, time.UnixMilli(1000), 0)}, want: 1, wantErr: "the check \"lint\" failed:\n\nwarning: no rule is set for the check \"lint\"\nthe check \"test\" is skipped: the check \"lint\" failed", wantRuns: []change.Happening{
			change.CheckRun{Started: 1000, Check: "lint", Transition: "task", End: change.ShellExited{Code: 1}},
		}},
		{name: "when Run with guard task and a judge command then returns 0 recording the run of the check without that of the judge", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}}, rules: change.DirectoryListed{{Name: "few-todos", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { command = \"count\", exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(1<<8, nil, time.UnixMilli(1000), 0), "count": {}}, want: 0, wantErr: "<nil>", wantRuns: []change.Happening{
			change.CheckRun{Started: 1000, Check: "lint", Transition: "task", End: change.ShellExited{Code: 1}},
		}},
		{name: "when Run with guard task and a check whose shell cannot be started then returns 2 recording no run", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}}, unrun: map[change.Command]error{"lint": errors.New("no sh")}, want: 2, wantErr: "cannot run the check \"lint\": no sh"},
		{name: "when Run with guard task and settings that are broken after the check ran then returns 2 having recorded the run", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\nsize = \"small\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.UnixMilli(1000), 0)}, settings: "test-sizes = 1\n", want: 2, wantErr: "[test-sizes] of .shampoo/settings.toml is not a table", wantRuns: []change.Happening{
			change.CheckRun{Started: 1000, Check: "lint", Transition: "task", End: change.ShellExited{Code: 0}},
		}},
		{name: "when Run with guard task and a run that cannot be recorded then returns 0 as without the failure telling it on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.UnixMilli(1000), 0)}, recordErr: errors.New("disk full"), want: 0, wantErr: "<nil>", wantStderr: "cannot record the run of the check \"lint\" in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with guard task and a check whose name is no UTF-8 then returns 0 having recorded no run telling it on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: change.DirectoryListed{{Name: "l\xffnt", Reading: change.FileContent("command = \"lint\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.UnixMilli(1000), 0)}, want: 0, wantErr: "<nil>", wantStderr: "cannot record the run of the check \"l\\xffnt\" in the telemetry, which changes nothing else: the name of the check is no UTF-8, which a record is written in\ncannot record the version of the process in the telemetry, which changes nothing else: the name of the file \"l\\xffnt\".toml is not UTF-8\n"},
		{name: "when Run with guard task and a failing check whose run cannot be recorded then returns 1 as without the failure telling it on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(1<<8, nil, time.UnixMilli(1000), 0)}, recordErr: errors.New("disk full"), want: 1, wantErr: "the check \"lint\" failed:\n\nwarning: no rule is set for the check \"lint\"", wantStderr: "cannot record the run of the check \"lint\" in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with guard task and neither the telemetry nor stderr to write to then returns 2 with the write error", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"guard", "task"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.UnixMilli(1000), 0)}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), want: 2, wantErr: "cannot report the run of a check left out of the telemetry: invalid argument"},
		{name: "when Run with hook edit then returns 0 recording the run of the check at edit", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"hook", "edit"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}}, rules: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.UnixMilli(1000), 0)}, want: 0, wantErr: "<nil>", wantRuns: []change.Happening{
			change.CheckRun{Started: 1000, Check: "lint", Transition: "edit", End: change.ShellExited{Code: 0}},
		}, wantStdout: "{\"code\":0,\"report\":\"\"}\n"},
		{name: "when Run with hook edit and a run that cannot be recorded then returns 0 with the failure in the report alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, edited: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, args: []string{"hook", "edit"}, checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}}, rules: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: map[change.Command]change.Exited{"lint": change.ParseExited(0, nil, time.UnixMilli(1000), 0)}, recordErr: errors.New("disk full"), want: 0, wantErr: "<nil>", wantStdout: "{\"code\":0,\"report\":\"cannot record the run of the check \\\"lint\\\" in the telemetry, which changes nothing else: disk full\\n\"}\n"},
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
			changed := func(change.Known, change.Tree) (string, error) {
				return tt.edited.Changed, nil
			}
			runCheck := func(_ string, command change.Command) (change.Exited, error) {
				return tt.exited[command], tt.unrun[command]
			}
			var runs []change.Happening
			recordHappening := func(dir string, of change.ChangeName, first change.Happening, rest ...change.Happening) error {
				if tt.recordErr == nil && dir == tt.name && of == tt.of {
					runs = append(append(runs, first), rest...)
				}
				return tt.recordErr
			}
			recordOnce := func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }
			var stdout, stderr bytes.Buffer

			readProcess := func(string) change.ProcessFiles {
				return change.ProcessFiles{Settings: change.FileContent(tt.settings), Rules: tt.rules, Checks: tt.checks, Policies: change.DirectoryListed{}}
			}
			got, err := Run(tt.args, head, commonDir, creation, commonDir, tree, nil, nil, nil, nil, readProcess, open, changed, nil, nil, nil, nil, runCheck, nil, recordHappening, recordOnce, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, time.Now, nil, nil, nil, nil, nil, nil, nil, strings.NewReader(tt.settings), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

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
		runs         change.AttemptsRead
		already      change.Decision
		mergeErr     error
		numstat      string
		numstatErr   error
		settings     string
		recordErr    error
		stderr       io.Writer
		start        time.Time
		tick         time.Duration
		random       float64
		want         int
		wantErr      string
		wantSighting []any
		wantStderr   string
		wantStdout   string
	}{
		{name: "when Run with agree in Scoping then returns 0 recording the Scoping it finds since the creation of the branch before the Editing it moves to", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: `{"why":"w","why_not":"n","scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, decisions: []change.LedgerRead{change.Absent{}, change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, want: 0, wantErr: "<nil>", wantSighting: []any{change.Found{State: "Scoping", Seen: 1700000000000, Entered: change.EnteredAt(1600000000000)}, change.StateEntry{State: "Editing", Seen: 1700000001000, Entered: change.EnteredAt(1700000001000)}}},
		{name: "when Run with agree and decisions that are refused then returns 1 recording the state it finds alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: "{}", decisions: []change.LedgerRead{change.Absent{}}, want: 1, wantErr: "the decisions lack \"approach\"", wantSighting: []any{change.Found{State: "Scoping", Seen: 1700000000000, Entered: change.EnteredAt(1600000000000)}}},
		{name: "when Run with agree and an argument it does not take then returns 2 recording nothing", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree", "x"}, decisions: []change.LedgerRead{change.Absent{}}, want: 2, wantErr: "usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help"},
		{name: "when Run with agree and decisions that cannot be read then returns 2 recording nothing", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, decisions: []change.LedgerRead{change.Unreadable{Err: errors.New("permission denied")}}, want: 2, wantErr: "cannot read the ledger: permission denied"},
		{name: "when Run with agree and a ledger that cannot be read again after it then returns 0 recording the state it finds alone telling the failure on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: `{"why":"w","why_not":"n","scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, decisions: []change.LedgerRead{change.Absent{}, change.Unreadable{Err: errors.New("permission denied")}}, want: 0, wantErr: "<nil>", wantSighting: []any{change.Found{State: "Scoping", Seen: 1700000000000, Entered: change.EnteredAt(1600000000000)}}, wantStderr: "cannot record the state of the change in the telemetry, which changes nothing else: cannot read the ledger: permission denied\n"},
		{name: "when Run with agree and states that cannot be recorded then returns 0 as without the failures telling them on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: `{"why":"w","why_not":"n","scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, decisions: []change.LedgerRead{change.Absent{}, change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, recordErr: errors.New("disk full"), want: 0, wantErr: "<nil>", wantStderr: "cannot record the state of the change in the telemetry, which changes nothing else: disk full\ndisk full\n"},
		{name: "when Run with agree and neither the telemetry nor stderr to write to then returns 2 with the write error", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: `{"why":"w","why_not":"n","scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, decisions: []change.LedgerRead{change.Absent{}, change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), want: 2, wantErr: "cannot report the state left out of the telemetry: invalid argument"},
		{name: "when Run with guard edit in PR then returns 0 recording nothing as the pull request is not read", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"guard", "edit"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", want: 0, wantErr: "<nil>"},
		{name: "when Run with hook edit in PR then returns 0 recording nothing", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"hook", "edit"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", want: 0, wantErr: "<nil>", wantStdout: "{\"code\":0,\"report\":\"\"}\n"},
		{name: "when Run with hook edit in Scoping and a state that cannot be recorded then returns 0 with the failure in the report alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"hook", "edit"}, decisions: []change.LedgerRead{change.Absent{}}, recordErr: errors.New("disk full"), want: 0, wantErr: "<nil>", wantStdout: "{\"code\":0,\"report\":\"cannot record the state of the change in the telemetry, which changes nothing else: disk full\\n\"}\n"},
		{name: "when Run with next in PR and a pull request it merges then returns 0 recording PR before the Merged it moves to and the merge last", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.MergeNow{Number: 7, Opened: 1600000000000, Approvals: change.AllApproved{Reviewers: 2, Last: 1600000060000}, By: change.ApprovedByUnknown{}}}, numstat: "2\t1\tgreeting\n", want: 0, wantErr: "<nil>", wantSighting: []any{change.Found{State: "PR", Seen: 1700000000000, Entered: change.OnlySeen{}}, change.StateEntry{State: "Merged", Seen: 1700000001000, Entered: change.EnteredAt(1700000001000)}, change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Seen: 1700000001000, Number: 7, Opened: 1600000000000, Approval: change.ApprovedByUnknown{}, Merging: change.MergeMade{Approvals: change.AllApproved{Reviewers: 2, Last: 1600000060000}}}, Lines: change.ChangedLines{Added: 2, Deleted: 1}}}, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n"},
		{name: "when Run with next in PR and a pull request it merges whose lines git does not tell then returns 2 as without the failure telling it on stderr with the state it moved to recorded", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.MergeNow{Number: 7, Opened: 1600000000000, Approvals: change.AllApproved{Reviewers: 2, Last: 1600000060000}, By: change.ApprovedByUnknown{}}}, numstat: "2\n", want: 2, wantErr: "git gave no lines changed since the branch was created: the line \"2\\n\" of git diff --numstat has no path", wantSighting: []any{change.Found{State: "PR", Seen: 1700000000000, Entered: change.OnlySeen{}}, change.StateEntry{State: "Merged", Seen: 1700000001000, Entered: change.EnteredAt(1700000001000)}}, wantStderr: "cannot record the merge of the pull request 7 in the telemetry, which changes nothing else: the line \"2\\n\" of git diff --numstat has no path\n"},
		{name: "when Run with next in PR and a pull request it merges whose lines git fails to tell then returns 2 as without the failure telling it on stderr with no merge recorded", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.MergeNow{Number: 7, Opened: 1600000000000, Approvals: change.AllApproved{Reviewers: 2, Last: 1600000060000}, By: change.ApprovedByUnknown{}}}, numstatErr: errors.New("exit status 128"), want: 2, wantErr: "cannot read the lines changed since the branch was created: exit status 128", wantSighting: []any{change.Found{State: "PR", Seen: 1700000000000, Entered: change.OnlySeen{}}, change.StateEntry{State: "Merged", Seen: 1700000001000, Entered: change.EnteredAt(1700000001000)}}, wantStderr: "cannot record the merge of the pull request 7 in the telemetry, which changes nothing else: exit status 128\n"},
		{name: "when Run with next in PR and a pull request it merges and no telemetry to write to then returns 0 naming the pull request on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.MergeNow{Number: 7, Opened: 1600000000000, Approvals: change.AllApproved{Reviewers: 2, Last: 1600000060000}, By: change.ApprovedByUnknown{}}}, numstat: "2\t1\tgreeting\n", recordErr: errors.New("disk full"), want: 0, wantErr: "<nil>", wantStderr: "cannot record the merge of the pull request 7 in the telemetry, which changes nothing else: disk full\ncannot record the state of the change in the telemetry, which changes nothing else: disk full\ndisk full\n", wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n"},
		{name: "when Run with next in PR and a merge that is refused then returns 2 recording PR alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.MergeNow{Number: 7, Approvals: change.NoReviewers{}, By: change.ApprovedByUnknown{}}}, mergeErr: errors.New("exit status 1"), want: 2, wantErr: "cannot merge the pull request 7: exit status 1", wantSighting: []any{change.Found{State: "PR", Seen: 1700000000000, Entered: change.OnlySeen{}}}},
		{name: "when Run with next in PR and a wait over its limit then returns 2 recording PR alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", settings: "[orchestrator]\nmax-wait-minutes = 1\n", approved: []change.Decision{change.Waiting{Approval: change.Approval{By: change.ApprovedByUnknown{}}, Since: time.UnixMilli(1600000000000), For: change.MergeUnknown{}}}, want: 2, wantErr: "add-greeting has waited for its checks since 2020-09-13T12:26:40Z, longer than [orchestrator] max-wait-minutes (1)", wantSighting: []any{change.Found{State: "PR", Seen: 1700000000000, Entered: change.OnlySeen{}}}},
		{name: "when Run with next in PR and a pull request that cannot be read then returns 2 recording nothing", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approvedErr: errors.New("exit status 1"), want: 2, wantErr: "exit status 1"},
		{name: "when Run with next in PR and runs read before the reviews could not be then returns 2 recording the runs alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", runs: change.AttemptsRead{Complete: []change.CompleteAttempt{{AttemptID: change.AttemptID{Run: 2, Started: 5}, Workflow: "test"}, {AttemptID: change.AttemptID{Run: 1, Started: 4}, Workflow: "build"}, {AttemptID: change.AttemptID{Run: 1, Started: 5}, Workflow: "build"}}}, approvedErr: errors.New("exit status 1"), want: 2, wantErr: "exit status 1", wantSighting: []any{change.AttemptsSeen{At: 1700000000000, Attempts: []change.CompleteAttempt{{AttemptID: change.AttemptID{Run: 2, Started: 5}, Workflow: "test"}, {AttemptID: change.AttemptID{Run: 1, Started: 4}, Workflow: "build"}, {AttemptID: change.AttemptID{Run: 1, Started: 5}, Workflow: "build"}}}}},
		{name: "when Run with next in PR and runs that cannot be recorded then returns 2 as without the failure naming each workflow once on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", runs: change.AttemptsRead{Complete: []change.CompleteAttempt{{AttemptID: change.AttemptID{Run: 2, Started: 5}, Workflow: "test"}, {AttemptID: change.AttemptID{Run: 1, Started: 4}, Workflow: "build"}, {AttemptID: change.AttemptID{Run: 1, Started: 5}, Workflow: "build"}}}, recordErr: errors.New("disk full"), approvedErr: errors.New("exit status 1"), want: 2, wantErr: "exit status 1", wantStderr: "cannot record the runs of the workflows [\"build\" \"test\"] in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with next in PR and a run gh does not tell all of then returns 2 as without the failure telling it on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", runs: change.AttemptsRead{Untold: []error{errors.New("no number")}}, approvedErr: errors.New("exit status 1"), want: 2, wantErr: "exit status 1", wantStderr: "cannot record a run of CI in the telemetry, which changes nothing else: no number\n"},
		{name: "when Run with next in PR and a pull request found merged then returns 0 recording Merged as found before the merge", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.FoundMerged{Number: 7, Opened: 1600000000000, By: change.ApprovedByUnknown{}}}, numstat: "2\t1\tgreeting\n", want: 0, wantErr: "<nil>", wantSighting: []any{change.Found{State: "Merged", Seen: 1700000000000, Entered: change.OnlySeen{}}, change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Seen: 1700000001000, Number: 7, Opened: 1600000000000, Approval: change.ApprovedByUnknown{}, Merging: change.MergeFound{}}, Lines: change.ChangedLines{Added: 2, Deleted: 1}}}, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n"},
		{name: "when Run with next --wait in PR and a check that fails at the third look then returns 0 recording the state at each look", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next", "--wait"}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.Waiting{Approval: change.Approval{By: change.ApprovedByUnknown{}}, Since: time.UnixMilli(1700000000000), For: change.MergeUnknown{}}, change.Waiting{Approval: change.Approval{By: change.ApprovedByUnknown{}}, Since: time.UnixMilli(1700000000000), For: change.MergeUnknown{}}, change.Settled{State: change.Failing{Fault: change.Conflicted{Base: "master"}}}}, random: 0.5, want: 0, wantErr: "<nil>", wantSighting: []any{change.Found{State: "PR", Seen: 1700000001000, Entered: change.OnlySeen{}}, change.Found{State: "PR", Seen: 1700000006000, Entered: change.OnlySeen{}}, change.Found{State: "Editing", Seen: 1700000011000, Entered: change.OnlySeen{}}}, wantStderr: "waiting for GitHub to find whether the pull request conflicts; checking again in 22.5s\nwaiting for GitHub to find whether the pull request conflicts; checking again in 45s\n", wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":null,\"conflict\":{\"base\":\"master\"},\"reviews\":null,\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
		{name: "when Run with agree in PR and a pull request that merged then returns 1 recording Merged as found", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"agree"}, stdin: `{"why":"w","why_not":"n","scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", already: change.Settled{State: change.Merged{By: change.ApprovedByUnknown{}}}, want: 1, wantErr: "the pull request of this change is merged; aoni agree leaves Scoping only", wantSighting: []any{change.Found{State: "Merged", Seen: 1700000000000, Entered: change.OnlySeen{}}}},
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
				return decision, tt.runs, tt.approvedErr
			}
			alreadyOnTrunk := func(string, change.Known, change.PR) (change.Decision, error) {
				return tt.already, nil
			}
			mergePullRequest := func(change.PullRequestNumber, change.MergeMethod) error {
				return tt.mergeErr
			}
			changedLines := func(change.Known) (string, error) {
				return tt.numstat, tt.numstatErr
			}
			var sightings []any
			recordOnce := func(dir string, of change.ChangeName, seen change.Seen) (change.Telling, error) {
				switch seen.(type) {
				case change.ProcessVersion:
					return change.AlreadyTold{}, nil
				case change.Found, change.AttemptsSeen, change.ChangeMerge, change.TokenReading:
				}
				if tt.recordErr == nil && dir == tt.name && of == tt.of {
					sightings = append(sightings, seen)
				}
				return change.News{}, tt.recordErr
			}
			recordHappening := func(dir string, of change.ChangeName, first change.Happening, rest ...change.Happening) error {
				for _, what := range append([]change.Happening{first}, rest...) {
					if tt.recordErr == nil && dir == tt.name && of == tt.of {
						sightings = append(sightings, what)
					}
				}
				return tt.recordErr
			}
			drop := func(string, string) change.Dropping {
				return change.Dropped{}
			}
			clock := tt.start.Add(-tt.tick)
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

			readProcess := func(string) change.ProcessFiles {
				return change.ProcessFiles{Settings: change.FileContent(tt.settings), Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}
			}
			got, err := Run(tt.args, head, commonDir, creation, commonDir, nil, tree, approvedOnTrunk, alreadyOnTrunk, mergePullRequest, readProcess, open, nil, changedLines, nil, nil, nil, nil, nil, recordHappening, recordOnce, nil, nil, nil, func(time.Duration) (context.Context, context.CancelFunc) { return context.WithCancel(t.Context()) }, func(context.Context, change.RemoteHeads) ([]change.RemoteSharing, error) { return nil, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, drop, now, func(time.Duration) {}, random, lookupEnv, nil, nil, nil, nil, strings.NewReader(tt.stdin), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(sightings, tt.wantSighting) || stderr.String() != tt.wantStderr || stdout.String() != tt.wantStdout {
				t.Errorf("got %d, %v, sightings %+v, stderr %q, stdout %q, want %d, %s, sightings %+v, stderr %q, stdout %q", got, err, sightings, stderr.String(), stdout.String(), tt.want, tt.wantErr, tt.wantSighting, tt.wantStderr, tt.wantStdout)
			}
		})
	}
}

func TestRunRecordingVersions(t *testing.T) {
	tests := []struct {
		name       string
		of         change.ChangeName
		created    change.Known
		args       []string
		decisions  []change.LedgerRead
		rounds     change.Count
		reviewed   change.Count
		findings   change.LedgerRead
		approval   change.LedgerRead
		tree       string
		approved   []change.Decision
		processes  []change.ProcessFiles
		rootErr    error
		telling    change.Telling
		recordErr  error
		start      time.Time
		tick       time.Duration
		random     float64
		want       int
		wantErr    string
		wantSteps  []any
		wantStderr string
		wantStdout string
	}{
		{name: "when Run with next in Scoping then returns 0 recording the version of the process before the state", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, processes: []change.ProcessFiles{{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{{Name: "naming", Reading: change.FileContent("")}}}}, want: 0, wantErr: "<nil>", wantSteps: []any{change.ProcessVersion{Seen: 1700000000000, Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.FileDigests{}, Policies: change.FileDigests{"naming": change.Digest("e3b0c44298fc1c14")}}}, change.Found{State: "Scoping", Seen: 1700000001000, Entered: change.EnteredAt(1600000000000)}}, telling: change.News{}, decisions: []change.LedgerRead{change.Absent{}}, wantStdout: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next in Scoping and a policy that cannot be read then returns 0 recording it without a digest telling why on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, processes: []change.ProcessFiles{{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{{Name: "errors", Reading: change.FileUnread{Err: errors.New("read errors.toml: is a directory")}}}}}, want: 0, wantErr: "<nil>", wantSteps: []any{change.ProcessVersion{Seen: 1700000000000, Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.FileDigests{}, Policies: change.FileDigests{"errors": change.Undigested{}}}}, change.Found{State: "Scoping", Seen: 1700000001000, Entered: change.EnteredAt(1600000000000)}}, telling: change.News{}, decisions: []change.LedgerRead{change.Absent{}}, wantStderr: "the version of the process in the telemetry tells no digest of what aoni cannot read: read errors.toml: is a directory\n", wantStdout: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next in Scoping and a policy that cannot be read as before then returns 0 telling nothing on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, processes: []change.ProcessFiles{{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{{Name: "errors", Reading: change.FileUnread{Err: errors.New("read errors.toml: is a directory")}}}}}, want: 0, wantErr: "<nil>", wantSteps: []any{change.ProcessVersion{Seen: 1700000000000, Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.FileDigests{}, Policies: change.FileDigests{"errors": change.Undigested{}}}}, change.Found{State: "Scoping", Seen: 1700000001000, Entered: change.EnteredAt(1600000000000)}}, telling: change.AlreadyTold{}, decisions: []change.LedgerRead{change.Absent{}}, wantStdout: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next in Scoping and a version that cannot be recorded then returns 0 as without the failure telling it on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, processes: []change.ProcessFiles{{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}}, want: 0, wantErr: "<nil>", wantSteps: []any{change.ProcessVersion{Seen: 1700000000000, Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.FileDigests{}, Policies: change.FileDigests{}}}, change.Found{State: "Scoping", Seen: 1700000001000, Entered: change.EnteredAt(1600000000000)}}, recordErr: errors.New("disk full"), decisions: []change.LedgerRead{change.Absent{}}, wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: disk full\n", wantStdout: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next in Scoping and no root of the repository then returns 0 as without the failure telling it on stderr", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, processes: []change.ProcessFiles{}, want: 0, wantErr: "<nil>", wantSteps: []any{change.Found{State: "Scoping", Seen: 1700000001000, Entered: change.EnteredAt(1600000000000)}}, rootErr: errors.New("exit status 128"), decisions: []change.LedgerRead{change.Absent{}}, wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: cannot find the root of the repository: exit status 128\n", wantStdout: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next and a ledger that cannot be read then returns 2 having recorded the version alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next"}, processes: []change.ProcessFiles{{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}}, want: 2, wantErr: "cannot read the ledger: permission denied", wantSteps: []any{change.ProcessVersion{Seen: 1700000000000, Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.FileDigests{}, Policies: change.FileDigests{}}}}, telling: change.News{}, decisions: []change.LedgerRead{change.Unreadable{Err: errors.New("permission denied")}}},
		{name: "when Run with guard edit in PR then returns 0 recording the version alone as the pull request is not read", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"guard", "edit"}, processes: []change.ProcessFiles{{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}}, want: 0, wantErr: "<nil>", wantSteps: []any{change.ProcessVersion{Seen: 1700000000000, Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.FileDigests{}, Policies: change.FileDigests{}}}}, telling: change.News{}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"},
		{name: "when Run with hook edit in PR and a version that cannot be recorded then returns 0 with the failure in the report alone", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"hook", "edit"}, processes: []change.ProcessFiles{{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}}, want: 0, wantErr: "<nil>", wantSteps: []any{change.ProcessVersion{Seen: 1700000000000, Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.FileDigests{}, Policies: change.FileDigests{}}}}, recordErr: errors.New("disk full"), decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", wantStdout: "{\"code\":0,\"report\":\"cannot record the version of the process in the telemetry, which changes nothing else: disk full\\n\"}\n"},
		{name: "when Run with next --wait in PR and a policy written while it waited then returns 0 recording the version of each look", of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, created: change.Known{At: 1600000000}, start: time.UnixMilli(1700000000000), tick: time.Second, args: []string{"next", "--wait"}, processes: []change.ProcessFiles{{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}, {Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{{Name: "naming", Reading: change.FileContent("")}}}}, want: 0, wantErr: "<nil>", wantSteps: []any{change.ProcessVersion{Seen: 1700000001000, Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.FileDigests{}, Policies: change.FileDigests{}}}, change.Found{State: "PR", Seen: 1700000002000, Entered: change.OnlySeen{}}, change.ProcessVersion{Seen: 1700000006000, Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.FileDigests{}, Policies: change.FileDigests{"naming": change.Digest("e3b0c44298fc1c14")}}}, change.Found{State: "Editing", Seen: 1700000007000, Entered: change.OnlySeen{}}}, telling: change.News{}, decisions: []change.LedgerRead{change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", approved: []change.Decision{change.Waiting{Approval: change.Approval{By: change.ApprovedByUnknown{}}, Since: time.UnixMilli(1700000000000), For: change.MergeUnknown{}}, change.Settled{State: change.Failing{Fault: change.Conflicted{Base: "master"}}}}, wantStderr: "waiting for GitHub to find whether the pull request conflicts; checking again in 15s\n", wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":null,\"conflict\":{\"base\":\"master\"},\"reviews\":null,\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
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
				return decision, change.AttemptsRead{}, nil
			}
			var steps []any
			recordOnce := func(dir string, of change.ChangeName, seen change.Seen) (change.Telling, error) {
				if dir == tt.name && of == tt.of {
					steps = append(steps, seen)
				}
				switch seen.(type) {
				case change.ProcessVersion:
					return tt.telling, tt.recordErr
				case change.Found, change.AttemptsSeen, change.ChangeMerge, change.TokenReading:
				}
				return change.AlreadyTold{}, nil
			}
			topLevel := func() (string, error) {
				return tt.name, tt.rootErr
			}
			nextProcess, stopProcesses := iter.Pull(slices.Values(tt.processes))
			defer stopProcesses()
			readProcess := func(string) change.ProcessFiles {
				files, _ := nextProcess()
				return files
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
				return tt.tree, false
			}
			var stdout, stderr bytes.Buffer

			got, err := Run(tt.args, head, commonDir, creation, topLevel, nil, tree, approvedOnTrunk, nil, nil, readProcess, open, nil, nil, nil, nil, nil, nil, nil, nil, recordOnce, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, now, func(time.Duration) {}, random, lookupEnv, nil, nil, nil, nil, strings.NewReader(tt.tree), &stdout, &stderr)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(steps, tt.wantSteps) || stderr.String() != tt.wantStderr || stdout.String() != tt.wantStdout {
				t.Errorf("got %d, %v, steps %+v, stderr %q, stdout %q, want %d, %s, steps %+v, stderr %q, stdout %q", got, err, steps, stderr.String(), stdout.String(), tt.want, tt.wantErr, tt.wantSteps, tt.wantStderr, tt.wantStdout)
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
		recorded   map[string][]change.Event
		readErr    error
		received   []change.Received
		openErr    error
		failing    error
		stdout     io.Writer
		stderr     io.Writer
		want       int
		wantErr    string
		wantStdout string
		wantStderr string
	}{
		{name: "when Run with telemetry then returns 0 printing each record as one JSON line oldest first with the change named by its first record", args: []string{"telemetry"}, dir: "/repo/.git", recorded: map[string][]change.Event{"/repo/.git": {
			{ID: "C3", Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, What: change.StateEntry{State: "Editing", Seen: 1798506125000, Entered: change.EnteredAt(1798506125000)}},
			{ID: "B2", Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, What: change.CheckRun{Started: 1798506123456, Check: "lint", Transition: "edit", End: change.ShellExited{Code: 0}, DurationMS: 12}},
			{ID: "A1", Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, What: change.CheckRun{Started: 1798506124000, Check: "test", Transition: "task", End: change.ShellKilled{Signal: 9}}},
		}}, want: 0, wantErr: "<nil>", wantStdout: `{"id":"B2","type":"check-run","change":{"branch":"add-greeting","id":"C3"},"started-at":"2026-12-29T01:02:03.456Z","check":"lint","transition":"edit","outcome":{"exit":0},"duration-ms":12}
{"id":"A1","type":"check-run","change":{"branch":"add-greeting","id":"C3"},"started-at":"2026-12-29T01:02:04.000Z","check":"test","transition":"task","outcome":{"signal":9},"duration-ms":0}
{"id":"C3","type":"state-entry","change":{"branch":"add-greeting","id":"C3"},"seen-at":"2026-12-29T01:02:05.000Z","state":"Editing","entered-at":"2026-12-29T01:02:05.000Z"}
`},
		{name: "when Run with telemetry on a state another process saw between the ledger and the clock then returns 0 printing the sighting and the move", args: []string{"telemetry"}, dir: "/repo/.git", recorded: map[string][]change.Event{"/repo/.git": {
			{ID: "A1", Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, What: change.StateEntry{State: "Editing", Seen: 1798506123456, Entered: change.OnlySeen{}}},
			{ID: "B2", Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, What: change.StateEntry{State: "Editing", Seen: 1798506123460, Entered: change.EnteredAt(1798506123460)}},
		}}, want: 0, wantErr: "<nil>", wantStdout: `{"id":"A1","type":"state-entry","change":{"branch":"add-greeting","id":"A1"},"seen-at":"2026-12-29T01:02:03.456Z","state":"Editing"}
{"id":"B2","type":"state-entry","change":{"branch":"add-greeting","id":"A1"},"seen-at":"2026-12-29T01:02:03.460Z","state":"Editing","entered-at":"2026-12-29T01:02:03.460Z"}
`},
		{name: "when Run with telemetry and records received then returns 0 printing them among its own by their time and their place telling on stderr what is left out", args: []string{"telemetry"}, dir: "/repo/.git", recorded: map[string][]change.Event{"/repo/.git": {
			{ID: "B2", Change: change.ChangeName{Branch: "b", ID: "c0"}, What: change.StateEntry{State: "Scoping", Seen: 1798506123456, Entered: change.OnlySeen{}}},
			{ID: "D4", Change: change.ChangeName{Branch: "b", ID: "c0"}, What: change.StateEntry{State: "Editing", Seen: 1798506123456, Entered: change.OnlySeen{}}},
		}}, received: []change.Received{
			change.PlacedRecord{At: 1798506123456, Seq: 2, ID: "C3", Record: []byte(`{"id":"C3","type":"weather-report"}`)}, change.LeftOut{Ref: "refs/aoni/telemetry/2026-12/x", Why: errors.New("it points at no commit")}, change.PlacedRecord{At: 1798506123455, Seq: 9, ID: "A1", Record: []byte(`{"id":"A1","type":"weather-report"}`)}, change.PlacedRecord{At: 1798506123455, Seq: 9, ID: "A1", Record: []byte(`{"id":"A1","type":"weather-report"}`)},
		}, want: 0, wantErr: "<nil>", wantStdout: `{"id":"A1","type":"weather-report"}
{"id":"B2","type":"state-entry","change":{"branch":"b","id":"B2"},"seen-at":"2026-12-29T01:02:03.456Z","state":"Scoping"}
{"id":"C3","type":"weather-report"}
{"id":"D4","type":"state-entry","change":{"branch":"b","id":"B2"},"seen-at":"2026-12-29T01:02:03.456Z","state":"Editing"}
`, wantStderr: "left out of refs/aoni/telemetry/2026-12/x: it points at no commit\n"},
		{name: "when Run with telemetry and objects that cannot be read on then returns 2 with the error of git printing nothing", args: []string{"telemetry"}, dir: "/repo/.git", received: []change.Received{change.PlacedRecord{Seq: 1, ID: "A1", Record: []byte(`{"id":"A1"}`)}}, failing: errors.New("exit status 128"), want: 2, wantErr: "cannot read the telemetry received: exit status 128"},
		{name: "when Run with telemetry and something left out with an invalid stderr then returns 2 with the write error", args: []string{"telemetry"}, dir: "/repo/.git", received: []change.Received{change.LeftOut{Ref: "r", Why: errors.New("w")}}, stderr: (*os.File)(nil), want: 2, wantErr: "cannot report what is left out: invalid argument"},
		{name: "when Run with telemetry and more of its own than is held with nowhere to keep it then returns 2 with the error printing nothing", args: []string{"telemetry"}, dir: "/repo/.git", recorded: map[string][]change.Event{"/repo/.git": {{ID: "A1", What: change.CheckRun{Check: strings.Repeat("a", 16<<20), End: change.ShellExited{}}}}}, openErr: errors.New("disk full"), want: 2, wantErr: "cannot put the telemetry in order: disk full"},
		{name: "when Run with telemetry and more received than is held with nowhere to keep it then returns 2 with the error printing nothing", args: []string{"telemetry"}, dir: "/repo/.git", received: []change.Received{change.PlacedRecord{Seq: 1, ID: "A1", Record: []byte(strings.Repeat("a", 16<<20))}}, openErr: errors.New("disk full"), want: 2, wantErr: "cannot put the telemetry in order: disk full"},
		{name: "when Run with telemetry and no record then returns 0 printing nothing", args: []string{"telemetry"}, dir: "/repo/.git", want: 0, wantErr: "<nil>"},
		{name: "when Run with telemetry that cannot be read then returns 2 with the read error printing nothing", args: []string{"telemetry"}, dir: "/repo/.git", readErr: errors.New("disk failure"), want: 2, wantErr: "cannot read the telemetry: disk failure"},
		{name: "when Run with telemetry outside a repository then returns 2 with the error of git", args: []string{"telemetry"}, dirErr: errors.New("exit status 128"), want: 2, wantErr: "cannot find the git directory: exit status 128"},
		{name: "when Run with telemetry and an invalid stdout then returns 2 with the write error", args: []string{"telemetry"}, dir: "/repo/.git", recorded: map[string][]change.Event{"/repo/.git": {{ID: "A1", What: change.CheckRun{End: change.ShellExited{}}}}}, stdout: (*os.File)(nil), want: 2, wantErr: "cannot write the telemetry: invalid argument"},
		{name: "when Run with telemetry of more than is written at once and an invalid stdout then returns 2 with the write error", args: []string{"telemetry"}, dir: "/repo/.git", recorded: map[string][]change.Event{"/repo/.git": {{ID: "A1", What: change.CheckRun{Check: strings.Repeat("a", 8<<10), End: change.ShellExited{}}}}}, stdout: (*os.File)(nil), want: 2, wantErr: "cannot write the telemetry: invalid argument"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commonDir := func() (string, error) {
				return tt.dir, tt.dirErr
			}
			readTelemetry := func(dir string, _ change.Whose) ([]change.Event, error) {
				return tt.recorded[dir], tt.readErr
			}
			readReceived := func() iter.Seq2[change.Received, error] {
				return func(yield func(change.Received, error) bool) {
					for _, received := range tt.received {
						if !yield(received, nil) {
							return
						}
					}
					if tt.failing != nil {
						yield(nil, tt.failing)
					}
				}
			}
			openUnnamed := func() (io.ReadWriteCloser, error) {
				return nil, tt.openErr
			}
			var stdout, stderr bytes.Buffer

			got, err := Run(tt.args, nil, commonDir, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, readTelemetry, openUnnamed, readReceived, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), cmp.Or[io.Writer](tt.stdout, &stdout), cmp.Or[io.Writer](tt.stderr, &stderr))

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || stdout.String() != tt.wantStdout || stderr.String() != tt.wantStderr {
				t.Errorf("got %d, %v, %q, stderr %q, want %d, %s, %q, stderr %q", got, err, stdout.String(), stderr.String(), tt.want, tt.wantErr, tt.wantStdout, tt.wantStderr)
			}
		})
	}
}

func TestRunRecordingReviewActs(t *testing.T) {
	type noted struct {
		State  change.StateName
		Ledger string
		Kept   change.Keeping
		Trace  change.Happening
		Seen   change.Instant
	}
	tests := []struct {
		name       string
		args       []string
		stdin      string
		rounds     change.Count
		reviews    []string
		disputes   map[change.FindingID]string
		policies   change.DirectoryListed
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
		{name: "when Run with review with no findings then returns 0 recording the review between the ledger and the ref that keeps its tree", args: []string{"review"}, stdin: `{"findings": []}`, rounds: change.Counted{Entries: 1}, policies: change.DirectoryListed{{Name: "layout", Reading: change.FileContent("text = 't'\n")}, {Name: "tests", Reading: change.FileContent("review = true\ntext = 't'\n")}}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Trace: change.RecordedReview{At: 2000, Review: 0, Outline: change.ReviewOutline{Policies: change.MarkedPolicies{"tests"}, Findings: []change.FindingOutline{}}}}, {Kept: change.KeepingReview{Review: 0}}, {State: "HumanReview", Seen: 3000},
		}},
		{name: "when Run with review with a must finding kept after a dispute then returns 0 recording what the policies it was judged by were", args: []string{"review"}, stdin: `{"findings": [{"severity": "must", "policy": "tests", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "repeats": 1}, {"severity": "nit", "fix": "f"}]}`, rounds: change.Counted{Entries: 2}, reviews: []string{`{"findings":[{"severity":"must","policy":"tests","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, disputes: map[change.FindingID]string{1: `{"reason":"r"}`}, policies: change.DirectoryListed{{Name: "tests", Reading: change.FileContent("review = true\ntext = 't'\n")}}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Trace: change.RecordedReview{At: 2000, Review: 1, Outline: change.ReviewOutline{Policies: change.MarkedPolicies{"tests"}, Findings: []change.FindingOutline{change.MustOutline{ID: 1, Policy: "tests", Repeats: change.RepeatsDisputed(1)}, change.LesserOutline{ID: 2, Severity: "nit"}}}}}, {Kept: change.KeepingReview{Review: 1}}, {State: "Editing", Seen: 3000},
		}},
		{name: "when Run with review with no must finding and policies that cannot be read then returns 0 recording the review without them telling why on stderr", args: []string{"review"}, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, rounds: change.Counted{Entries: 1}, readErr: errors.New("permission denied"), recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Trace: change.RecordedReview{At: 2000, Review: 0, Outline: change.ReviewOutline{Policies: change.UntoldPolicies{}, Findings: []change.FindingOutline{change.LesserOutline{ID: 1, Severity: "nit"}}}}}, {Kept: change.KeepingReview{Review: 0}},
		}, wantStderr: "cannot record the policies of the review in the telemetry, which changes nothing else: cannot read the policies: permission denied\n"},
		{name: "when Run with review whose tree git cannot keep then returns 2 with the review recorded", args: []string{"review"}, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, rounds: change.Counted{Entries: 1}, recording: change.Recorded{}, keepErr: errors.New("exit status 128"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 2, wantErr: "the review is recorded in the ledger, but git cannot point a ref of aoni's own at its tree, so git gc may drop that tree: exit status 128", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Trace: change.RecordedReview{At: 2000, Review: 0, Outline: change.ReviewOutline{Policies: change.MarkedPolicies{}, Findings: []change.FindingOutline{change.LesserOutline{ID: 1, Severity: "nit"}}}}}, {Kept: change.KeepingReview{Review: 0}},
		}},
		{name: "when Run with review that another recorded first then returns 1 recording no review", args: []string{"review"}, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, rounds: change.Counted{Entries: 1}, recording: change.Preempted{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 1, wantErr: "another aoni review recorded a review of this change first; its findings stay in the ledger", wantNoted: []noted{{State: "AgentReview", Seen: 1000}}},
		{name: "when Run with review and neither its record nor its policies to be had then returns 0 as without the failures telling both on stderr", args: []string{"review"}, stdin: `{"findings": []}`, rounds: change.Counted{Entries: 1}, readErr: errors.New("permission denied"), recording: change.Recorded{}, recordErr: errors.New("disk full"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Kept: change.KeepingReview{Review: 0}}, {State: "HumanReview", Seen: 3000},
		}, wantStderr: "cannot record the policies of the review in the telemetry, which changes nothing else: cannot read the policies: permission denied\ncannot record the review in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with review and neither the telemetry nor stderr to write to then returns 2 with the write error after the change moved", args: []string{"review"}, stdin: `{"findings": []}`, rounds: change.Counted{Entries: 1}, recording: change.Recorded{}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 2, wantErr: "cannot report what the telemetry was left without: invalid argument", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.ReviewRecord"}, {Kept: change.KeepingReview{Review: 0}}, {State: "HumanReview", Seen: 3000},
		}},
		{name: "when Run with review --resolve then returns 0 recording the settlement between the ledger and the state the change moves to", args: []string{"review", "--resolve", "1", "declined"}, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[{"severity":"nit","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.Resolution"}, {Trace: change.SettledFinding{At: 2000, Review: 0, Resolution: change.Resolution{ID: 1, Settlement: change.Declined{}}}}, {State: "HumanReview", Seen: 3000},
		}},
		{name: "when Run with review --resolve and a settlement that cannot be recorded then returns 0 as without the failure telling it on stderr", args: []string{"review", "--resolve", "1", "accepted"}, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[{"severity":"nit","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, recording: change.Recorded{}, recordErr: errors.New("disk full"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.Resolution"}, {State: "HumanReview", Seen: 3000},
		}, wantStderr: "cannot record the settlement of the finding 1 in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with review --resolve and neither the telemetry nor stderr to write to then returns 2 with the write error after the change moved", args: []string{"review", "--resolve", "1", "accepted"}, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[{"severity":"nit","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, recording: change.Recorded{}, recordErr: errors.New("disk full"), stderr: (*os.File)(nil), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 2, wantErr: "cannot report the settlement left out of the telemetry: invalid argument", wantNoted: []noted{
			{State: "AgentReview", Seen: 1000}, {Ledger: "change.Resolution"}, {State: "HumanReview", Seen: 3000},
		}},
		{name: "when Run with review --dispute then returns 0 recording the dispute after the ledger without its reason", args: []string{"review", "--dispute", "2"}, stdin: `{"reason": "r"}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[{"severity":"nit","fix":"f"},{"severity":"must","policy":"tests","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{
			{State: "Editing", Seen: 1000}, {Ledger: "change.Dispute"}, {Trace: change.DisputedFinding{At: 2000, Review: 0, ID: 2}},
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
			writtenByChange := func(change.Known, change.Placement) (change.Locating, error) {
				return change.Locating{Saw: change.Kept{Tree: change.Tree(tt.tree)}}, nil
			}
			writtenSince := func(change.Known, change.Kept, change.Locating) (change.Lateness, error) {
				return change.Lateness{}, nil
			}
			changed := func(change.Known, change.Tree) (string, error) {
				return tt.settings, nil
			}
			recordOnce := func(_ string, _ change.ChangeName, seen change.Seen) (change.Telling, error) {
				switch s := seen.(type) {
				case change.Found:
					got = append(got, noted{State: s.State, Seen: s.Seen})
				case change.AttemptsSeen, change.ChangeMerge, change.ProcessVersion, change.TokenReading:
				}
				return change.AlreadyTold{}, nil
			}
			recordHappening := func(dir string, of change.ChangeName, first change.Happening, rest ...change.Happening) error {
				for _, what := range append([]change.Happening{first}, rest...) {
					switch h := what.(type) {
					case change.StateEntry:
						got = append(got, noted{State: h.State, Seen: h.Seen})
					case change.RecordedReview, change.SettledFinding, change.DisputedFinding:
						if tt.recordErr != nil {
							return tt.recordErr
						}
						if dir == tt.name && of == tt.of {
							got = append(got, noted{Trace: h})
						}
					case change.CheckRun, change.TokenUsage, change.ThreadTrace, change.WorkflowRun, change.ChangeMerge, change.ProcessVersion:
					}
				}
				return nil
			}
			keep := func(_ string, _ string, keeping change.Keeping) error {
				got = append(got, noted{Kept: keeping})
				return tt.keepErr
			}
			clock := tt.start.Add(-tt.tick)
			now := func() time.Time {
				told := clock
				clock = clock.Add(tt.tick)
				return told
			}
			readChecks := func(string) change.DirectoryReading { return change.DirectoryListed{} }
			readRules := func(string) change.DirectoryReading { return change.DirectoryListed{} }
			var stdout, stderr bytes.Buffer

			readProcess := func(root string) change.ProcessFiles {
				files := change.ProcessFiles{Settings: change.FileContent(tt.settings), Rules: readRules(root), Checks: readChecks(root), Policies: tt.policies}
				if tt.readErr != nil {
					files.Policies = change.DirectoryListed{{Name: tt.name, Reading: change.FileUnread{Err: tt.readErr}}}
				}
				return files
			}
			code, err := Run(tt.args, head, commonDir, creation, commonDir, nil, tree, nil, nil, nil, readProcess, open, changed, nil, nil, writtenByChange, writtenSince, nil, nil, recordHappening, recordOnce, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, keep, nil, now, nil, nil, nil, nil, nil, nil, nil, strings.NewReader(tt.stdin), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if code != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(got, tt.wantNoted) || stderr.String() != tt.wantStderr || stdout.String() != tt.wantStdout {
				t.Errorf("got %d, %v, noted %+v, stderr %q, stdout %q, want %d, %s, noted %+v, stderr %q, stdout %q", code, err, got, stderr.String(), stdout.String(), tt.want, tt.wantErr, tt.wantNoted, tt.wantStderr, tt.wantStdout)
			}
		})
	}
}

func TestRunRecordingThreadEntries(t *testing.T) {
	type noted struct {
		State  change.StateName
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
		policies   change.DirectoryListed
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
		{name: "when Run with review --reply that names a policy of the project then returns 0 recording the policy", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g","severity":"must","policy":"tests"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, policies: change.DirectoryListed{{Name: "tests", Reading: change.FileContent("text = 't'\n")}}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Reply"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 1, Entry: change.TurnOutline{Position: 2, Kind: "reply", Severity: change.MustGiven{Policy: change.PolicyID("tests")}, ShiftRight: change.Unmarked{}}}}}},
		{name: "when Run with review --reply that names a policy the project does not have then returns 0 recording it as absent", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g","severity":"must","policy":"a b"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Reply"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 1, Entry: change.TurnOutline{Position: 2, Kind: "reply", Severity: change.MustGiven{Policy: change.UntoldPolicy("absent")}, ShiftRight: change.Unmarked{}}}}}},
		{name: "when Run with review --reply that names a policy and policies that cannot be read then returns 0 recording it as unread telling why on stderr", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g","severity":"must","policy":"tests"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, readErr: errors.New("permission denied"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Reply"}, {Trace: change.ThreadTrace{At: 2000, Review: 0, Thread: 1, Entry: change.TurnOutline{Position: 2, Kind: "reply", Severity: change.MustGiven{Policy: change.UntoldPolicy("unread")}, ShiftRight: change.Unmarked{}}}}}, wantStderr: "cannot record which of the policies an entry of the thread 1 names in the telemetry, which changes nothing else: cannot read the policies: permission denied\n"},
		{name: "when Run with answer whose thread another opened first then returns 1 recording no comment", args: []string{"answer"}, stdin: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`, recording: change.Preempted{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 1, wantErr: "another aoni answer recorded its answer first; that answer stays in the ledger", wantNoted: []noted{{State: "HumanReview", Seen: 1000}}},
		{name: "when Run with review --reply that the ledger cannot record then returns 2 recording no reply", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.RecordFailed{Err: errors.New("disk full")}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 2, wantErr: "cannot record the reply: disk full", wantNoted: []noted{{State: "HumanReview", Seen: 1000}}},
		{name: "when Run with answer that abandons the change then returns 0 recording no entry", args: []string{"answer"}, stdin: `{"answer":"a","choice":"abandon"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Direction"}, {State: "Abandoned", Seen: 2000}}},
		{name: "when Run with review --resolve of the task of a thread then returns 0 recording no entry", args: []string{"review", "--resolve", "1", "accepted"}, stdin: ``, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, entries: map[change.ThreadID][]string{1: {`{"answer":"a","choice":"resolve","severity":"task"}`}}, recording: change.Recorded{}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}}},
		{name: "when Run with answer that opens a thread and no telemetry to record it then returns 0 as without the failure telling it on stderr", args: []string{"answer"}, stdin: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`, recording: change.Recorded{}, recordErr: errors.New("disk full"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Comment"}}, wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: disk full\ncannot record the comment that opens the thread 1 in the telemetry, which changes nothing else: disk full\n"},
		{name: "when Run with review --reply and neither its record nor its policy to be had then returns 0 as without the failures telling both on stderr", args: []string{"review", "--reply", "1"}, stdin: `{"stance":"ask","grounds":"g","severity":"must","policy":"tests"}`, comments: map[change.ThreadID]string{1: `{"answer":"a","at":{"file":"a","side":"new","start":1,"end":1}}`}, recording: change.Recorded{}, readErr: errors.New("permission denied"), recordErr: errors.New("disk full"), of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, rounds: change.Counted{Entries: 1}, reviews: []string{`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`}, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", start: time.UnixMilli(1000), tick: time.Second, want: 0, wantErr: "<nil>", wantNoted: []noted{{State: "HumanReview", Seen: 1000}, {Ledger: "change.Reply"}}, wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: disk full\ncannot record which of the policies an entry of the thread 1 names in the telemetry, which changes nothing else: cannot read the policies: permission denied\ncannot record the reply in the thread 1 in the telemetry, which changes nothing else: disk full\n"},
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
			recordOnce := func(_ string, _ change.ChangeName, seen change.Seen) (change.Telling, error) {
				switch s := seen.(type) {
				case change.Found:
					got = append(got, noted{State: s.State, Seen: s.Seen})
				case change.ProcessVersion:
					return change.AlreadyTold{}, tt.recordErr
				case change.AttemptsSeen, change.ChangeMerge, change.TokenReading:
				}
				return change.AlreadyTold{}, nil
			}
			recordHappening := func(dir string, of change.ChangeName, first change.Happening, rest ...change.Happening) error {
				for _, what := range append([]change.Happening{first}, rest...) {
					switch h := what.(type) {
					case change.StateEntry:
						got = append(got, noted{State: h.State, Seen: h.Seen})
					case change.ThreadTrace:
						if tt.recordErr != nil {
							return tt.recordErr
						}
						if dir == tt.name && of == tt.of {
							got = append(got, noted{Trace: h})
						}
					case change.CheckRun, change.TokenUsage, change.RecordedReview, change.SettledFinding, change.DisputedFinding, change.WorkflowRun, change.ChangeMerge, change.ProcessVersion:
					}
				}
				return nil
			}
			clock := tt.start.Add(-tt.tick)
			now := func() time.Time {
				told := clock
				clock = clock.Add(tt.tick)
				return told
			}
			var stdout, stderr bytes.Buffer

			readProcess := func(root string) change.ProcessFiles {
				files := change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: tt.policies}
				if tt.readErr != nil {
					files.Policies = change.DirectoryListed{{Name: tt.name, Reading: change.FileUnread{Err: tt.readErr}}}
				}
				return files
			}
			code, err := Run(tt.args, head, commonDir, creation, commonDir, nil, tree, nil, nil, nil, readProcess, open, nil, nil, nil, nil, nil, nil, nil, recordHappening, recordOnce, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, now, nil, nil, nil, nil, nil, nil, nil, strings.NewReader(tt.stdin), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if code != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(got, tt.wantNoted) || stderr.String() != tt.wantStderr || stdout.String() != tt.wantStdout {
				t.Errorf("got %d, %v, noted %+v, stderr %q, stdout %q, want %d, %s, noted %+v, stderr %q, stdout %q", code, err, got, stderr.String(), stdout.String(), tt.want, tt.wantErr, tt.wantNoted, tt.wantStderr, tt.wantStdout)
			}
		})
	}
}

func TestRunTelemetrySync(t *testing.T) {
	type sent struct {
		Dir    string
		Remote string
		Since  change.Instant
		At     time.Time
		Read   change.EventID
	}
	tests := []struct {
		name        string
		args        []string
		dir         string
		dirErr      error
		branches    change.Branches
		headErr     error
		sharings    map[change.RemoteHead]change.Sharing
		sharingsErr error
		recorded    map[string][]change.Event
		failures    map[string]error
		untaken     map[string][]string
		unreceived  map[string]error
		clearing    change.Clearing
		stderr      io.Writer
		at          time.Time
		limit       time.Duration
		want        int
		wantErr     string
		wantTold    string
		wantSent    []sent
		wantTaken   []string
		wantCleared []string
	}{
		{name: "when Run with telemetry sync then returns 0 having sent the log to each remote that shares from its day on", args: []string{"telemetry", "sync"}, dir: "/repo/.git", branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}, {Remote: "fork", Branch: "main"}, {Remote: "upstream", Branch: "main"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1), {Remote: "fork", Branch: "main"}: change.Unshared{}, {Remote: "upstream", Branch: "main"}: change.SharedSince(2)}, recorded: map[string][]change.Event{"/repo/.git": {{ID: "A1"}}}, at: time.UnixMilli(5), clearing: change.Cleared{}, limit: 10 * time.Minute, want: 0, wantErr: "<nil>", wantSent: []sent{{Dir: "/repo/.git", Remote: "origin", Since: 1, At: time.UnixMilli(5), Read: "A1"}, {Dir: "/repo/.git", Remote: "upstream", Since: 2, At: time.UnixMilli(5), Read: "A1"}}, wantTaken: []string{"/repo/.git origin", "/repo/.git upstream"}, wantCleared: []string{"/repo/.git [origin upstream]"}},
		{name: "when Run with telemetry sync and no remote that shares then returns 1 telling the setting that turns it on", args: []string{"telemetry", "sync"}, dir: "/repo/.git", branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "fork", Branch: "main"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "fork", Branch: "main"}: change.Unshared{}}, limit: 10 * time.Minute, want: 1, wantErr: "no remote shares the telemetry: none has share-since under [telemetry] in .shampoo/settings.toml on its default branch, as this clone last fetched it"},
		{name: "when Run with telemetry sync and a remote that fails then returns 2 naming it after the others got theirs", args: []string{"telemetry", "sync"}, dir: "/repo/.git", branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}, {Remote: "upstream", Branch: "main"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1), {Remote: "upstream", Branch: "main"}: change.SharedSince(2)}, recorded: map[string][]change.Event{"/repo/.git": {{ID: "A1"}}}, failures: map[string]error{"origin": errors.New("no route")}, at: time.UnixMilli(5), limit: 10 * time.Minute, want: 2, wantErr: `cannot share the telemetry: the remote "origin": no route`, wantSent: []sent{{Dir: "/repo/.git", Remote: "origin", Since: 1, At: time.UnixMilli(5), Read: "A1"}, {Dir: "/repo/.git", Remote: "upstream", Since: 2, At: time.UnixMilli(5), Read: "A1"}}, wantTaken: []string{"/repo/.git origin", "/repo/.git upstream"}},
		{name: "when Run with telemetry sync and refs that cannot be taken then returns 0 naming them on stderr", args: []string{"telemetry", "sync"}, dir: "/repo/.git", branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1)}, untaken: map[string][]string{"origin": {"refs/a", "refs/b"}}, clearing: change.Cleared{}, limit: 10 * time.Minute, want: 0, wantErr: "<nil>", wantTold: "not received from the remote \"origin\", as this clone holds something else there: refs/a\nnot received from the remote \"origin\", as this clone holds something else there: refs/b\n", wantTaken: []string{"/repo/.git origin"}, wantCleared: []string{"/repo/.git [origin]"}},
		{name: "when Run with telemetry sync and a remote that can neither be sent to nor received from then returns 2 telling both", args: []string{"telemetry", "sync"}, dir: "/repo/.git", branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1)}, failures: map[string]error{"origin": errors.New("push refused")}, unreceived: map[string]error{"origin": errors.New("fetch refused")}, limit: 10 * time.Minute, want: 2, wantErr: "cannot share the telemetry: the remote \"origin\": push refused\nfetch refused", wantTaken: []string{"/repo/.git origin"}},
		{name: "when Run with telemetry sync and a ref that cannot be taken with an invalid stderr then returns 2 with the write error", args: []string{"telemetry", "sync"}, dir: "/repo/.git", branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1)}, untaken: map[string][]string{"origin": {"refs/a"}}, stderr: (*os.File)(nil), limit: 10 * time.Minute, want: 2, wantErr: "cannot share the telemetry: the remote \"origin\": invalid argument", wantTaken: []string{"/repo/.git origin"}},
		{name: "when Run with telemetry sync and refs whose archive lacks a line then returns 0 naming them on stderr", args: []string{"telemetry", "sync"}, dir: "/repo/.git", branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1)}, clearing: change.Cleared{Lacking: []string{"refs/a", "refs/b"}}, limit: 10 * time.Minute, want: 0, wantErr: "<nil>", wantTold: "kept refs/a, which is gone from the remotes: the archive of its month lacks a line of it\nkept refs/b, which is gone from the remotes: the archive of its month lacks a line of it\n", wantTaken: []string{"/repo/.git origin"}, wantCleared: []string{"/repo/.git [origin]"}},
		{name: "when Run with telemetry sync and refs whose archive lacks a line with an invalid stderr then returns 2 with the write error", args: []string{"telemetry", "sync"}, dir: "/repo/.git", branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1)}, clearing: change.Cleared{Lacking: []string{"refs/a"}}, stderr: (*os.File)(nil), limit: 10 * time.Minute, want: 2, wantErr: "cannot report what is kept: invalid argument", wantTaken: []string{"/repo/.git origin"}, wantCleared: []string{"/repo/.git [origin]"}},
		{name: "when Run with telemetry sync and refs that cannot be deleted from the clone then returns 2 with the error", args: []string{"telemetry", "sync"}, dir: "/repo/.git", branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1)}, clearing: change.ClearingFailed{Err: errors.New("exit status 128")}, limit: 10 * time.Minute, want: 2, wantErr: "cannot delete from this clone what the archives hold: exit status 128", wantTaken: []string{"/repo/.git origin"}, wantCleared: []string{"/repo/.git [origin]"}},
		{name: "when Run with telemetry sync and settings that cannot be read then returns 2 with the error", args: []string{"telemetry", "sync"}, dir: "/repo/.git", sharingsErr: errors.New("exit status 128"), limit: 10 * time.Minute, want: 2, wantErr: "cannot share the telemetry: cannot read share-since of the remotes: exit status 128"},
		{name: "when Run with telemetry sync outside a repository then returns 2 with the error of git", args: []string{"telemetry", "sync"}, dirErr: errors.New("exit status 128"), limit: 10 * time.Minute, want: 2, wantErr: "cannot share the telemetry: cannot find the git directory: exit status 128"},
		{name: "when Run with telemetry sync and remotes that cannot be told then returns 2 with the error of git", args: []string{"telemetry", "sync"}, dir: "/repo/.git", headErr: errors.New("exit status 128"), limit: 10 * time.Minute, want: 2, wantErr: "cannot share the telemetry: cannot read the default branches of the remotes from git: exit status 128"},
		{name: "when Run with telemetry sync and an argument then returns 2 with the usage sending nothing", args: []string{"telemetry", "sync", "origin"}, want: 2, wantErr: "usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type limited struct{}
			var got []sent
			network := func(limit time.Duration) (context.Context, context.CancelFunc) {
				return context.WithCancel(context.WithValue(t.Context(), limited{}, limit))
			}
			readSharings := func(ctx context.Context, heads change.RemoteHeads) ([]change.RemoteSharing, error) {
				if ctx.Value(limited{}) != tt.limit {
					t.Errorf("got the limit %v, want %v", ctx.Value(limited{}), tt.limit)
				}
				sharings := []change.RemoteSharing{}
				for _, head := range heads {
					sharings = append(sharings, change.RemoteSharing{Remote: head.Remote, Sharing: tt.sharings[head]})
				}
				return sharings, tt.sharingsErr
			}
			send := func(ctx context.Context, dir string, remote string, since change.Instant, at time.Time, read func(change.Whose) ([]change.Event, error)) change.Delivering {
				events, err := read(change.EveryChange{})
				for _, event := range events {
					got = append(got, sent{Dir: dir, Remote: remote, Since: since, At: at, Read: event.ID})
				}
				if err := errors.Join(err, ctx.Err(), tt.failures[remote]); err != nil {
					return change.DeliveryFailed{Err: err}
				}
				return change.Delivered{}
			}
			var taken []string
			receive := func(ctx context.Context, dir string, remote string) change.Taking {
				taken = append(taken, strings.TrimSpace(fmt.Sprintln(dir, remote)))
				if err := errors.Join(ctx.Err(), tt.unreceived[remote]); err != nil {
					return change.TakingFailed{Err: err}
				}
				if untaken, some := tt.untaken[remote]; some {
					return change.SomeUntaken{Refs: untaken}
				}
				return change.AllTaken{}
			}
			var cleared []string
			clearing := func(ctx context.Context, dir string, remotes []string) change.Clearing {
				if ctx.Err() != nil {
					t.Error(ctx.Err())
				}
				cleared = append(cleared, strings.TrimSpace(fmt.Sprintln(dir, remotes)))
				return tt.clearing
			}
			var stdout, stderr bytes.Buffer

			code, err := Run(tt.args, func() (change.Branches, error) { return tt.branches, tt.headErr }, func() (string, error) { return tt.dir, tt.dirErr }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, func(dir string, _ change.Whose) ([]change.Event, error) { return tt.recorded[dir], nil }, nil, nil, network, readSharings, send, receive, clearing, nil, nil, nil, nil, nil, nil, nil, func() time.Time { return tt.at }, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if code != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(got, tt.wantSent) || !slices.Equal(taken, tt.wantTaken) || !slices.Equal(cleared, tt.wantCleared) || stdout.String()+stderr.String() != tt.wantTold {
				t.Errorf("got %d, %v, sending %+v, taking %q, clearing %q, stdout %q, stderr %q, want %d, %s, sending %+v, taking %q, clearing %q", code, err, got, taken, cleared, stdout.String(), stderr.String(), tt.want, tt.wantErr, tt.wantSent, tt.wantTaken, tt.wantCleared)
			}
		})
	}
}

func TestRunTelemetryArchive(t *testing.T) {
	type archived struct {
		Remote string
		At     time.Time
		Steps  int
	}
	tests := []struct {
		name         string
		args         []string
		branches     change.Branches
		sharings     map[change.RemoteHead]change.Sharing
		steps        map[string][]change.Archiving
		stderr       io.Writer
		at           time.Time
		limit        time.Duration
		want         int
		wantErr      string
		wantTold     string
		wantArchived []archived
	}{
		{name: "when Run with telemetry archive then returns 0 telling what is deleted and where it goes on each remote that shares", args: []string{"telemetry", "archive"}, branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}, {Remote: "upstream", Branch: "main"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1), {Remote: "upstream", Branch: "main"}: change.SharedSince(2)}, at: time.UnixMilli(5), limit: 10 * time.Minute, steps: map[string][]change.Archiving{"origin": {change.Replacing{Refs: []change.CommitRef{{Name: "refs/a"}, {Name: "refs/b"}}, Archive: change.CommitRef{Name: "refs/n"}}, change.LeftOut{Ref: "refs/c", Why: errors.New("no commit")}}, "upstream": {change.Replacing{Refs: []change.CommitRef{{Name: "refs/a"}}, Archive: change.CommitRef{Name: "refs/m"}}}}, want: 0, wantErr: "<nil>", wantTold: "deleting 2 refs on the remote \"origin\", whose records are in refs/n from then on\nleft as it is on the remote \"origin\": refs/c: no commit\ndeleting 1 ref on the remote \"upstream\", whose records are in refs/m from then on\n", wantArchived: []archived{{Remote: "origin", At: time.UnixMilli(5), Steps: 2}, {Remote: "upstream", At: time.UnixMilli(5), Steps: 1}}},
		{name: "when Run with telemetry archive and nothing to archive then returns 0 telling nothing", args: []string{"telemetry", "archive"}, branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}, {Remote: "upstream", Branch: "main"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1), {Remote: "upstream", Branch: "main"}: change.Unshared{}}, at: time.UnixMilli(5), limit: 10 * time.Minute, want: 0, wantErr: "<nil>", wantArchived: []archived{{Remote: "origin", At: time.UnixMilli(5)}}},
		{name: "when Run with telemetry archive and months that fail then returns 2 with each after the other remotes were archived", args: []string{"telemetry", "archive"}, branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}, {Remote: "upstream", Branch: "main"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1), {Remote: "upstream", Branch: "main"}: change.SharedSince(2)}, at: time.UnixMilli(5), limit: 10 * time.Minute, steps: map[string][]change.Archiving{"origin": {change.ArchivingFailed{Err: errors.New("the month 2026-10: refused")}, change.ArchivingFailed{Err: errors.New("the month 2026-11: refused")}}}, want: 2, wantErr: "cannot archive the telemetry: the remote \"origin\": the month 2026-10: refused\nthe month 2026-11: refused", wantArchived: []archived{{Remote: "origin", At: time.UnixMilli(5), Steps: 2}, {Remote: "upstream", At: time.UnixMilli(5)}}},
		{name: "when Run with telemetry archive and no remote that shares then returns 1 telling the setting that turns it on", args: []string{"telemetry", "archive"}, branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "fork", Branch: "main"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "fork", Branch: "main"}: change.Unshared{}}, limit: 10 * time.Minute, want: 1, wantErr: "no remote shares the telemetry: none has share-since under [telemetry] in .shampoo/settings.toml on its default branch, as this clone last fetched it"},
		{name: "when Run with telemetry archive and an invalid stderr then returns 2 with the write error going no further", args: []string{"telemetry", "archive"}, branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}, {Remote: "upstream", Branch: "main"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1), {Remote: "upstream", Branch: "main"}: change.Unshared{}}, at: time.UnixMilli(5), limit: 10 * time.Minute, steps: map[string][]change.Archiving{"origin": {change.Replacing{Refs: []change.CommitRef{{Name: "refs/a"}}}, change.LeftOut{}}}, stderr: (*os.File)(nil), want: 2, wantErr: "cannot archive the telemetry: the remote \"origin\": invalid argument", wantArchived: []archived{{Remote: "origin", At: time.UnixMilli(5), Steps: 1}}},
		{name: "when Run with telemetry archive and a ref left as it is with an invalid stderr then returns 2 with the write error going no further", args: []string{"telemetry", "archive"}, branches: change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}, {Remote: "upstream", Branch: "main"}}}, sharings: map[change.RemoteHead]change.Sharing{{Remote: "origin", Branch: "trunk"}: change.SharedSince(1), {Remote: "upstream", Branch: "main"}: change.Unshared{}}, at: time.UnixMilli(5), limit: 10 * time.Minute, steps: map[string][]change.Archiving{"origin": {change.LeftOut{Why: errors.New("no commit")}, change.Replacing{}}}, stderr: (*os.File)(nil), want: 2, wantErr: "cannot archive the telemetry: the remote \"origin\": invalid argument", wantArchived: []archived{{Remote: "origin", At: time.UnixMilli(5), Steps: 1}}},
		{name: "when Run with telemetry archive and an argument then returns 2 with the usage archiving nothing", args: []string{"telemetry", "archive", "2026-10"}, want: 2, wantErr: "usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type limited struct{}
			var got []archived
			network := func(limit time.Duration) (context.Context, context.CancelFunc) {
				return context.WithCancel(context.WithValue(t.Context(), limited{}, limit))
			}
			readSharings := func(_ context.Context, heads change.RemoteHeads) ([]change.RemoteSharing, error) {
				sharings := []change.RemoteSharing{}
				for _, head := range heads {
					sharings = append(sharings, change.RemoteSharing{Remote: head.Remote, Sharing: tt.sharings[head]})
				}
				return sharings, nil
			}
			archive := func(ctx context.Context, remote string, at time.Time, _ func() (io.ReadWriteCloser, error)) iter.Seq[change.Archiving] {
				return func(yield func(change.Archiving) bool) {
					if ctx.Value(limited{}) != tt.limit || ctx.Err() != nil {
						t.Errorf("got the limit %v, %v, want %v", ctx.Value(limited{}), ctx.Err(), tt.limit)
					}
					of := archived{Remote: remote, At: at}
					for _, step := range tt.steps[remote] {
						of.Steps++
						if !yield(step) {
							break
						}
					}
					got = append(got, of)
				}
			}
			var stdout, stderr bytes.Buffer

			code, err := Run(tt.args, func() (change.Branches, error) { return tt.branches, nil }, func() (string, error) { return tt.name, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, network, readSharings, nil, nil, nil, archive, nil, nil, nil, nil, nil, nil, func() time.Time { return tt.at }, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if code != tt.want || fmt.Sprint(err) != tt.wantErr || !slices.Equal(got, tt.wantArchived) || stdout.String()+stderr.String() != tt.wantTold {
				t.Errorf("got %d, %v, archiving %+v, stdout %q, stderr %q, want %d, %s, archiving %+v, telling %q", code, err, got, stdout.String(), stderr.String(), tt.want, tt.wantErr, tt.wantArchived, tt.wantTold)
			}
		})
	}
}
