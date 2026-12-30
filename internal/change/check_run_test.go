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
		check  string
		exited Exited
		scale  Instant
		want   ShellEnd
	}{
		{name: "when ParseCheckRun with a shell that exited 0 then returns the exit 0", check: "lint", exited: Exited{Code: 0, end: ShellExited{Code: 0}}, scale: 1000, want: ShellExited{Code: 0}},
		{name: "when ParseCheckRun with a shell that exited 127 then returns the exit 127", check: "unité", exited: Exited{Code: 127, end: ShellExited{Code: 127}}, scale: 1000, want: ShellExited{Code: 127}},
		{name: "when ParseCheckRun with a shell killed by a signal then returns the signal", exited: Exited{Code: -1, end: ShellKilled{Signal: syscall.SIGKILL}}, scale: 1000, want: ShellKilled{Signal: syscall.SIGKILL}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(transition Transition, seconds uint32, took time.Duration) bool {
				started := Instant(seconds) * tt.scale
				tt.exited.Started, tt.exited.Took = time.UnixMilli(int64(started)), took
				got, err := ParseCheckRun(tt.check, transition, tt.exited)
				return err == nil && got == CheckRun{Started: started, Check: tt.check, Transition: transition, End: tt.want, DurationMS: took.Milliseconds()}
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseCheckRunRefused(t *testing.T) {
	tests := []struct {
		name       string
		check      string
		transition Transition
		exited     Exited
		wantErr    string
	}{
		{name: "when ParseCheckRun with a name that is no UTF-8 then returns an error", check: "l\xffnt", transition: "edit", exited: Exited{Started: time.UnixMilli(0)}, wantErr: "the name of the check is no UTF-8, which a record is written in"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := ParseCheckRun(tt.check, tt.transition, tt.exited); got != (CheckRun{}) || err == nil || err.Error() != tt.wantErr {
				t.Errorf("got %+v, %v, want nothing and %s", got, err, tt.wantErr)
			}
		})
	}
}
