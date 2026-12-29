//go:build medium

package check

import (
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"time"

	"github.com/toms74209200/aoni/internal/change"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		content  string
		dir      string
		command  change.Command
		wantCode int
		want     string
		wantErr  bool
		wantTook time.Duration
	}{
		{name: "when Run with a command that succeeds then returns code zero and its output", file: "a.txt", content: "a\n", dir: "", command: "printf 'ok\\n'", wantCode: 0, want: "ok\n", wantErr: false},
		{name: "when Run with a command that fails then returns its exit code and its output with no error", file: "a.txt", content: "a\n", dir: "", command: "printf 'partial\\n'; exit 3", wantCode: 3, want: "partial\n", wantErr: false},
		{name: "when Run with a command that writes to both streams then returns the output of both", file: "a.txt", content: "a\n", dir: "", command: "printf 'out\\n'; printf 'err\\n' >&2", wantCode: 0, want: "out\nerr\n", wantErr: false},
		{name: "when Run with a command reading a relative path then returns the content of the file in the root", file: "a.txt", content: "content of a\n", dir: "", command: "cat a.txt", wantCode: 0, want: "content of a\n", wantErr: false},
		{name: "when Run with a shell pipeline then returns the output of the whole pipeline", file: "a.txt", content: "b\na\n", dir: "", command: "sort a.txt | head -n 1", wantCode: 0, want: "a\n", wantErr: false},
		{name: "when Run with a root that does not exist then returns an error", file: "a.txt", content: "a\n", dir: "missing", command: "true", wantCode: 0, want: "", wantErr: true},
		{name: "when Run with a command that sleeps then returns at least the time it slept", file: "a.txt", content: "a\n", dir: "", command: "sleep 1", wantCode: 0, want: "", wantErr: false, wantTook: time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, tt.file), []byte(tt.content), os.ModePerm); err != nil {
				t.Fatal(err)
			}

			got, err := Run(filepath.Join(root, tt.dir), tt.command)

			if (err != nil) != tt.wantErr {
				t.Errorf("Run() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got.Code != tt.wantCode {
				t.Errorf("Run() code = %d, want %d", got.Code, tt.wantCode)
			}
			if got.Took < tt.wantTook {
				t.Errorf("Run() took = %v, want at least %v", got.Took, tt.wantTook)
			}
			if string(got.Output) != tt.want {
				t.Errorf("Run() output = %q, want %q", got.Output, tt.want)
			}
		})
	}
}

func TestRunSignal(t *testing.T) {
	tests := []struct {
		name    string
		command change.Command
		want    syscall.WaitStatus
	}{
		{name: "when Run with a command that kills its shell then returns the signal with no exit code", command: "kill -9 $$", want: 9},
		{name: "when Run with a command that fails then returns its exit code with no signal", command: "exit 3", want: 3 << 8},
		{name: "when Run with a command that succeeds then returns the exit code zero with no signal", command: "true", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Run(t.TempDir(), tt.command)

			want := change.ParseExited(tt.want, got.Output, got.Started, got.Took)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, %v, want %+v, <nil>", got, err, want)
			}
		})
	}
}

func TestRunStarted(t *testing.T) {
	tests := []struct {
		name    string
		command change.Command
	}{
		{name: "when Run with a command that succeeds then returns the time it started", command: "sleep 0.1"},
		{name: "when Run with a command that fails then returns the time it started", command: "sleep 0.1; exit 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := time.Now()

			got, err := Run(t.TempDir(), tt.command)

			after := time.Now()
			if err != nil || got.Started.Before(before) || got.Started.Add(got.Took).After(after) {
				t.Errorf("got started %v, took %v, %v, want within %v and %v, <nil>", got.Started, got.Took, err, before, after)
			}
		})
	}
}
