//go:build small

package change

import (
	"syscall"
	"testing"
	"testing/quick"
	"time"
)

func TestParseCheckRun(t *testing.T) {
	tests := []struct {
		name   string
		exited Exited
		want   ShellEnd
	}{
		{name: "when ParseCheckRun with a shell that exited 0 then returns the exit 0", exited: Exited{end: ShellExited{Code: 0}}, want: ShellExited{Code: 0}},
		{name: "when ParseCheckRun with a shell that exited 127 then returns the exit 127", exited: Exited{Code: 127, end: ShellExited{Code: 127}}, want: ShellExited{Code: 127}},
		{name: "when ParseCheckRun with a shell killed by a signal then returns the signal", exited: Exited{Code: -1, end: ShellKilled{Signal: syscall.SIGKILL}}, want: ShellKilled{Signal: syscall.SIGKILL}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(of ChangeName, check string, transition Transition, started int64, took time.Duration) bool {
				tt.exited.Started, tt.exited.Took = time.UnixMilli(started), took
				got := ParseCheckRun(of, check, transition, tt.exited)
				return got == CheckRun{Change: of, Started: time.UnixMilli(started), Check: check, Transition: transition, End: tt.want, Took: took}
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
