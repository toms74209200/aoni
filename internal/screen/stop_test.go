//go:build medium

package screen

import (
	"os/exec"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestStop(t *testing.T) {
	tests := []struct {
		name     string
		child    *exec.Cmd
		wantWait string
	}{
		{name: "when Stop with a running sleep then returns no error and the sleep ends by SIGTERM", child: exec.Command("sleep", "60"), wantWait: "signal: terminated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.child.Start(); err != nil {
				t.Fatal(err)
			}

			err := Stop(change.Pid(tt.child.Process.Pid))

			waitErr := tt.child.Wait()
			if err != nil {
				t.Errorf("Stop() error = %v", err)
			}
			if waitErr == nil || waitErr.Error() != tt.wantWait {
				t.Errorf("Stop() ended the child with %v, want %v", waitErr, tt.wantWait)
			}
		})
	}
}
