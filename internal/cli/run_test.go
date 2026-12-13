//go:build small

package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		head       func() (change.Branches, error)
		commonDir  func() (string, error)
		readFile   func(string) ([]byte, error)
		stdin      string
		recordErr  error
		want       int
		wantStdout string
		wantErr    error
		wantLedger map[string]change.Decisions
	}{
		{name: "when Run with next on a change branch with no decisions in the ledger then returns 0 with the state Scoping as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: []string{"trunk"}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, readFile: func(path string) ([]byte, error) {
			return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
		}, want: 0, wantStdout: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next on a change branch with its decisions in the ledger then returns 0 with the state Editing as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: []string{"trunk"}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, readFile: func(path string) ([]byte, error) {
			return map[string][]byte{"/repo/.git/aoni/changes/add/greeting/decisions.json": []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}[path], nil
		}, want: 0, wantStdout: "{\"state\":\"Editing\"}\n"},
		{name: "when Run with next on a change branch whose ledger cannot be read then returns 2 with the read error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, readFile: func(path string) ([]byte, error) {
			return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrPermission}
		}, want: 2, wantErr: errors.New("cannot read the ledger: open /repo/.git/aoni/changes/add-greeting/decisions.json: permission denied")},
		{name: "when Run with next on a change branch whose git directory cannot be found then returns 2 with git's error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "", errors.New("exit status 128")
		}, want: 2, wantErr: errors.New("cannot find the git directory: exit status 128")},
		{name: "when Run with agree on a change branch in Scoping with the decisions then returns 0 recording them for the branch", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: []string{"trunk"}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, readFile: func(path string) ([]byte, error) {
			return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, want: 0, wantLedger: map[string]change.Decisions{"/repo/.git/aoni/changes/add/greeting/decisions.json": {Scope: "s", DoneWhen: []string{"d"}, Approach: "a", CommitPlan: []string{"c"}}}},
		{name: "when Run with agree on a change branch in Scoping with invalid decisions then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, readFile: func(path string) ([]byte, error) {
			return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
		}, stdin: `{"scope": "s"}`, want: 1, wantErr: errors.New("the decisions lack \"approach\"")},
		{name: "when Run with agree on a change branch in Editing then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, readFile: func(string) ([]byte, error) {
			return []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`), nil
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, want: 1, wantErr: errors.New("the scope of this change is already agreed; aoni agree leaves Scoping only")},
		{name: "when Run with agree on a change branch whose ledger cannot be written then returns 2 with the write error", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, readFile: func(path string) ([]byte, error) {
			return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, recordErr: fs.ErrPermission, want: 2, wantErr: errors.New("cannot record the decisions: permission denied")},
		{name: "when Run with agree on the default branch then returns 1 naming the default branch", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: []string{"trunk"}}, nil
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, want: 1, wantErr: errors.New("the default branch \"trunk\" holds no change; switch to the branch of a change")},
		{name: "when Run with next on the default branch then returns 1 naming the default branch", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: []string{"trunk"}}, nil
		}, want: 1, wantErr: errors.New("the default branch \"trunk\" holds no change; switch to the branch of a change")},
		{name: "when Run with next on a detached HEAD then returns 1 naming the detached HEAD", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{RemoteHeads: []string{"trunk"}}, nil
		}, want: 1, wantErr: errors.New("a detached HEAD holds no change; switch to the branch of a change")},
		{name: "when Run with next outside a repository then returns 2 with git's error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{}, errors.New("exit status 128")
		}, want: 2, wantErr: errors.New("cannot read HEAD from git: exit status 128")},
		{name: "when Run with no command then returns 2 with the usage", args: []string{}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree")},
		{name: "when Run with an unknown command then returns 2 with the usage", args: []string{"status"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree")},
		{name: "when Run with next followed by more arguments then returns 2 with the usage", args: []string{"next", "now"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree")},
		{name: "when Run with an undefined flag then returns 2 with the flag's error", args: []string{"-x", "next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("flag provided but not defined: -x")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			ledger := map[string]change.Decisions{}
			record := func(path string, decisions change.Decisions) error {
				if tt.recordErr == nil {
					ledger[path] = decisions
				}
				return tt.recordErr
			}

			got, err := Run(tt.args, tt.head, tt.commonDir, tt.readFile, record, strings.NewReader(tt.stdin), &stdout)

			if got != tt.want || stdout.String() != tt.wantStdout || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || fmt.Sprint(ledger) != fmt.Sprint(tt.wantLedger) {
				t.Errorf("got %d, %q, %v, %v, want %d, %q, %v, %v", got, stdout.String(), err, ledger, tt.want, tt.wantStdout, tt.wantErr, tt.wantLedger)
			}
		})
	}
}

func TestRunWithFailingStdio(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		head      func() (change.Branches, error)
		commonDir func() (string, error)
		readFile  func(string) ([]byte, error)
		stdin     io.Reader
		stdout    io.Writer
		want      int
		wantErr   error
	}{
		{name: "when Run with next on a change branch and an invalid stdout then returns 2 with the write error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, readFile: func(path string) ([]byte, error) {
			return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
		}, stdin: strings.NewReader(""), stdout: (*os.File)(nil), want: 2, wantErr: errors.New("cannot write the state: invalid argument")},
		{name: "when Run with agree on a change branch and an invalid stdin then returns 2 with the read error", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, readFile: func(path string) ([]byte, error) {
			return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
		}, stdin: (*os.File)(nil), stdout: io.Discard, want: 2, wantErr: errors.New("cannot read the decisions: invalid argument")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Run(tt.args, tt.head, tt.commonDir, tt.readFile, func(string, change.Decisions) error {
				return nil
			}, tt.stdin, tt.stdout)

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %d, %v, want %d, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
