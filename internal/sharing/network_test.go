//go:build medium

package sharing_test

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/sharing"
)

func TestSendWithoutAnswer(t *testing.T) {
	tests := []struct {
		name     string
		arrange  *exec.Cmd
		remote   string
		since    change.Instant
		recorded []change.Event
		limit    time.Duration
		wantErr  string
		running  *exec.Cmd
		want     string
	}{
		{name: "when Send with a remote that does not answer then returns an error at the limit leaving no process behind", arrange: exec.Command("sh", "-c", `git init -q && git remote add origin ssh://remote.invalid/r.git && printf '#!/bin/sh\ntrap "" TERM\nps -o pgid= $$ | tr -d " " > group\nsleep 60 &\nsleep 60\n' > slow && chmod +x slow && git config core.sshCommand ./slow`), remote: "origin", recorded: []change.Event{{ID: "A", What: change.CheckRun{End: change.ShellExited{}}}}, limit: 2 * time.Second, wantErr: "no answer within 2s", running: exec.Command("sh", "-c", `group=$(cat group) && ps -eo pgid=,stat=,args= | awk -v group="$group" '$1 == group && $2 !~ /^Z/'`), want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			ctx, stop := sharing.Within(tt.limit)
			defer stop()
			start := time.Now()
			delivering := sharing.Send(ctx, dir, tt.remote, tt.since, start, func(change.Whose) ([]change.Event, error) { return tt.recorded, nil })
			took := time.Since(start)
			running, runErr := tt.running.CombinedOutput()
			if runErr != nil || !strings.Contains(fmt.Sprint(delivering), tt.wantErr) || took > tt.limit || string(running) != tt.want {
				t.Errorf("got %v after %s leaving %q, %v, want %s within %s leaving %q", delivering, took, running, runErr, tt.wantErr, tt.limit, tt.want)
			}
		})
	}
}
