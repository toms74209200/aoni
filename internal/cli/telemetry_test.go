//go:build small

package cli

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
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

			got, err := Run(tt.args, head, commonDir, creation, commonDir, tree, nil, nil, nil, nil, readSettings, open, readChecks, readRules, changed, nil, nil, nil, nil, runCheck, nil, recordCheckRun, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, strings.NewReader(tt.settings), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(runs, tt.wantRuns) || stderr.String() != tt.wantStderr || stdout.String() != tt.wantStdout {
				t.Errorf("got %d, %v, runs %+v, stderr %q, stdout %q, want %d, %s, runs %+v, stderr %q, stdout %q", got, err, runs, stderr.String(), stdout.String(), tt.want, tt.wantErr, tt.wantRuns, tt.wantStderr, tt.wantStdout)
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

			got, err := Run(tt.args, nil, commonDir, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, readTelemetry, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), cmp.Or[io.Writer](tt.stdout, &stdout), &stderr)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || stdout.String() != tt.wantStdout || stderr.String() != tt.wantStderr {
				t.Errorf("got %d, %v, %q, stderr %q, want %d, %s, %q, stderr %q", got, err, stdout.String(), stderr.String(), tt.want, tt.wantErr, tt.wantStdout, tt.wantStderr)
			}
		})
	}
}
