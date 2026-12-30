//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"syscall"
	"testing"
)

func TestParseGitExit(t *testing.T) {
	tests := []struct {
		name    string
		command string
		status  syscall.WaitStatus
		printed string
		told    string
		stopped error
		want    GitRun
	}{
		{name: "when ParseGitExit with an exit of 0 then returns that it went well with what it printed", command: "push", printed: "x\n", told: "To origin\n", want: GitSucceeded{Printed: "x\n"}},
		{name: "when ParseGitExit with an exit of its own then returns its code with what it printed and told", command: "push", status: 1 << 8, printed: "!\tx\n", told: "error: refused\n", want: GitExited{Command: "push", Code: 1, Printed: "!\tx\n", Told: "error: refused"}},
		{name: "when ParseGitExit with a signal after the time ran out then returns that it is unfinished telling both", command: "push", status: 15, stopped: errors.New("no answer within 10s"), want: GitUnfinished{Err: errors.New("git push: no answer within 10s\nsignal: terminated: ")}},
		{name: "when ParseGitExit with a signal of another then returns that it is unfinished", command: "fetch", status: 9, told: "remote: Counting\n", want: GitUnfinished{Err: errors.New("git fetch: signal: killed: remote: Counting")}},
		{name: "when ParseGitExit with an exit after the time ran out then returns that it is unfinished", command: "fetch", status: 128 << 8, told: "fatal: the remote hung up\n", stopped: errors.New("no answer within 10s"), want: GitUnfinished{Err: errors.New("git fetch: no answer within 10s: fatal: the remote hung up")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseGitExit(tt.command, tt.status, tt.printed, tt.told, tt.stopped)
			if fmt.Sprintln(reflect.TypeOf(got), got) != fmt.Sprintln(reflect.TypeOf(tt.want), tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestOutput(t *testing.T) {
	tests := []struct {
		name    string
		run     GitRun
		want    string
		wantErr string
	}{
		{name: "when Output with a run that went well then returns what it printed", run: GitSucceeded{Printed: "x\n"}, want: "x\n", wantErr: "<nil>"},
		{name: "when Output with a run that exited then returns the error with its code and what it told alone", run: GitExited{Command: "fetch", Code: 128, Printed: "x\n", Told: "fatal: no such remote"}, wantErr: "git fetch: exit status 128: fatal: no such remote"},
		{name: "when Output with a run that is unfinished then returns why", run: GitUnfinished{Err: errors.New("no git")}, wantErr: "no git"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := tt.run.Output(); got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %q, %v, want %q, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
