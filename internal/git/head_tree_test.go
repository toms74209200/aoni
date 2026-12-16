//go:build medium

package git

import (
	"os/exec"
	"testing"
)

func TestHeadTree(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		want    string
		wantErr bool
	}{
		{name: "when HeadTree with a commit on HEAD then returns the tree of that commit", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), want: "f4b354863caa9cea99b95422c9dab70465757d87", wantErr: false},
		{name: "when HeadTree with a repository without commits then returns an error", arrange: exec.Command("git", "init", "-q", "-b", "main"), want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := HeadTree()

			if (err != nil) != tt.wantErr {
				t.Errorf("HeadTree() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("HeadTree() = %q, want %q", got, tt.want)
			}
		})
	}
}
