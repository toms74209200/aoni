//go:build medium

package git

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestTopLevel(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		within  string
		want    string
	}{
		{name: "when TopLevel with the top of the working tree then returns that directory", arrange: exec.Command("git", "init", "-q", "-b", "main"), within: "", want: ""},
		{name: "when TopLevel with a subdirectory then returns the top of the working tree", arrange: exec.Command("sh", "-c", `git init -q -b main && mkdir -p sub/deeper`), within: "sub/deeper", want: ""},
		{name: "when TopLevel with a linked worktree then returns the top of that worktree", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git worktree add -q -b feature linked`), within: "linked", want: "linked"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			t.Chdir(filepath.Join(dir, tt.within))

			got, err := TopLevel()

			if err != nil {
				t.Errorf("TopLevel() error = %v", err)
			}
			if got != filepath.Join(dir, tt.want) {
				t.Errorf("TopLevel() = %q, want %q", got, filepath.Join(dir, tt.want))
			}
		})
	}
}
