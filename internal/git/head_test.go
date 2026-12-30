//go:build medium

package git

import (
	"os/exec"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestHead(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		want    change.Branches
		wantErr bool
	}{
		{name: "when Head with a branch and no remote then returns the branch and no remote head", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature`), want: change.Branches{Current: "feature", RemoteHeads: change.RemoteHeads{}}, wantErr: false},
		{name: "when Head with a remote whose HEAD points at its main then returns the branch and main", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/owner/name.git && git update-ref refs/remotes/origin/main HEAD && git symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/main`), want: change.Branches{Current: "feature", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "main"}}}, wantErr: false},
		{name: "when Head with a remote without a HEAD then returns the branch and no remote head", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/owner/name.git && git update-ref refs/remotes/origin/main HEAD`), want: change.Branches{Current: "feature", RemoteHeads: change.RemoteHeads{}}, wantErr: false},
		{name: "when Head with a detached HEAD then returns no current branch", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q --detach HEAD`), want: change.Branches{Current: "", RemoteHeads: change.RemoteHeads{}}, wantErr: false},
		{name: "when Head with a directory outside a repository then returns an error", arrange: exec.Command("true"), want: change.Branches{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := Head()

			if (err != nil) != tt.wantErr {
				t.Errorf("Head() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Head() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
