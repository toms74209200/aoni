//go:build medium

package sharing_test

import (
	"fmt"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/sharing"
)

func TestReceive(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		again   *exec.Cmd
		remote  string
		want    string
		show    *exec.Cmd
		shown   string
	}{
		{name: "when Receive with refs gone from the remote and refs that went on then returns none untaken holding all", arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git && git config fetch.prune true && cd r.git && export GIT_AUTHOR_NAME=aoni GIT_AUTHOR_EMAIL= GIT_COMMITTER_NAME=aoni GIT_COMMITTER_EMAIL= && empty=$(git mktree < /dev/null) && git update-ref refs/aoni/telemetry/2026-12/a "$(git commit-tree -m a1 "$empty")" && git update-ref refs/aoni/telemetry/2026-12/b "$(git commit-tree -m b1 "$empty")"`), again: exec.Command("sh", "-c", `cd r.git && export GIT_AUTHOR_NAME=aoni GIT_AUTHOR_EMAIL= GIT_COMMITTER_NAME=aoni GIT_COMMITTER_EMAIL= && git update-ref -d refs/aoni/telemetry/2026-12/a && git update-ref refs/aoni/telemetry/2026-12/b "$(git commit-tree -m b2 -p refs/aoni/telemetry/2026-12/b "$(git mktree < /dev/null)")"`), remote: "origin", want: "change.AllTaken", show: exec.Command("git", "for-each-ref", "--format=%(refname) %(contents:subject)", "refs/aoni/telemetry"), shown: "refs/aoni/telemetry/2026-12/a a1\nrefs/aoni/telemetry/2026-12/b b2\n"},
		{name: "when Receive with refs written anew on the remote then returns them untaken holding what it held with the others taken", arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git && cd r.git && export GIT_AUTHOR_NAME=aoni GIT_AUTHOR_EMAIL= GIT_COMMITTER_NAME=aoni GIT_COMMITTER_EMAIL= && empty=$(git mktree < /dev/null) && for ref in a b c; do git update-ref refs/aoni/telemetry/2026-12/$ref "$(git commit-tree -m ${ref}1 "$empty")"; done`), again: exec.Command("sh", "-c", `cd r.git && export GIT_AUTHOR_NAME=aoni GIT_AUTHOR_EMAIL= GIT_COMMITTER_NAME=aoni GIT_COMMITTER_EMAIL= && empty=$(git mktree < /dev/null) && git update-ref refs/aoni/telemetry/2026-12/a "$(git commit-tree -m a2 "$empty")" && git update-ref refs/aoni/telemetry/2026-12/b "$(git hash-object -w --stdin < /dev/null)" && git update-ref refs/aoni/telemetry/2026-12/c "$(git commit-tree -m c2 -p refs/aoni/telemetry/2026-12/c "$empty")" && git update-ref refs/aoni/telemetry/2026-12/d "$(git commit-tree -m d1 "$empty")"`), remote: "origin", want: "change.SomeUntaken {[refs/aoni/telemetry/2026-12/a refs/aoni/telemetry/2026-12/b]}", show: exec.Command("git", "for-each-ref", "--format=%(refname) %(contents:subject)", "refs/aoni/telemetry"), shown: "refs/aoni/telemetry/2026-12/a a1\nrefs/aoni/telemetry/2026-12/b b1\nrefs/aoni/telemetry/2026-12/c c2\nrefs/aoni/telemetry/2026-12/d d1\n"},
		{name: "when Receive with a ref where the clone holds a directory of refs then returns it untaken with the others taken", arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git && cd r.git && export GIT_AUTHOR_NAME=aoni GIT_AUTHOR_EMAIL= GIT_COMMITTER_NAME=aoni GIT_COMMITTER_EMAIL= && git update-ref refs/aoni/telemetry/2026-12/a "$(git commit-tree -m a1 "$(git mktree < /dev/null)")"`), again: exec.Command("sh", "-c", `cd r.git && a=$(git rev-parse refs/aoni/telemetry/2026-12/a) && git update-ref -d refs/aoni/telemetry/2026-12/a && git update-ref refs/aoni/telemetry/2026-12 "$a" && git update-ref refs/aoni/telemetry/2027-01/b "$a"`), remote: "origin", want: "change.SomeUntaken {[refs/aoni/telemetry/2026-12]}", show: exec.Command("git", "for-each-ref", "--format=%(refname) %(contents:subject)", "refs/aoni/telemetry"), shown: "refs/aoni/telemetry/2026-12/a a1\nrefs/aoni/telemetry/2027-01/b a1\n"},
		{name: "when Receive with a remote that cannot be reached then returns the error holding what it held", arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git && cd r.git && export GIT_AUTHOR_NAME=aoni GIT_AUTHOR_EMAIL= GIT_COMMITTER_NAME=aoni GIT_COMMITTER_EMAIL= && git update-ref refs/aoni/telemetry/2026-12/a "$(git commit-tree -m a1 "$(git mktree < /dev/null)")"`), again: exec.Command("mv", "r.git", "gone.git"), remote: "origin", want: "change.TakingFailed {git fetch: exit status 128: fatal: 'r.git' does not appear to be a git repository", show: exec.Command("git", "for-each-ref", "--format=%(refname) %(contents:subject)", "refs/aoni/telemetry"), shown: "refs/aoni/telemetry/2026-12/a a1\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			if first := sharing.Receive(t.Context(), dir, tt.remote); first != change.Taking(change.AllTaken{}) {
				t.Fatal(first)
			}
			if out, err := tt.again.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got := sharing.Receive(t.Context(), dir, tt.remote)

			shown, showErr := tt.show.CombinedOutput()
			if !strings.HasPrefix(fmt.Sprint(reflect.TypeOf(got), got), tt.want) || showErr != nil || string(shown) != tt.shown {
				t.Errorf("got %T %v, showing %q, %v, want %s, showing %q", got, got, shown, showErr, tt.want, tt.shown)
			}
		})
	}
}

func TestReceiveWithoutGit(t *testing.T) {
	tests := []struct {
		name     string
		variable string
		value    string
		remote   string
		want     string
	}{
		{name: "when Receive with no git to run then returns the error telling so", variable: "PATH", value: "/nowhere", remote: "origin", want: `change.TakingFailed {git fetch: exec: "git": executable file not found in $PATH: }`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.variable, tt.value)

			got := sharing.Receive(t.Context(), t.TempDir(), tt.remote)

			if told := fmt.Sprint(reflect.TypeOf(got), got); told != tt.want {
				t.Errorf("got %s, want %s", told, tt.want)
			}
		})
	}
}
