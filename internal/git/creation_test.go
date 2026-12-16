//go:build medium

package git

import (
	"os/exec"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestCreation(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		branch  string
		want    change.Creation
		wantErr bool
	}{
		{name: "when Creation with a branch created from main then returns its oldest reflog entry and the commit it started at", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), branch: "feature", want: change.Known{Entry: "b6c99880a620c59591ea48e9ec11f30add1322bd aoni <aoni@example.com> refs/heads/feature@{1700000000 +0000} branch: Created from HEAD", Start: "b6c99880a620c59591ea48e9ec11f30add1322bd", At: 1700000000}, wantErr: false},
		{name: "when Creation with a branch whose oldest reflog entry was expired then returns lost", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && export GIT_AUTHOR_DATE='1700000100 +0000' GIT_COMMITTER_DATE='1700000100 +0000' && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second && git reflog delete refs/heads/feature@{1}`), branch: "feature", want: change.Lost{}, wantErr: false},
		{name: "when Creation with a branch that does not exist then returns lost", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), branch: "feature", want: change.Lost{}, wantErr: false},
		{name: "when Creation with a directory outside a repository then returns an error", arrange: exec.Command("true"), branch: "feature", want: change.Lost{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := Creation(tt.branch)

			if (err != nil) != tt.wantErr {
				t.Errorf("Creation() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Creation() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
