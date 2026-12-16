//go:build medium

package git

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCommonDir(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		within  string
		want    string
	}{
		{name: "when CommonDir with the main working tree then returns its git directory", arrange: exec.Command("git", "init", "-q", "-b", "main"), within: "", want: ".git"},
		{name: "when CommonDir with a subdirectory then returns the git directory of the repository", arrange: exec.Command("sh", "-c", `git init -q -b main && mkdir -p sub/deeper`), within: "sub/deeper", want: ".git"},
		{name: "when CommonDir with a linked worktree then returns the git directory of the main working tree", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git worktree add -q -b feature linked`), within: "linked", want: ".git"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			t.Chdir(filepath.Join(dir, tt.within))

			got, err := CommonDir()

			if err != nil {
				t.Errorf("CommonDir() error = %v", err)
			}
			if got != filepath.Join(dir, tt.want) {
				t.Errorf("CommonDir() = %q, want %q", got, filepath.Join(dir, tt.want))
			}
		})
	}
}
