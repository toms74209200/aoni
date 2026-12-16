//go:build medium

package git

import (
	"os/exec"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestKeep(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		branch  string
		ledger  string
		keeping change.Keeping
		inspect *exec.Cmd
		want    string
		wantErr bool
	}{
		{name: "when Keep with a review then returns no error and the review ref points at HEAD", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), branch: "feature", ledger: "abc", keeping: change.KeepingReview{Review: 2}, inspect: exec.Command("git", "for-each-ref", "--format=%(refname) %(objectname)", "refs/aoni/"), want: "refs/aoni/changes/feature/abc/reviews/2 b6c99880a620c59591ea48e9ec11f30add1322bd\n", wantErr: false},
		{name: "when Keep with an approval then returns no error and the approval ref points at HEAD", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), branch: "feature", ledger: "abc", keeping: change.KeepingApproval{Review: 1}, inspect: exec.Command("git", "for-each-ref", "--format=%(refname) %(objectname)", "refs/aoni/"), want: "refs/aoni/changes/feature/abc/approvals/1 b6c99880a620c59591ea48e9ec11f30add1322bd\n", wantErr: false},
		{name: "when Keep with a repository without commits then returns an error and keeps no ref", arrange: exec.Command("git", "init", "-q", "-b", "main"), branch: "feature", ledger: "abc", keeping: change.KeepingReview{Review: 1}, inspect: exec.Command("git", "for-each-ref", "--format=%(refname) %(objectname)", "refs/aoni/"), want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			err := Keep(tt.branch, tt.ledger, tt.keeping)

			got, inspectErr := tt.inspect.Output()
			if inspectErr != nil {
				t.Fatalf("inspect: %v", inspectErr)
			}
			if (err != nil) != tt.wantErr {
				t.Errorf("Keep() error = %v, wantErr %v", err, tt.wantErr)
			}
			if string(got) != tt.want {
				t.Errorf("Keep() refs = %q, want %q", got, tt.want)
			}
		})
	}
}
