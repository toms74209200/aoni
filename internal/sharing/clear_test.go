//go:build medium

package sharing_test

import (
	"fmt"
	"os/exec"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/sharing"
)

func TestClear(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		remotes []string
		want    string
		show    *exec.Cmd
		shown   string
	}{
		{name: "when Clear with refs gone from the remote then returns those the archive lacks a line of and deletes the others", arrange: exec.Command("sh", "-c", `git init -q && export GIT_AUTHOR_NAME=x GIT_AUTHOR_EMAIL=x GIT_COMMITTER_NAME=x GIT_COMMITTER_EMAIL=x && for ref in archive-n:'a\nb\n' a:'b\na' b:'a\nc\n' c:'a\n'; do git update-ref refs/aoni/telemetry/2026-10/${ref%%:*} "$(git commit-tree -m x "$(printf '100644 blob %s\tx.jsonl\n' "$(printf "${ref#*:}" | git hash-object -w --stdin)" | git mktree)")"; done && for name in archive-n c; do git update-ref refs/aoni/remotes/origin/2026-10/$name refs/aoni/telemetry/2026-10/$name; done`), remotes: []string{"origin"}, want: "change.Cleared {[refs/aoni/telemetry/2026-10/b]}", show: exec.Command("git", "for-each-ref", "--format=%(refname)", "refs/aoni/telemetry"), shown: "refs/aoni/telemetry/2026-10/archive-n\nrefs/aoni/telemetry/2026-10/b\nrefs/aoni/telemetry/2026-10/c\n"},
		{name: "when Clear with a directory outside a repository then returns the error of git", arrange: exec.Command("true"), want: "change.ClearingFailed {exit status 128}", show: exec.Command("true")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got := sharing.Clear(t.Context(), dir, tt.remotes)

			shown, showErr := tt.show.CombinedOutput()
			if fmt.Sprint(reflect.TypeOf(got), got) != tt.want || showErr != nil || string(shown) != tt.shown {
				t.Errorf("got %T %v, showing %q, %v, want %s, showing %q", got, got, shown, showErr, tt.want, tt.shown)
			}
		})
	}
}
