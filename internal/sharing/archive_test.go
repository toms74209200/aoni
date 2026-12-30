//go:build medium

package sharing_test

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/sharing"
	"github.com/toms74209200/aoni/internal/spool"
)

func TestArchive(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		remote  string
		at      time.Time
		cause   error
		random  *regexp.Regexp
		as      string
		want    string
		show    *exec.Cmd
		shown   string
	}{
		{name: "when Archive with an archive and refs of clones and a file then returns what it deletes with their lines in one ref by aoni after the archive", arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git && git config user.name Alice && git config user.email alice@example.com && cd r.git && export GIT_AUTHOR_NAME=x GIT_AUTHOR_EMAIL=x GIT_COMMITTER_NAME=x GIT_COMMITTER_EMAIL=x && for ref in 2026-10/archive-a:'a\nb\n' 2026-10/b:'b\nc\n' 2026-10/c:'c\nd' 2026-12/a:'a\n'; do git update-ref refs/aoni/telemetry/${ref%%:*} "$(git commit-tree -m ${ref%%:*} "$(printf '100644 blob %s\tx.jsonl\n' "$(printf "${ref#*:}" | git hash-object -w --stdin)" | git mktree)")"; done && git update-ref refs/aoni/telemetry/2026-10/d "$(git hash-object -w --stdin < /dev/null)"`), remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), random: regexp.MustCompile("[A-Z2-7]{26}"), as: "N", want: "refs/aoni/telemetry/2026-10/d it points at no commit\n3 refs/aoni/telemetry/2026-10/archive-N\n", show: exec.Command("sh", "-c", `git for-each-ref && cd r.git && git for-each-ref --format='%(refname) %(objecttype)' | sed -E 's/[A-Z2-7]{26}/N/' && archive=$(git for-each-ref --format='%(refname)' refs/aoni/telemetry/2026-10/archive-*) && git log --format='%an <%ae> %cn <%ce> %cd %s, after %P' -1 $archive | sed "s/$(git log --format=%H --grep='archive-a' $archive)/a/" && git grep -h '' $archive && git ls-tree -r --name-only $archive`), shown: "refs/aoni/telemetry/2026-10/archive-N commit\nrefs/aoni/telemetry/2026-10/d blob\nrefs/aoni/telemetry/2026-12/a commit\naoni <> aoni <> Tue Dec 1 00:00:00 2026 +0000 Archive telemetry, after a\na\nb\nc\nd\n01/0001.jsonl\n01/0002.jsonl\n"},
		{name: "when Archive with a ref that goes on while it is pushed then returns the month archived again with the new line", arrange: exec.Command("sh", "-c", `git init -q --bare r.git && git init -q && git remote add origin r.git && export GIT_AUTHOR_NAME=x GIT_AUTHOR_EMAIL=x GIT_COMMITTER_NAME=x GIT_COMMITTER_EMAIL=x && cd r.git && for name in a b; do git update-ref refs/aoni/telemetry/2026-10/$name "$(git commit-tree -m x "$(printf '100644 blob %s\tx.jsonl\n' "$(echo $name | git hash-object -w --stdin)" | git mktree)")"; done && cd .. && printf '#!/bin/sh\n[ ! -e gone ] || exit 0\ntouch gone\nunset GIT_DIR\ngit -C r.git update-ref refs/aoni/telemetry/2026-10/a refs/aoni/telemetry/2026-10/b\n' > .git/hooks/pre-push && chmod +x .git/hooks/pre-push`), remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), random: regexp.MustCompile("[A-Z2-7]{26}"), as: "N", want: "2 refs/aoni/telemetry/2026-10/archive-N\n2 refs/aoni/telemetry/2026-10/archive-N\n", show: exec.Command("sh", "-c", `cd r.git && git grep -h '' "$(git for-each-ref --format='%(refname)')"`), shown: "b\n"},
		{name: "when Archive with a remote that deletes no ref and a clone that fetches every ref then returns why with both as they were", arrange: exec.Command("sh", "-c", `git init -q --bare r.git && printf '#!/bin/sh\necho deletes nothing >&2\ncase "$3" in *[!0]*) exit 0 ;; esac\nexit 1\n' > r.git/hooks/update && chmod +x r.git/hooks/update && git init -q --bare && git remote add origin r.git && git config remote.origin.fetch '+refs/*:refs/*' && export GIT_AUTHOR_NAME=x GIT_AUTHOR_EMAIL=x GIT_COMMITTER_NAME=x GIT_COMMITTER_EMAIL=x && cd r.git && git update-ref refs/aoni/telemetry/2026-10/a "$(git commit-tree -m x "$(git mktree < /dev/null)")"`), remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), random: regexp.MustCompile("(?s)[A-Z2-7]{26}|: exit status 1.*deletes nothing.*"), as: "N", want: "1 refs/aoni/telemetry/2026-10/archive-N\nthe month 2026-10: git pushN", show: exec.Command("sh", "-c", `git for-each-ref && cd r.git && git for-each-ref --format='%(refname)'`), shown: "refs/aoni/telemetry/2026-10/a\n"},
		{name: "when Archive with a remote that cannot be reached then returns why", arrange: exec.Command("sh", "-c", `git init -q && git remote add origin r.git`), remote: "origin", random: regexp.MustCompile("(?s)128: .*"), as: "N", want: "git ls-remote: exit status N", show: exec.Command("git", "for-each-ref"), shown: ""},
		{name: "when Archive with a time that ran out then returns why", arrange: exec.Command("sh", "-c", `git init -q && git remote add origin r.git`), remote: "origin", cause: errors.New("no answer within 10m0s"), random: regexp.MustCompile("(?s)no answer within 10m0s.*"), as: "N", want: "git ls-remote: N", show: exec.Command("git", "for-each-ref"), shown: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			ctx, stop := context.WithCancelCause(t.Context())
			if tt.cause != nil {
				stop(tt.cause)
			}
			defer stop(tt.cause)

			var told strings.Builder
			for step := range sharing.Archive(ctx, tt.remote, tt.at, spool.Open) {
				switch s := step.(type) {
				case change.Replacing:
					fmt.Fprintln(&told, len(s.Refs), s.Archive.Name)
				case change.LeftOut:
					fmt.Fprintln(&told, s.Ref, s.Why)
				case change.ArchivingFailed:
					fmt.Fprintln(&told, s.Err)
				}
			}

			got := tt.random.ReplaceAllString(told.String(), tt.as)
			shown, showErr := tt.show.CombinedOutput()
			if got != tt.want || showErr != nil || string(shown) != tt.shown {
				t.Errorf("got %q, showing %q, %v, want %q, showing %q", got, shown, showErr, tt.want, tt.shown)
			}
		})
	}
}
