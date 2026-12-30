//go:build medium

package sharing_test

import (
	"fmt"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/sharing"
)

func TestSend(t *testing.T) {
	tests := []struct {
		name     string
		remote   string
		since    change.Instant
		arrange  *exec.Cmd
		logs     [][]change.Event
		at       time.Time
		wantTold string
		show     *exec.Cmd
		want     string
	}{
		{name: "when Send with records for a remote that holds none then returns nil with them in a ref there by aoni noted in the clone", remote: "origin", since: 1, arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git`), logs: [][]change.Event{
			{{ID: "A", Change: change.ChangeName{Branch: "b"}, What: change.CheckRun{Started: 1, End: change.ShellExited{}}}},
		}, at: time.Unix(1798506123, 0), wantTold: "[change.Delivered {}\n]", show: exec.Command("sh", "-c", `git -C r.git log --all --format='%an <%ae> %ad %s %b' && git -C r.git grep -o '"seq":.*"id":"[A-Z]","type"' "$(git -C r.git for-each-ref --format='%(refname)')" | sed -E 's/[A-Z2-7]{26}/W/' && git for-each-ref --format='%(refname)' | sed -E 's/[A-Z2-7]{26}/W/' && [ "$(git for-each-ref --format='%(objectname)')" = "$(git -C r.git for-each-ref --format='%(objectname)')" ]`), want: "aoni <> Tue Dec 29 01:02:03 2026 +0000 Add 29/0001.jsonl [{\"since\":\"1970-01-01T00:00:00.001Z\",\"through\":\"A\"}]\n\nrefs/aoni/telemetry/2026-12/W:29/0001.jsonl:\"seq\":1,\"record\":{\"id\":\"A\",\"type\"\nrefs/aoni/sent/origin/2026-12/W\n"},
		{name: "when Send with a new record after a sending then returns nil with one file more on the ref", remote: "origin", since: 1, arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git`), logs: [][]change.Event{
			{{ID: "A", Change: change.ChangeName{Branch: "b"}, What: change.CheckRun{Started: 1, End: change.ShellExited{}}}},
			{{ID: "A", Change: change.ChangeName{Branch: "b"}, What: change.CheckRun{Started: 1, End: change.ShellExited{}}}, {ID: "B", Change: change.ChangeName{Branch: "b"}, What: change.CheckRun{Started: 2, End: change.ShellExited{}}}},
		}, at: time.Unix(1798506123, 0), wantTold: "[change.Delivered {}\n change.Delivered {}\n]", show: exec.Command("sh", "-c", `git -C r.git log --all --format='%s' && git -C r.git grep -o '"seq":.*"id":"[A-Z]","type"' "$(git -C r.git for-each-ref --format='%(refname)')" | sed -E 's/[A-Z2-7]{26}/W/' && git for-each-ref --format='%(refname)' | wc -l`), want: "Add 29/0002.jsonl\nAdd 29/0001.jsonl\nrefs/aoni/telemetry/2026-12/W:29/0001.jsonl:\"seq\":1,\"record\":{\"id\":\"A\",\"type\"\nrefs/aoni/telemetry/2026-12/W:29/0002.jsonl:\"seq\":2,\"record\":{\"id\":\"B\",\"type\"\n1\n"},
		{name: "when Send with no new record then returns nil asking the remote for nothing", remote: "origin", since: 1, arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git && printf '#!/bin/sh\necho asked >> asked\n' > .git/hooks/pre-push && chmod +x .git/hooks/pre-push`), logs: [][]change.Event{
			{{ID: "A", Change: change.ChangeName{Branch: "b"}, What: change.CheckRun{Started: 1, End: change.ShellExited{}}}},
			{{ID: "A", Change: change.ChangeName{Branch: "b"}, What: change.CheckRun{Started: 1, End: change.ShellExited{}}}},
		}, at: time.Unix(1798506123, 0), wantTold: "[change.Delivered {}\n change.NothingNew {}\n]", show: exec.Command("cat", "asked"), want: "asked\n"},
		{name: "when Send with a ref somebody wrote since then returns nil with all in a ref beside it", remote: "origin", since: 1, arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git && printf '#!/bin/sh\n[ -e moved ] || while read old new ref; do git update-ref "$ref" "$(git hash-object -w --stdin < /dev/null)"; done\ntouch moved\n' > r.git/hooks/post-receive && chmod +x r.git/hooks/post-receive`), logs: [][]change.Event{
			{{ID: "A", Change: change.ChangeName{Branch: "b"}, What: change.CheckRun{Started: 1, End: change.ShellExited{}}}},
			{{ID: "A", Change: change.ChangeName{Branch: "b"}, What: change.CheckRun{Started: 1, End: change.ShellExited{}}}, {ID: "B", Change: change.ChangeName{Branch: "b"}, What: change.CheckRun{Started: 2, End: change.ShellExited{}}}},
		}, at: time.Unix(1798506123, 0), wantTold: "[change.Delivered {}\n change.Delivered {}\n]", show: exec.Command("sh", "-c", `git -C r.git for-each-ref --format='%(objecttype)' | sort && git -C r.git grep -ho '"seq":.*"id":"[A-Z]","type"' "$(git for-each-ref --format='%(objectname)')" && git for-each-ref --format='%(refname)' | wc -l`), want: "blob\ncommit\n\"seq\":1,\"record\":{\"id\":\"A\",\"type\"\n\"seq\":2,\"record\":{\"id\":\"B\",\"type\"\n1\n"},
		{name: "when Send with a remote that refuses then returns the refusal noting nothing", remote: "origin", since: 1, arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git && printf '#!/bin/sh\necho no telemetry here >&2\nexit 1\n' > r.git/hooks/pre-receive && chmod +x r.git/hooks/pre-receive`), logs: [][]change.Event{
			{{ID: "A", Change: change.ChangeName{Branch: "b"}, What: change.CheckRun{Started: 1, End: change.ShellExited{}}}},
		}, at: time.Unix(1798506123, 0), wantTold: "no telemetry here", show: exec.Command("git", "for-each-ref"), want: ""},
		{name: "when Send with a sending nobody made in the clone then returns an error", remote: "origin", since: 1, arrange: exec.Command("sh", "-c", `git init -q && git update-ref refs/aoni/sent/origin/2026-12/W "$(git hash-object -w --stdin < /dev/null)"`), logs: [][]change.Event{{}}, wantTold: "holds no sending of aoni", show: exec.Command("true"), want: ""},
		{name: "when Send with a directory outside a repository then returns the error of git", remote: "origin", since: 1, arrange: exec.Command("true"), logs: [][]change.Event{{}}, wantTold: "exit status 128", show: exec.Command("true"), want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			told := []string{}
			for _, log := range tt.logs {
				delivering := sharing.Send(t.Context(), dir, tt.remote, tt.since, tt.at, func(whose change.Whose) ([]change.Event, error) {
					switch whose.(type) {
					case change.LatestEvent:
						for _, last := range slices.Backward(log) {
							return []change.Event{last}, nil
						}
					case change.EveryChange, change.CourseOf:
					}
					return log, nil
				})
				told = append(told, fmt.Sprintln(reflect.TypeOf(delivering), delivering))
			}
			shown, showErr := tt.show.CombinedOutput()
			if !strings.Contains(fmt.Sprint(told), tt.wantTold) || showErr != nil || string(shown) != tt.want {
				t.Errorf("got %v, showing %v %s, want %s, showing %s", told, showErr, shown, tt.wantTold, tt.want)
			}
		})
	}
}
