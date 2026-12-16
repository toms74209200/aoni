//go:build medium

package git

import (
	"os/exec"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestKept(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		branch  string
		ledger  string
		want    change.KeptRefs
		wantErr bool
	}{
		{name: "when Kept with refs of the ledger and of another then returns the commit and tree of each ref of the ledger in ref order", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second && git update-ref refs/aoni/changes/feature/abc/reviews/1 HEAD~1 && git update-ref refs/aoni/changes/feature/abc/approvals/1 HEAD && git update-ref refs/aoni/changes/feature/other/reviews/1 HEAD`), branch: "feature", ledger: "abc", want: "eceb8538af2589857f645b02ec876f526766795d f4b354863caa9cea99b95422c9dab70465757d87\nb6c99880a620c59591ea48e9ec11f30add1322bd 08585692ce06452da6f82ae66b90d98b55536fca\n", wantErr: false},
		{name: "when Kept with no ref of the ledger then returns nothing", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git update-ref refs/aoni/changes/feature/other/reviews/1 HEAD`), branch: "feature", ledger: "abc", want: "", wantErr: false},
		{name: "when Kept with a directory outside a repository then returns an error", arrange: exec.Command("true"), branch: "feature", ledger: "abc", want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := Kept(tt.branch, tt.ledger)

			if (err != nil) != tt.wantErr {
				t.Errorf("Kept() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Kept() = %q, want %q", got, tt.want)
			}
		})
	}
}
