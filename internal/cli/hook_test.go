//go:build small

package cli

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func TestRunHook(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		head           func() (change.Branches, error)
		read           change.LedgerRead
		editPassed     change.LedgerRead
		editFailed     change.LedgerRead
		editMisbehaved change.LedgerRead
		rules          []change.RuleFile
		recording      change.Recording
		failures       int
		settings       string
		exited         change.Exited
		stdout         io.Writer
		want           int
		wantStdout     string
		wantErr        error
		wantStderr     string
		dir            string
		entry          string
		root           string
		tree           string
		diff           string
	}{
		{name: "when Run with hook edit in Editing on the tree of a failed edit check then returns 0 blocking with its report as JSON", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, editFailed: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","report":"found TODO"}`)}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: found TODO\\n\",\"decision\":\"block\",\"reason\":\"Error: found TODO\\n\",\"followup_message\":\"Error: found TODO\\n\",\"additional_context\":\"Error: found TODO\\n\"}\n"},
		{name: "when Run with hook edit in Editing with a newly run check of edit failing then returns 0 blocking with its report as JSON", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, editPassed: change.Present{Content: []byte(`{"tree":"9bc0b5c8a3a0b8e2c1d0d3c0b6a1f0e9d8c7b6a5"}`)}, rules: []change.RuleFile{{Name: "no-todo", Content: []byte("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: change.Exited{Code: 1, Output: []byte("found TODO\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the check \\\"lint\\\" exited 1, which the judge of the rule \\\"no-todo\\\" maps to task-failure, so it failed:\\nfound TODO\\n\\n\",\"decision\":\"block\",\"reason\":\"Error: the check \\\"lint\\\" exited 1, which the judge of the rule \\\"no-todo\\\" maps to task-failure, so it failed:\\nfound TODO\\n\\n\",\"followup_message\":\"Error: the check \\\"lint\\\" exited 1, which the judge of the rule \\\"no-todo\\\" maps to task-failure, so it failed:\\nfound TODO\\n\\n\",\"additional_context\":\"Error: the check \\\"lint\\\" exited 1, which the judge of the rule \\\"no-todo\\\" maps to task-failure, so it failed:\\nfound TODO\\n\\n\"}\n"},
		{name: "when Run with hook edit in Editing with a newly run check of edit misbehaving then returns 0 showing its report as JSON without blocking", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, editPassed: change.Present{Content: []byte(`{"tree":"9bc0b5c8a3a0b8e2c1d0d3c0b6a1f0e9d8c7b6a5"}`)}, rules: []change.RuleFile{{Name: "no-todo", Content: []byte("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: change.Exited{Code: 127, Output: []byte("sh: 1: scripts/lint.sh: not found\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: the check \\\"lint\\\" exited 127, which the judge of the rule \\\"no-todo\\\" maps to workflow-failure, so it misbehaved:\\nsh: 1: scripts/lint.sh: not found\\n\\n\",\"systemMessage\":\"Error: the check \\\"lint\\\" exited 127, which the judge of the rule \\\"no-todo\\\" maps to workflow-failure, so it misbehaved:\\nsh: 1: scripts/lint.sh: not found\\n\\n\"}\n"},
		{name: "when Run with hook edit in Editing on the tree of a misbehaving edit check then returns 0 showing its report as JSON without blocking", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, editMisbehaved: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","report":"sh: 1: scripts/lint.sh: not found"}`)}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: sh: 1: scripts/lint.sh: not found\\n\",\"systemMessage\":\"Error: sh: 1: scripts/lint.sh: not found\\n\"}\n"},
		{name: "when Run with hook edit on the default branch then returns 0 with the code 0 as JSON neither blocking nor showing", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: []string{"trunk"}}, nil
		}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":0,\"report\":\"\"}\n"},
		{name: "when Run with hook edit outside Editing then returns 0 with the code 0 as JSON neither blocking nor showing", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Absent{}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":0,\"report\":\"\"}\n"},
		{name: "when Run with hook task in Editing with every check passing then returns 0 blocking with aoni next as JSON", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, exited: change.Exited{Code: 0, Output: []byte("ok\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":0,\"report\":\"\",\"decision\":\"block\",\"reason\":\"aoni guard task passed and the change is in AgentReview; run aoni next for what to do there\",\"followup_message\":\"aoni guard task passed and the change is in AgentReview; run aoni next for what to do there\",\"additional_context\":\"aoni guard task passed and the change is in AgentReview; run aoni next for what to do there\"}\n"},
		{name: "when Run with hook task in Editing with a failing check within the budget then returns 0 blocking with its report as JSON", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, exited: change.Exited{Code: 1, Output: []byte("found TODO\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\n\",\"decision\":\"block\",\"reason\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\n\",\"followup_message\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\n\",\"additional_context\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\n\"}\n"},
		{name: "when Run with hook task in Editing with a failing check over the budget then returns 0 showing the Stuck as JSON without blocking", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, failures: 3, exited: change.Exited{Code: 1, Output: []byte("found TODO\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nthe failed runs of aoni guard task ran over their budget of 3; the change is in Stuck, for a human to direct through aoni answer\\n\",\"systemMessage\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nthe failed runs of aoni guard task ran over their budget of 3; the change is in Stuck, for a human to direct through aoni answer\\n\"}\n"},
		{name: "when Run with hook task in Editing with a failing check whose failed run another run recorded first then returns 0 blocking with its report as JSON", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, recording: change.Preempted{}, exited: change.Exited{Code: 1, Output: []byte("found TODO\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nanother aoni guard task recorded a failed run of this change first\\n\",\"decision\":\"block\",\"reason\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nanother aoni guard task recorded a failed run of this change first\\n\",\"followup_message\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nanother aoni guard task recorded a failed run of this change first\\n\",\"additional_context\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nanother aoni guard task recorded a failed run of this change first\\n\"}\n"},
		{name: "when Run with hook task in Editing with a misbehaving check then returns 0 showing its report as JSON without blocking", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, exited: change.Exited{Code: 127, Output: []byte("sh: 1: scripts/lint.sh: not found\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: the check \\\"lint\\\" exited 127, which is neither 0 nor 1, so it misbehaved:\\nsh: 1: scripts/lint.sh: not found\\n\\n\",\"systemMessage\":\"Error: the check \\\"lint\\\" exited 127, which is neither 0 nor 1, so it misbehaved:\\nsh: 1: scripts/lint.sh: not found\\n\\n\"}\n"},
		{name: "when Run with hook task in Scoping then returns 0 showing why as JSON without blocking", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, read: change.Absent{}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\",\"systemMessage\":\"Error: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\"}\n"},
		{name: "when Run with hook task whose HEAD cannot be read then returns 0 showing the failure of aoni as JSON without blocking", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{}, errors.New("exit status 128")
		}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot read HEAD from git: exit status 128\\n\",\"systemMessage\":\"Error: cannot read HEAD from git: exit status 128\\n\"}\n"},
		{name: "when Run with hook task and an invalid stdout then returns 2 with the write error", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: []string{"trunk"}}, nil
		}, stdout: (*os.File)(nil), dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 2, wantErr: errors.New("cannot write the answer of the hook: invalid argument")},
		{name: "when Run with hook followed by no transition then returns 2 with the usage", args: []string{"hook"}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 2, wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|screen|policies|init|version|help")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return tt.read
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked: func() change.Count {
						return change.Counted{}
					},
					Answered: func() change.Count {
						return change.Counted{}
					},
					Stopped: func() change.Count {
						return change.Counted{}
					},
					Directed: func() change.Count {
						return change.Counted{}
					},
					Rounds: func() change.Count {
						return change.Counted{}
					},
					Reviewed: func() change.Count {
						return change.Counted{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
					EditPassed: func() change.LedgerRead {
						return cmp.Or[change.LedgerRead](tt.editPassed, change.Absent{})
					},
					PassEdit: func(change.EditPass) error {
						return nil
					},
					FailEdit: func(change.EditFailure) error {
						return nil
					},
					MisbehaveEdit: func(change.EditMisbehavior) error {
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
					EditFailed: func() change.LedgerRead {
						return cmp.Or[change.LedgerRead](tt.editFailed, change.Absent{})
					},
					EditMisbehaved: func() change.LedgerRead {
						return cmp.Or[change.LedgerRead](tt.editMisbehaved, change.Absent{})
					},
					Declare: func(change.Round) change.Recording {
						return change.Recorded{}
					},
					Failures: func(change.Round, change.NextDirection) change.Count {
						return change.Counted{Entries: tt.failures}
					},
					Fail: func(change.Round, change.NextDirection, change.FailedRun) change.Recording {
						return cmp.Or[change.Recording](tt.recording, change.Recorded{})
					},
					Stop: func(change.NextDirection) change.Recording {
						return change.Recorded{}
					},
				}
			}
			commonDir := func() (string, error) {
				return tt.dir, nil
			}
			creation := func(string) (change.Creation, error) {
				return change.Known{Entry: tt.entry}, nil
			}
			topLevel := func() (string, error) {
				return tt.root, nil
			}
			workingTree := func() (string, error) {
				return tt.tree, nil
			}
			readChecks := func(string) ([]change.CheckFile, error) {
				return []change.CheckFile{{Name: "lint", Content: []byte("command = \"scripts/lint.sh\"\n")}}, nil
			}
			readRules := func(string) ([]change.RuleFile, error) {
				return tt.rules, nil
			}
			changed := func(change.Known, change.Tree) (string, error) {
				return tt.diff, nil
			}
			changedSince := func(change.Tree, change.Tree) (string, error) {
				return tt.diff, nil
			}
			runCheck := func(string, change.Command) (change.Exited, error) {
				return tt.exited, nil
			}
			readSettings := func(string) ([]byte, error) {
				return []byte(tt.settings), nil
			}
			var stdout, stderr bytes.Buffer

			got, err := Run(tt.args, tt.head, commonDir, creation, topLevel, workingTree, nil, nil, nil, nil, nil, nil, readSettings, open, readChecks, readRules, changed, changedSince, nil, nil, nil, nil, runCheck, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, &bytes.Buffer{}, cmp.Or[io.Writer](tt.stdout, &stdout), &stderr)

			if got != tt.want || stdout.String() != tt.wantStdout || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || stderr.String() != tt.wantStderr {
				t.Errorf("got %d, %q, %v, stderr %q, want %d, %q, %v, stderr %q", got, stdout.String(), err, stderr.String(), tt.want, tt.wantStdout, tt.wantErr, tt.wantStderr)
			}
		})
	}
}
