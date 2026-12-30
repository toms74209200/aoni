//go:build small

package cli

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"testing/iotest"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func TestRunHook(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		head       func() (change.Branches, error)
		read       change.LedgerRead
		unchecked  change.Edit
		rules      change.DirectoryListed
		recording  change.Recording
		failures   int
		settings   string
		exited     change.Exited
		stdout     io.Writer
		want       int
		wantStdout string
		wantErr    error
		wantStderr string
		dir        string
		entry      string
		root       string
		tree       string
		diff       string
	}{
		{name: "when Run with hook edit in Editing on the tree of a failed edit check then returns 0 blocking with its report as JSON", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, unchecked: change.Refailed{Report: "found TODO"}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: found TODO\\n\",\"decision\":\"block\",\"reason\":\"Error: found TODO\\n\",\"followup_message\":\"Error: found TODO\\n\",\"additional_context\":\"Error: found TODO\\n\"}\n"},
		{name: "when Run with hook edit in Editing with a newly run check of edit failing then returns 0 blocking with its report as JSON", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, rules: change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: change.Exited{Code: 1, Output: []byte("found TODO\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the check \\\"lint\\\" exited 1, which the judge of the rule \\\"no-todo\\\" maps to task-failure, so it failed:\\nfound TODO\\n\\n\",\"decision\":\"block\",\"reason\":\"Error: the check \\\"lint\\\" exited 1, which the judge of the rule \\\"no-todo\\\" maps to task-failure, so it failed:\\nfound TODO\\n\\n\",\"followup_message\":\"Error: the check \\\"lint\\\" exited 1, which the judge of the rule \\\"no-todo\\\" maps to task-failure, so it failed:\\nfound TODO\\n\\n\",\"additional_context\":\"Error: the check \\\"lint\\\" exited 1, which the judge of the rule \\\"no-todo\\\" maps to task-failure, so it failed:\\nfound TODO\\n\\n\"}\n"},
		{name: "when Run with hook edit in Editing with a newly run check of edit misbehaving then returns 0 showing its report as JSON without blocking", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, rules: change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: change.Exited{Code: 127, Output: []byte("sh: 1: scripts/lint.sh: not found\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: the check \\\"lint\\\" exited 127, which the judge of the rule \\\"no-todo\\\" maps to workflow-failure, so it misbehaved:\\nsh: 1: scripts/lint.sh: not found\\n\\n\",\"systemMessage\":\"Error: the check \\\"lint\\\" exited 127, which the judge of the rule \\\"no-todo\\\" maps to workflow-failure, so it misbehaved:\\nsh: 1: scripts/lint.sh: not found\\n\\n\"}\n"},
		{name: "when Run with hook edit in Editing on the tree of a misbehaving edit check then returns 0 showing its report as JSON without blocking", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, unchecked: change.Remisbehaved{Report: "sh: 1: scripts/lint.sh: not found"}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: sh: 1: scripts/lint.sh: not found\\n\",\"systemMessage\":\"Error: sh: 1: scripts/lint.sh: not found\\n\"}\n"},
		{name: "when Run with hook edit on the default branch then returns 0 with the code 0 as JSON neither blocking nor showing", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", want: 0, wantStdout: "{\"code\":0,\"report\":\"\"}\n"},
		{name: "when Run with hook edit outside Editing then returns 0 with the code 0 as JSON neither blocking nor showing", args: []string{"hook", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Absent{}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", want: 0, wantStdout: "{\"code\":0,\"report\":\"\"}\n"},
		{name: "when Run with hook task in Editing with every check passing then returns 0 blocking with aoni next as JSON", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, exited: change.Exited{Code: 0, Output: []byte("ok\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":0,\"report\":\"\",\"decision\":\"block\",\"reason\":\"aoni guard task passed and the change is in AgentReview; run aoni next for what to do there\",\"followup_message\":\"aoni guard task passed and the change is in AgentReview; run aoni next for what to do there\",\"additional_context\":\"aoni guard task passed and the change is in AgentReview; run aoni next for what to do there\"}\n"},
		{name: "when Run with hook task in Editing with a failing check within the budget then returns 0 blocking with its report as JSON", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, exited: change.Exited{Code: 1, Output: []byte("found TODO\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\n\",\"decision\":\"block\",\"reason\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\n\",\"followup_message\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\n\",\"additional_context\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\n\"}\n"},
		{name: "when Run with hook task in Editing with a failing check over the budget then returns 0 showing the Stuck as JSON without blocking", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, failures: 3, exited: change.Exited{Code: 1, Output: []byte("found TODO\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\nthe failed runs of aoni guard task ran over their budget of 3; the change is in Stuck, for a human to direct through aoni answer\\n\",\"systemMessage\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\nthe failed runs of aoni guard task ran over their budget of 3; the change is in Stuck, for a human to direct through aoni answer\\n\"}\n"},
		{name: "when Run with hook task in Editing with a failing check whose failed run another run recorded first then returns 0 blocking with its report as JSON", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, recording: change.Preempted{}, exited: change.Exited{Code: 1, Output: []byte("found TODO\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\nanother aoni guard task recorded a failed run of this change first\\n\",\"decision\":\"block\",\"reason\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\nanother aoni guard task recorded a failed run of this change first\\n\",\"followup_message\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\nanother aoni guard task recorded a failed run of this change first\\n\",\"additional_context\":\"Error: the check \\\"lint\\\" failed:\\nfound TODO\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\nanother aoni guard task recorded a failed run of this change first\\n\"}\n"},
		{name: "when Run with hook task in Editing with a misbehaving check then returns 0 showing its report as JSON without blocking", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, exited: change.Exited{Code: 127, Output: []byte("sh: 1: scripts/lint.sh: not found\n")}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: the check \\\"lint\\\" exited 127, which is neither 0 nor 1, so it misbehaved:\\nsh: 1: scripts/lint.sh: not found\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\n\",\"systemMessage\":\"Error: the check \\\"lint\\\" exited 127, which is neither 0 nor 1, so it misbehaved:\\nsh: 1: scripts/lint.sh: not found\\n\\nwarning: no rule is set for the check \\\"lint\\\"\\n\"}\n"},
		{name: "when Run with hook task in Scoping then returns 0 showing why as JSON without blocking", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, read: change.Absent{}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\",\"systemMessage\":\"Error: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\"}\n"},
		{name: "when Run with hook task whose HEAD cannot be read then returns 0 showing the failure of aoni as JSON without blocking", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{}, errors.New("exit status 128")
		}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot read HEAD from git: exit status 128\\n\",\"systemMessage\":\"Error: cannot read HEAD from git: exit status 128\\n\"}\n"},
		{name: "when Run with hook task and an invalid stdout then returns 2 with the write error", args: []string{"hook", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, stdout: (*os.File)(nil), dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 2, wantErr: errors.New("cannot write the answer of the hook: invalid argument")},
		{name: "when Run with hook followed by no transition then returns 2 with the usage", args: []string{"hook"}, dir: "/repo/.git", entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", root: "/repo", tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", want: 2, wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help")},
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
					Unchecked: func() (change.Edit, error) {
						return tt.unchecked, nil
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
			changed := func(change.Known, change.Tree) (string, error) {
				return tt.diff, nil
			}
			runCheck := func(string, change.Command) (change.Exited, error) {
				return tt.exited, nil
			}
			statStdin := func() (fs.FileInfo, error) {
				return fstest.MapFS{tt.name: {}}.Stat(tt.name)
			}
			var stdout, stderr bytes.Buffer

			readProcess := func(string) change.ProcessFiles {
				return change.ProcessFiles{Settings: change.FileContent(tt.settings), Rules: tt.rules, Checks: change.DirectoryListed([]change.ProcessFile{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}), Policies: change.DirectoryListed{}}
			}
			got, err := Run(tt.args, tt.head, commonDir, creation, topLevel, workingTree, nil, nil, nil, nil, readProcess, open, changed, nil, nil, nil, nil, runCheck, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, time.Now, nil, nil, nil, nil, nil, nil, statStdin, &bytes.Buffer{}, cmp.Or[io.Writer](tt.stdout, &stdout), &stderr)

			if got != tt.want || stdout.String() != tt.wantStdout || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || stderr.String() != tt.wantStderr {
				t.Errorf("got %d, %q, %v, stderr %q, want %d, %q, %v, stderr %q", got, stdout.String(), err, stderr.String(), tt.want, tt.wantStdout, tt.wantErr, tt.wantStderr)
			}
		})
	}
}

type hookStep int

const (
	holdStep hookStep = iota
	transcriptStep
	readStep
	moveStep
	releaseStep
	spendStep
	traceStep
)

func TestRunHookTokens(t *testing.T) {
	type traced struct {
		dir     string
		of      change.ChangeName
		reading change.TokenReading
	}
	tests := []struct {
		name          string
		args          []string
		stat          func() (fs.FileInfo, error)
		stdin         io.Reader
		transcript    func(string) (change.Transcripts, error)
		gitDir        func() (string, error)
		offsets       change.LedgerRead
		refused       []change.Holding
		releaseErr    error
		moveErr       error
		head          func() (change.Branches, error)
		commonDir     func() (string, error)
		creation      func(string) (change.Creation, error)
		spending      change.Recording
		now           time.Time
		traceErr      error
		want          int
		wantStdout    string
		wantErr       error
		wantRead      []string
		wantSpent     []change.Tokens
		wantMoved     []change.Offsets
		wantOffsetsAt []string
		wantLedgerAt  [][]string
		wantSteps     []hookStep
		wantTraced    []traced
	}{
		{name: "when Run with hook task on a change named by a stop that names a transcript then returns 0 recording the tokens of its ended lines and moving the offset past them", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/home/agent/transcript.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n{\"message\":{\"usage\":{\"input_tokens\":10")}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git/worktrees/add-greeting", nil
		}, offsets: change.Absent{}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.Recorded{}, want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\",\"systemMessage\":\"Error: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\"}\n", wantRead: []string{"/home/agent/transcript.jsonl"}, wantSpent: []change.Tokens{{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}, wantMoved: []change.Offsets{{"/home/agent/transcript.jsonl": 132}}, wantOffsetsAt: []string{"/repo/.git/worktrees/add-greeting"}, wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}, {"/repo/.git", "add-greeting", "0000"}}, now: time.UnixMilli(1700000000000), wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep, spendStep, traceStep}, wantTraced: []traced{{dir: "/repo/.git", of: change.ChangeName{Branch: "add-greeting", ID: "0000"}, reading: change.TokenReading{Seen: 1700000000000, Uses: []change.Use{{Model: change.UnnamedModel{}, UsedBy: "agent", Tokens: change.Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}}, Found: []change.Found{{State: "Scoping", Seen: 1700000000000, Entered: change.EnteredAt(0)}}}}}},
		{name: "when Run with hook task whose tokens cannot be recorded in the telemetry then returns 0 as without the failure telling it in the report", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n")}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.Recorded{}, now: time.UnixMilli(1700000000000), want: 0, wantRead: []string{"/t.jsonl"}, wantOffsetsAt: []string{"/repo/.git"}, traceErr: errors.New("disk full"), wantStdout: "{\"code\":1,\"report\":\"cannot record the tokens of the stop in the telemetry, which changes nothing else: disk full\\nError: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\",\"systemMessage\":\"cannot record the tokens of the stop in the telemetry, which changes nothing else: disk full\\nError: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\"}\n", wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}, {"/repo/.git", "add-greeting", "0000"}}, wantSpent: []change.Tokens{{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}, wantMoved: []change.Offsets{{"/t.jsonl": 132}}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep, spendStep, traceStep}, wantTraced: []traced{{dir: "/repo/.git", of: change.ChangeName{Branch: "add-greeting", ID: "0000"}, reading: change.TokenReading{Seen: 1700000000000, Uses: []change.Use{{Model: change.UnnamedModel{}, UsedBy: "agent", Tokens: change.Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}}, Found: []change.Found{{State: "Scoping", Seen: 1700000000000, Entered: change.EnteredAt(0)}}}}}},
		{name: "when Run with hook task on a change by a stop that read no new tokens then returns 0 leaving the telemetry alone", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: []byte("{}\n")}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.Recorded{}, now: time.UnixMilli(1700000000000), want: 0, wantRead: []string{"/t.jsonl"}, wantOffsetsAt: []string{"/repo/.git"}, traceErr: errors.New("disk full"), wantStdout: "{\"code\":1,\"report\":\"Error: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\",\"systemMessage\":\"Error: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\"}\n", wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}, {"/repo/.git", "add-greeting", "0000"}}, wantSpent: []change.Tokens{{}}, wantMoved: []change.Offsets{{"/t.jsonl": 3}}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep, spendStep}},
		{name: "when Run with hook task on a branch another one replaces before the guard then returns 0 recording the tokens without the state found of the other change", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n")}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, head: func() func() (change.Branches, error) {
			branches := []string{"add-greeting", "add-farewell"}
			return func() (change.Branches, error) {
				current := branches[0]
				branches = branches[1:]
				return change.Branches{Current: current}, nil
			}
		}(), commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.Recorded{}, now: time.UnixMilli(1700000000000), want: 0, wantRead: []string{"/t.jsonl"}, wantOffsetsAt: []string{"/repo/.git"}, wantStdout: "{\"code\":1,\"report\":\"Error: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\",\"systemMessage\":\"Error: the scope of this change is not agreed; aoni guard task leaves Editing only\\n\"}\n", wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}, {"/repo/.git", "add-farewell", "0000"}}, wantSpent: []change.Tokens{{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}, wantMoved: []change.Offsets{{"/t.jsonl": 132}}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep, spendStep, traceStep}, wantTraced: []traced{{dir: "/repo/.git", of: change.ChangeName{Branch: "add-greeting", ID: "0000"}, reading: change.TokenReading{Seen: 1700000000000, Uses: []change.Use{{Model: change.UnnamedModel{}, UsedBy: "agent", Tokens: change.Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}}}}}},
		{name: "when Run with hook task on the default branch named by a stop that names a transcript then returns 0 moving the offset and recording no tokens", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: []byte("{}\n")}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Present{Content: []byte(`{"/other.jsonl":7}`)}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the default branch \\\"trunk\\\" holds no change; switch to the branch of a change\\n\",\"systemMessage\":\"Error: the default branch \\\"trunk\\\" holds no change; switch to the branch of a change\\n\"}\n", wantRead: []string{"/t.jsonl"}, wantMoved: []change.Offsets{{"/other.jsonl": 7, "/t.jsonl": 3}}, wantOffsetsAt: []string{"/repo/.git"}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep}},
		{name: "when Run with hook task on a detached HEAD named by a stop that names a transcript then returns 0 moving the offset and recording no tokens", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, head: func() (change.Branches, error) {
			return change.Branches{}, nil
		}, want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: a detached HEAD holds no change; switch to the branch of a change\\n\",\"systemMessage\":\"Error: a detached HEAD holds no change; switch to the branch of a change\\n\"}\n", wantRead: []string{"/t.jsonl"}, wantMoved: []change.Offsets{{"/t.jsonl": 0}}, wantOffsetsAt: []string{"/repo/.git"}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep}},
		{name: "when Run with hook task on a branch whose creation is lost named by a stop that names a transcript then returns 0 moving the offset and recording no tokens", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Lost{}, nil
		}, want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the reflog of the branch \\\"add-greeting\\\" does not hold its creation, so this change cannot be told from an earlier branch of its name: the reflog is disabled (core.logAllRefUpdates) or has expired\\n\",\"systemMessage\":\"Error: the reflog of the branch \\\"add-greeting\\\" does not hold its creation, so this change cannot be told from an earlier branch of its name: the reflog is disabled (core.logAllRefUpdates) or has expired\\n\"}\n", wantRead: []string{"/t.jsonl"}, wantMoved: []change.Offsets{{"/t.jsonl": 0}}, wantOffsetsAt: []string{"/repo/.git"}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep}},
		{name: "when Run with hook task with a terminal as stdin then returns 0 reading no input and running the guard", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {Mode: fs.ModeDevice | fs.ModeCharDevice}}.Stat("stdin")
		}, stdin: iotest.ErrReader(errors.New("a terminal is not read")), head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the default branch \\\"trunk\\\" holds no change; switch to the branch of a change\\n\",\"systemMessage\":\"Error: the default branch \\\"trunk\\\" holds no change; switch to the branch of a change\\n\"}\n"},
		{name: "when Run with hook task with input that is not JSON then returns 0 recording nothing and running the guard", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader("not JSON"), head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, want: 0, wantStdout: "{\"code\":1,\"report\":\"Error: the default branch \\\"trunk\\\" holds no change; switch to the branch of a change\\n\",\"systemMessage\":\"Error: the default branch \\\"trunk\\\" holds no change; switch to the branch of a change\\n\"}\n"},
		{name: "when Run with hook edit with input that names a transcript then returns 0 reading no transcript", args: []string{"hook", "edit"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, want: 0, wantStdout: "{\"code\":0,\"report\":\"\"}\n"},
		{name: "when Run with hook task whose stdin cannot be inspected then returns 0 showing the failure of aoni without the guard", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return nil, errors.New("bad file descriptor")
		}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot inspect stdin: bad file descriptor\\n\",\"systemMessage\":\"Error: cannot inspect stdin: bad file descriptor\\n\"}\n"},
		{name: "when Run with hook task whose stdin cannot be read then returns 0 showing the failure of aoni without the guard", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: iotest.ErrReader(errors.New("input/output error")), want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot read the input of the hook: input/output error\\n\",\"systemMessage\":\"Error: cannot read the input of the hook: input/output error\\n\"}\n"},
		{name: "when Run with hook task whose transcripts cannot be read then returns 0 showing the failure of aoni without the guard or a move", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(string) (change.Transcripts, error) {
			return nil, errors.New("cannot read the transcript \"/t/subagents/agent-1.jsonl\": is a directory")
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.Recorded{}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot read the transcript \\\"/t/subagents/agent-1.jsonl\\\": is a directory\\n\",\"systemMessage\":\"Error: cannot read the transcript \\\"/t/subagents/agent-1.jsonl\\\": is a directory\\n\"}\n", wantRead: []string{"/t.jsonl"}, wantOffsetsAt: []string{"/repo/.git"}, wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}}, wantSteps: []hookStep{holdStep, transcriptStep, releaseStep}},
		{name: "when Run with hook task whose git directory cannot be found then returns 0 showing the failure of aoni", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "", errors.New("exit status 128")
		}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot find the git directory of the working tree: exit status 128\\n\",\"systemMessage\":\"Error: cannot find the git directory of the working tree: exit status 128\\n\"}\n"},
		{name: "when Run with hook task whose offsets cannot be read then returns 0 showing the failure of aoni", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Unreadable{Err: errors.New("permission denied")}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot read the offsets of the transcripts: permission denied\\n\",\"systemMessage\":\"Error: cannot read the offsets of the transcripts: permission denied\\n\"}\n", wantRead: []string{"/t.jsonl"}, wantOffsetsAt: []string{"/repo/.git"}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, releaseStep}},
		{name: "when Run with hook task whose HEAD cannot be read with a transcript then returns 0 showing the failure of aoni without a move", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, head: func() (change.Branches, error) {
			return change.Branches{}, errors.New("exit status 128")
		}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot read HEAD from git: exit status 128\\n\",\"systemMessage\":\"Error: cannot read HEAD from git: exit status 128\\n\"}\n"},
		{name: "when Run with hook task whose common git directory cannot be found with a transcript then returns 0 showing the failure of aoni without a move", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "", errors.New("exit status 128")
		}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot find the git directory: exit status 128\\n\",\"systemMessage\":\"Error: cannot find the git directory: exit status 128\\n\"}\n"},
		{name: "when Run with hook task whose branch creation cannot be read with a transcript then returns 0 showing the failure of aoni without a move", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return nil, errors.New("exit status 128")
		}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot read the creation of the branch from its reflog: exit status 128\\n\",\"systemMessage\":\"Error: cannot read the creation of the branch from its reflog: exit status 128\\n\"}\n"},
		{name: "when Run with hook task whose tokens another stop recorded first then returns 0 showing the failure of aoni after moving the offset", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.Preempted{}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: another stop recorded its tokens in the place of the tokens of the transcript \\\"/t.jsonl\\\"\\n\",\"systemMessage\":\"Error: another stop recorded its tokens in the place of the tokens of the transcript \\\"/t.jsonl\\\"\\n\"}\n", wantRead: []string{"/t.jsonl"}, wantSpent: []change.Tokens{{}}, wantMoved: []change.Offsets{{"/t.jsonl": 0}}, wantOffsetsAt: []string{"/repo/.git"}, wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep, spendStep}},
		{name: "when Run with hook task whose tokens cannot be recorded then returns 0 showing the failure of aoni after moving the offset", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.RecordFailed{Err: errors.New("no space left on device")}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot record the tokens of the transcript \\\"/t.jsonl\\\": no space left on device\\n\",\"systemMessage\":\"Error: cannot record the tokens of the transcript \\\"/t.jsonl\\\": no space left on device\\n\"}\n", wantRead: []string{"/t.jsonl"}, wantSpent: []change.Tokens{{}}, wantMoved: []change.Offsets{{"/t.jsonl": 0}}, wantOffsetsAt: []string{"/repo/.git"}, wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep, spendStep}},
		{name: "when Run with hook task whose offset cannot be moved then returns 0 showing the failure of aoni without the guard", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, moveErr: errors.New("read-only file system"), head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot keep where the stop finished reading the transcript \\\"/t.jsonl\\\": read-only file system\\n\",\"systemMessage\":\"Error: cannot keep where the stop finished reading the transcript \\\"/t.jsonl\\\": read-only file system\\n\"}\n", wantRead: []string{"/t.jsonl"}, wantMoved: []change.Offsets{{"/t.jsonl": 0}}, wantOffsetsAt: []string{"/repo/.git"}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep}},
		{name: "when Run with hook task on a change whose offset cannot be moved then returns 0 showing the failure of aoni recording no tokens", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n")}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, moveErr: errors.New("read-only file system"), head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.Recorded{}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot keep where the stop finished reading the transcript \\\"/t.jsonl\\\": read-only file system\\n\",\"systemMessage\":\"Error: cannot keep where the stop finished reading the transcript \\\"/t.jsonl\\\": read-only file system\\n\"}\n", wantRead: []string{"/t.jsonl"}, wantMoved: []change.Offsets{{"/t.jsonl": 132}}, wantOffsetsAt: []string{"/repo/.git"}, wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep}},
		{name: "when Run with hook task whose offsets cannot be held then returns 0 showing the failure of aoni reading and recording nothing", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, refused: []change.Holding{change.Unheld{Err: errors.New("no locks available")}}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.Recorded{}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot hold the offsets of the transcripts: no locks available\\n\",\"systemMessage\":\"Error: cannot hold the offsets of the transcripts: no locks available\\n\"}\n", wantOffsetsAt: []string{"/repo/.git"}, wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}}, wantSteps: []hookStep{holdStep}},
		{name: "when Run with hook task whose offsets are not held then returns 0 showing the failure of aoni reading and recording nothing", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, refused: []change.Holding{nil}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.Recorded{}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: the offsets of the transcripts were not held: \\u003cnil\\u003e\\n\",\"systemMessage\":\"Error: the offsets of the transcripts were not held: \\u003cnil\\u003e\\n\"}\n", wantOffsetsAt: []string{"/repo/.git"}, wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}}, wantSteps: []hookStep{holdStep}},
		{name: "when Run with hook task whose offsets cannot be released then returns 0 showing the failure of aoni recording no tokens", args: []string{"hook", "task"}, stat: func() (fs.FileInfo, error) {
			return fstest.MapFS{"stdin": {}}.Stat("stdin")
		}, stdin: strings.NewReader(`{"transcript_path":"/t.jsonl"}`), transcript: func(path string) (change.Transcripts, error) {
			return change.Transcripts{path: nil}, nil
		}, gitDir: func() (string, error) {
			return "/repo/.git", nil
		}, offsets: change.Absent{}, releaseErr: errors.New("bad file descriptor"), head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000"}, nil
		}, spending: change.Recorded{}, want: 0, wantStdout: "{\"code\":2,\"report\":\"Error: cannot release the offsets of the transcripts: bad file descriptor\\n\",\"systemMessage\":\"Error: cannot release the offsets of the transcripts: bad file descriptor\\n\"}\n", wantRead: []string{"/t.jsonl"}, wantMoved: []change.Offsets{{"/t.jsonl": 0}}, wantOffsetsAt: []string{"/repo/.git"}, wantLedgerAt: [][]string{{"/repo/.git", "add-greeting", "0000"}}, wantSteps: []hookStep{holdStep, transcriptStep, readStep, moveStep, releaseStep}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var read, offsetsAt []string
			var steps []hookStep
			var ledgerAt [][]string
			var spent []change.Tokens
			var moved []change.Offsets
			var told []traced
			readTranscript := func(path string) (change.Transcripts, error) {
				steps = append(steps, transcriptStep)
				read = append(read, path)
				return tt.transcript(path)
			}
			openOffsets := func(dir string) ledger.Offsets {
				offsetsAt = append(offsetsAt, dir)
				return ledger.Offsets{
					Hold: func() change.Holding {
						steps = append(steps, holdStep)
						for _, holding := range tt.refused {
							return holding
						}
						return change.Held{Release: func() error {
							steps = append(steps, releaseStep)
							return tt.releaseErr
						}}
					},
					Read: func() change.LedgerRead {
						steps = append(steps, readStep)
						return tt.offsets
					},
					Move: func(offsets change.Offsets) error {
						steps = append(steps, moveStep)
						moved = append(moved, offsets)
						return tt.moveErr
					},
				}
			}
			open := func(dir string, branch string, created change.Known) ledger.Ledger {
				ledgerAt = append(ledgerAt, []string{dir, branch, created.Entry})
				return ledger.Ledger{
					Name: created.Entry,
					Spend: func(tokens change.Tokens) change.Recording {
						steps = append(steps, spendStep)
						spent = append(spent, tokens)
						return tt.spending
					},
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return change.Absent{}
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
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
				}
			}
			recordOnce := func(dir string, of change.ChangeName, seen change.Seen) (change.Telling, error) {
				switch s := seen.(type) {
				case change.TokenReading:
					steps = append(steps, traceStep)
					told = append(told, traced{dir: dir, of: of, reading: s})
					return change.News{}, tt.traceErr
				case change.Found, change.AttemptsSeen, change.ChangeMerge, change.ProcessVersion:
				}
				return change.AlreadyTold{}, nil
			}
			now := func() time.Time {
				return tt.now
			}
			var stdout, stderr bytes.Buffer

			topLevel := func() (string, error) {
				return tt.name, nil
			}
			readProcess := func(string) change.ProcessFiles {
				return change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}
			}

			got, err := Run(tt.args, tt.head, tt.commonDir, tt.creation, topLevel, nil, nil, nil, nil, nil, readProcess, open, nil, nil, nil, nil, nil, nil, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, recordOnce, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, now, nil, nil, nil, tt.gitDir, readTranscript, openOffsets, tt.stat, tt.stdin, &stdout, &stderr)

			if got != tt.want || stdout.String() != tt.wantStdout || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || !reflect.DeepEqual(read, tt.wantRead) || !reflect.DeepEqual(spent, tt.wantSpent) || !reflect.DeepEqual(moved, tt.wantMoved) || !reflect.DeepEqual(offsetsAt, tt.wantOffsetsAt) || !reflect.DeepEqual(ledgerAt, tt.wantLedgerAt) || !reflect.DeepEqual(steps, tt.wantSteps) || !reflect.DeepEqual(told, tt.wantTraced) {
				t.Errorf("got %d, %q, %v, read %v, spent %v, moved %v, offsets at %v, ledger at %v, steps %v, traced %+v, want %d, %q, %v, read %v, spent %v, moved %v, offsets at %v, ledger at %v, steps %v, traced %+v", got, stdout.String(), err, read, spent, moved, offsetsAt, ledgerAt, steps, told, tt.want, tt.wantStdout, tt.wantErr, tt.wantRead, tt.wantSpent, tt.wantMoved, tt.wantOffsetsAt, tt.wantLedgerAt, tt.wantSteps, tt.wantTraced)
			}
		})
	}
}
