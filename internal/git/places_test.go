//go:build medium

package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPlaces(t *testing.T) {
	tests := []struct {
		name          string
		arrange       *exec.Cmd
		dir           string
		within        string
		wantCommonDir string
		wantTopLevel  string
		wantBare      bool
	}{
		{name: "when Places with a subdirectory then returns the git directory and the top of the working tree", arrange: exec.Command("sh", "-c", `git init -q -b main && mkdir -p sub/deeper`), dir: "repo", within: "sub/deeper", wantCommonDir: ".git", wantTopLevel: "", wantBare: false},
		{name: "when Places with a linked worktree then returns the git directory of the main one and the top of that worktree", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git worktree add -q -b feature linked`), dir: "repo", within: "linked", wantCommonDir: ".git", wantTopLevel: "linked", wantBare: false},
		{name: "when Places with a line break in the path then returns both as git tells each alone", arrange: exec.Command("git", "init", "-q", "-b", "main"), dir: "re\npo", within: "", wantCommonDir: ".git", wantTopLevel: "", wantBare: false},
		{name: "when Places with a bare repository then returns its directory and an error for the top of the working tree", arrange: exec.Command("git", "init", "-q", "--bare", "-b", "main"), dir: "repo", within: "", wantCommonDir: "", wantTopLevel: "", wantBare: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), tt.dir)
			if err := os.Mkdir(dir, os.ModePerm); err != nil {
				t.Fatal(err)
			}
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			t.Chdir(filepath.Join(dir, tt.within))
			commonDir, topLevel := Places()

			got, err := commonDir()
			top, topErr := topLevel()

			if err != nil || got != filepath.Join(dir, tt.wantCommonDir) {
				t.Errorf("commonDir() = %q, %v, want %q", got, err, filepath.Join(dir, tt.wantCommonDir))
			}
			if tt.wantBare != (topErr != nil) || !tt.wantBare && top != filepath.Join(dir, tt.wantTopLevel) {
				t.Errorf("topLevel() = %q, %v, want %q, bare %v", top, topErr, filepath.Join(dir, tt.wantTopLevel), tt.wantBare)
			}
		})
	}
}
