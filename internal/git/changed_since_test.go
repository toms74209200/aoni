//go:build medium

package git

import (
	"os/exec"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestChangedSince(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		base    change.Tree
		tree    change.Tree
		want    string
		wantErr bool
	}{
		{name: "when ChangedSince with a file added since the base then returns its path ended by NUL", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), base: "08585692ce06452da6f82ae66b90d98b55536fca", tree: "f4b354863caa9cea99b95422c9dab70465757d87", want: "b.txt\x00", wantErr: false},
		{name: "when ChangedSince with a file removed since the base then returns its path ended by NUL", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), base: "f4b354863caa9cea99b95422c9dab70465757d87", tree: "08585692ce06452da6f82ae66b90d98b55536fca", want: "b.txt\x00", wantErr: false},
		{name: "when ChangedSince with a renamed file then returns the old and the new path", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n3\n4\n5\n' > a.txt && git add a.txt && git commit -q -m first && git mv a.txt c.txt && printf '1\n2\n3\n4\n6\n' > c.txt && git commit -q -am second`), base: "c2198acc77776c79895429177e90f30bd09b62df", tree: "2b048cc3d08edcb97637dbefee4cf7a0370f339e", want: "a.txt\x00c.txt\x00", wantErr: false},
		{name: "when ChangedSince with a base the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), base: "f4b354863caa9cea99b95422c9dab70465757d87", tree: "08585692ce06452da6f82ae66b90d98b55536fca", want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := ChangedSince(tt.base, tt.tree)

			if (err != nil) != tt.wantErr {
				t.Errorf("ChangedSince() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ChangedSince() = %q, want %q", got, tt.want)
			}
		})
	}
}
