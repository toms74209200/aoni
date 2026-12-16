//go:build medium

package git

import (
	"os/exec"
	"testing"
)

func TestHeadCommit(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		want    string
		wantErr bool
	}{
		{name: "when HeadCommit with a commit on HEAD then returns that commit", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), want: "eceb8538af2589857f645b02ec876f526766795d", wantErr: false},
		{name: "when HeadCommit with a detached HEAD then returns the commit it points at", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second && git switch -q --detach HEAD~1`), want: "b6c99880a620c59591ea48e9ec11f30add1322bd", wantErr: false},
		{name: "when HeadCommit with a repository without commits then returns an error", arrange: exec.Command("git", "init", "-q", "-b", "main"), want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := HeadCommit()

			if (err != nil) != tt.wantErr {
				t.Errorf("HeadCommit() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("HeadCommit() = %q, want %q", got, tt.want)
			}
		})
	}
}
