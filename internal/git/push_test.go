//go:build medium

package git

import (
	"os/exec"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestPush(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		branch  string
		want    change.Pushing
		wantErr bool
	}{
		{name: "when Push with a push remote on GitHub over HTTPS then returns its owner and name", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/owner/name.git && git config branch.feature.pushRemote origin`), branch: "feature", want: change.Pushable{Push: change.PushedTo{Owner: "owner", Name: "name"}}, wantErr: false},
		{name: "when Push with a push remote over SSH then returns its owner and name", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin git@github.com:owner/name.git && git config remote.pushDefault origin`), branch: "feature", want: change.Pushable{Push: change.PushedTo{Owner: "owner", Name: "name"}}, wantErr: false},
		{name: "when Push with a push URL apart from the fetch URL then returns the owner and name of the push URL", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/fetch/only.git && git remote set-url --push origin https://github.com/owner/name.git && git config branch.feature.pushRemote origin`), branch: "feature", want: change.Pushable{Push: change.PushedTo{Owner: "owner", Name: "name"}}, wantErr: false},
		{name: "when Push with no push remote then returns unpushed", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/owner/name.git`), branch: "feature", want: change.Pushable{Push: change.Unpushed{}}, wantErr: false},
		{name: "when Push with a push remote that names no repository then returns no repository with the remote and its URL", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/ && git config branch.feature.pushRemote origin`), branch: "feature", want: change.NoRepository{Remote: "origin", URL: "https://github.com/"}, wantErr: false},
		{name: "when Push with a directory outside a repository then returns an error", arrange: exec.Command("true"), branch: "feature", want: nil, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := Push(tt.branch)

			if (err != nil) != tt.wantErr {
				t.Errorf("Push() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Push() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
