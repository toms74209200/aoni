//go:build medium

package git

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGitDir(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		within  string
		want    string
	}{
		{name: "when GitDir with the main working tree then returns its git directory", arrange: exec.Command("git", "init", "-q", "-b", "main"), within: "", want: ".git"},
		{name: "when GitDir with a subdirectory then returns the git directory of the working tree", arrange: exec.Command("sh", "-c", `git init -q -b main && mkdir -p sub/deeper`), within: "sub/deeper", want: ".git"},
		{name: "when GitDir with a linked worktree then returns the git directory of the linked worktree", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git worktree add -q -b feature linked`), within: "linked", want: ".git/worktrees/linked"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			t.Chdir(filepath.Join(dir, tt.within))

			got, err := GitDir()

			if err != nil {
				t.Errorf("GitDir() error = %v", err)
			}
			if got != filepath.Join(dir, tt.want) {
				t.Errorf("GitDir() = %q, want %q", got, filepath.Join(dir, tt.want))
			}
		})
	}
}
