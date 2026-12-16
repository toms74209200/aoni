//go:build medium

package git

import (
	"os/exec"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestDrop(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		branch  string
		ledger  string
		inspect *exec.Cmd
		want    change.Dropping
		wantRef string
	}{
		{name: "when Drop with refs of the ledger and of another then returns dropped and leaves only the other ledger's refs", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git update-ref refs/aoni/changes/feature/abc/reviews/1 HEAD && git update-ref refs/aoni/changes/feature/abc/approvals/1 HEAD && git update-ref refs/aoni/changes/feature/other/reviews/1 HEAD`), branch: "feature", ledger: "abc", inspect: exec.Command("git", "for-each-ref", "--format=%(refname)", "refs/aoni/"), want: change.Dropped{}, wantRef: "refs/aoni/changes/feature/other/reviews/1\n"},
		{name: "when Drop with no ref of the ledger then returns dropped and leaves the refs as they are", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git update-ref refs/aoni/changes/feature/other/reviews/1 HEAD`), branch: "feature", ledger: "abc", inspect: exec.Command("git", "for-each-ref", "--format=%(refname)", "refs/aoni/"), want: change.Dropped{}, wantRef: "refs/aoni/changes/feature/other/reviews/1\n"},
		{name: "when Drop with a directory outside a repository then returns drop failed", arrange: exec.Command("true"), branch: "feature", ledger: "abc", inspect: exec.Command("true"), want: change.DropFailed{}, wantRef: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got := Drop(tt.branch, tt.ledger)

			refs, err := tt.inspect.Output()
			if err != nil {
				t.Fatalf("inspect: %v", err)
			}
			if reflect.TypeOf(got) != reflect.TypeOf(tt.want) {
				t.Errorf("Drop() = %#v, want %#v", got, tt.want)
			}
			if string(refs) != tt.wantRef {
				t.Errorf("Drop() left refs %q, want %q", refs, tt.wantRef)
			}
		})
	}
}
