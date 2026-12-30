//go:build medium

package sharing_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/sharing"
)

func TestSendWithAnother(t *testing.T) {
	tests := []struct {
		name     string
		arrange  *exec.Cmd
		remote   string
		recorded []change.Event
		since    change.Instant
		lock     string
		cause    error
		wantErr  string
	}{
		{name: "when Send with another that holds the sending until the time ran out then returns why without a commit made", arrange: exec.Command("sh", "-c", `git init -q && git remote add origin r.git && mkdir aoni`), remote: "origin", recorded: []change.Event{{ID: "A", What: change.CheckRun{End: change.ShellExited{}}}}, lock: "aoni/send.lock", cause: context.DeadlineExceeded, wantErr: "send.lock: context deadline exceeded"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			other, err := os.OpenFile(tt.lock, os.O_CREATE|os.O_RDWR, os.ModePerm)
			if err != nil {
				t.Fatal(err)
			}
			if err := syscall.Flock(int(other.Fd()), syscall.LOCK_EX); err != nil {
				t.Fatal(err)
			}
			ctx, stop := context.WithCancelCause(t.Context())
			stop(tt.cause)
			delivering := sharing.Send(ctx, dir, tt.remote, tt.since, time.Now(), func(change.Whose) ([]change.Event, error) { return tt.recorded, nil })
			if !strings.Contains(fmt.Sprint(delivering), tt.wantErr) {
				t.Errorf("got %v, want %s", delivering, tt.wantErr)
			}
			if err := other.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
