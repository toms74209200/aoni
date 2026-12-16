//go:build medium

package git

import (
	"os/exec"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestChangedLines(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		created change.Known
		want    string
		wantErr bool
	}{
		{name: "when ChangedLines with a file added since the start then returns its added and deleted lines", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), created: change.Known{Start: "b6c99880a620c59591ea48e9ec11f30add1322bd"}, want: "1\t0\tb.txt\n", wantErr: false},
		{name: "when ChangedLines with a file changed since the start then returns its added and deleted lines", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first && printf '1\n3\n4\n' > a.txt && git commit -q -am second`), created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, want: "2\t1\ta.txt\n", wantErr: false},
		{name: "when ChangedLines with HEAD at the start then returns nothing", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Known{Start: "b6c99880a620c59591ea48e9ec11f30add1322bd"}, want: "", wantErr: false},
		{name: "when ChangedLines with a start the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Known{Start: "eceb8538af2589857f645b02ec876f526766795d"}, want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := ChangedLines(tt.created)

			if (err != nil) != tt.wantErr {
				t.Errorf("ChangedLines() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ChangedLines() = %q, want %q", got, tt.want)
			}
		})
	}
}
