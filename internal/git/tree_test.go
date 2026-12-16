//go:build medium

package git

import (
	"os/exec"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestTree(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		commit  change.Hash
		want    string
		wantErr bool
	}{
		{name: "when Tree with the first commit then returns its tree", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), commit: "b6c99880a620c59591ea48e9ec11f30add1322bd", want: "08585692ce06452da6f82ae66b90d98b55536fca", wantErr: false},
		{name: "when Tree with the second commit then returns its tree", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), commit: "eceb8538af2589857f645b02ec876f526766795d", want: "f4b354863caa9cea99b95422c9dab70465757d87", wantErr: false},
		{name: "when Tree with a commit the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), commit: "eceb8538af2589857f645b02ec876f526766795d", want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := Tree(tt.commit)

			if (err != nil) != tt.wantErr {
				t.Errorf("Tree() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Tree() = %q, want %q", got, tt.want)
			}
		})
	}
}
