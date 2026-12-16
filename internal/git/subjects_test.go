//go:build medium

package git

import (
	"os/exec"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestSubjects(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		created change.Known
		want    string
		wantErr bool
	}{
		{name: "when Subjects with one commit since the start then returns its hash and subject", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), created: change.Known{Start: "b6c99880a620c59591ea48e9ec11f30add1322bd"}, want: "eceb8538af2589857f645b02ec876f526766795d second\n", wantErr: false},
		{name: "when Subjects with a commit with a body then returns its subject alone", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second -m body`), created: change.Known{Start: "b6c99880a620c59591ea48e9ec11f30add1322bd"}, want: "9ae8eeb830668defe003fedd747f11bef81df90c second\n", wantErr: false},
		{name: "when Subjects with HEAD at the start then returns nothing", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Known{Start: "b6c99880a620c59591ea48e9ec11f30add1322bd"}, want: "", wantErr: false},
		{name: "when Subjects with a start the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Known{Start: "eceb8538af2589857f645b02ec876f526766795d"}, want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := Subjects(tt.created)

			if (err != nil) != tt.wantErr {
				t.Errorf("Subjects() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Subjects() = %q, want %q", got, tt.want)
			}
		})
	}
}
