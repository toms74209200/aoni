//go:build medium

package git

import (
	"os/exec"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestLineCounts(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		commits change.Commits
		want    string
		wantErr bool
	}{
		{name: "when LineCounts with an added file then returns its counts and path ended by NUL", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second`), commits: change.Commits{From: "b6c99880a620c59591ea48e9ec11f30add1322bd", To: "eceb8538af2589857f645b02ec876f526766795d"}, want: "1\t0\tb.txt\x00", wantErr: false},
		{name: "when LineCounts with a renamed and changed file then returns its counts with an empty path and the old and new paths", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n3\n4\n5\n' > a.txt && git add a.txt && git commit -q -m first && git mv a.txt c.txt && printf '1\n2\n3\n4\n6\n' > c.txt && git commit -q -am second`), commits: change.Commits{From: "a21ca6ceb85eea9292a996527e74b040d8328b6a", To: "c6768c9dc27e11ce3c392c0b05defcab6dc69833"}, want: "1\t1\t\x00a.txt\x00c.txt\x00", wantErr: false},
		{name: "when LineCounts with a binary file then returns dashes for its counts", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf '\000\001' > b.bin && git add b.bin && git commit -q -m second`), commits: change.Commits{From: "b6c99880a620c59591ea48e9ec11f30add1322bd", To: "5526ed50a8a2c26ee9e585327926f59db17872bb"}, want: "-\t-\tb.bin\x00", wantErr: false},
		{name: "when LineCounts with the same commit at both ends then returns nothing", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), commits: change.Commits{From: "b6c99880a620c59591ea48e9ec11f30add1322bd", To: "b6c99880a620c59591ea48e9ec11f30add1322bd"}, want: "", wantErr: false},
		{name: "when LineCounts with a commit the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first`), commits: change.Commits{From: "b6c99880a620c59591ea48e9ec11f30add1322bd", To: "eceb8538af2589857f645b02ec876f526766795d"}, want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := LineCounts(tt.commits)

			if (err != nil) != tt.wantErr {
				t.Errorf("LineCounts() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("LineCounts() = %q, want %q", got, tt.want)
			}
		})
	}
}
