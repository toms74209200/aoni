//go:build medium

package git

import (
	"os/exec"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestChanged(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		created change.Known
		tree    change.Tree
		want    string
		wantErr bool
	}{
		{name: "when Changed with a file added since the start then returns its path ended by NUL", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), created: change.Known{Start: "b6c99880a620c59591ea48e9ec11f30add1322bd"}, tree: "f4b354863caa9cea99b95422c9dab70465757d87", want: "b.txt\x00", wantErr: false},
		{name: "when Changed with a renamed file then returns the old and the new path", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n3\n4\n5\n' > a.txt && git add a.txt && git commit -q -m first && git mv a.txt c.txt && printf '1\n2\n3\n4\n6\n' > c.txt && git commit -q -am second`), created: change.Known{Start: "a21ca6ceb85eea9292a996527e74b040d8328b6a"}, tree: "2b048cc3d08edcb97637dbefee4cf7a0370f339e", want: "a.txt\x00c.txt\x00", wantErr: false},
		{name: "when Changed with the tree of the start then returns nothing", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Known{Start: "b6c99880a620c59591ea48e9ec11f30add1322bd"}, tree: "08585692ce06452da6f82ae66b90d98b55536fca", want: "", wantErr: false},
		{name: "when Changed with a start the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Known{Start: "eceb8538af2589857f645b02ec876f526766795d"}, tree: "08585692ce06452da6f82ae66b90d98b55536fca", want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := Changed(tt.created, tt.tree)

			if (err != nil) != tt.wantErr {
				t.Errorf("Changed() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Changed() = %q, want %q", got, tt.want)
			}
		})
	}
}
