//go:build medium

package sharing_test

import (
	"fmt"
	"os/exec"
	"slices"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/sharing"
)

func TestReceived(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		want    []string
	}{
		{name: "when Received with no ref of telemetry then returns nothing", arrange: exec.Command("sh", "-c", `git init -q`), want: []string{}},
		{name: "when Received with refs at a commit and at a file then returns the records of every file of the last commit with what is left out", arrange: exec.Command("sh", "-c", `git init -q && export GIT_AUTHOR_NAME=aoni GIT_AUTHOR_EMAIL= GIT_COMMITTER_NAME=aoni GIT_COMMITTER_EMAIL= && mkdir 29 30 && printf '{"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"t"}}\n' > 29/0001.jsonl && git add . && first=$(git commit-tree -m x "$(git write-tree)") && printf '{"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":"B","type":"t"}}\nx\n' > 30/0001.jsonl && git add . && git update-ref refs/aoni/telemetry/2026-12/a "$(git commit-tree -m x -p "$first" "$(git write-tree)")" && git update-ref refs/aoni/telemetry/2026-12/b "$(git hash-object -w 29/0001.jsonl)"`), want: []string{
			"refs/aoni/telemetry/2026-12/b it points at no commit\n", "1 {\"id\":\"A\",\"type\":\"t\"}\n", "2 {\"id\":\"B\",\"type\":\"t\"}\n", "refs/aoni/telemetry/2026-12/a a line in it is no record: jsontext: invalid character 'x' at start of value\n",
		}},
		{name: "when Received with a file git no longer has then returns the error", arrange: exec.Command("sh", "-c", `git init -q && export GIT_AUTHOR_NAME=aoni GIT_AUTHOR_EMAIL= GIT_COMMITTER_NAME=aoni GIT_COMMITTER_EMAIL= && printf 'a\n' > a && git add . && git update-ref refs/aoni/telemetry/2026-12/a "$(git commit-tree -m x "$(git write-tree)")" && rm -rf .git/objects/78`), want: []string{"git told an object no further than \"\": exit status 128"}},
		{name: "when Received with a directory outside a repository then returns the error of git", arrange: exec.Command("true"), want: []string{"exit status 128"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			got := []string{}
			for what, err := range sharing.Received() {
				switch w := what.(type) {
				case change.PlacedRecord:
					got = append(got, fmt.Sprintln(w.Seq, string(w.Record)))
				case change.LeftOut:
					got = append(got, fmt.Sprintln(w.Ref, w.Why))
				default:
					got = append(got, err.Error())
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
