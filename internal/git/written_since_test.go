//go:build medium

package git

import (
	"fmt"
	"os/exec"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestWrittenSince(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		created change.Known
		seen    change.Kept
		written change.Locating
		want    change.Lateness
		wantErr string
	}{
		{name: "when WrittenSince with a line added after the latest review and lines changed before it then returns the lines of each", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && git config diff.noprefix true && git config color.diff always && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first && printf '2\n3\n' > a.txt && git commit -q -am second && printf '2\n3\n4\n' > a.txt && git commit -q -am third`), created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, seen: change.Kept{Tree: "538ca5fdc73780064c4cade0f91d2fd69be26be3"}, written: change.Locating{Saw: change.Kept{Tree: "71d853137d9c1b3884c9fe3550217852a1cad7fd"}}, want: change.Lateness{Since: change.Lines{{File: "a.txt", Line: 3, Side: change.NewSide{}}: {}}, Before: change.Lines{{File: "a.txt", Line: 1, Side: change.OldSide{}}: {}, {File: "a.txt", Line: 2, Side: change.NewSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when WrittenSince with the tree of the start seen and still at the head then returns no line", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, seen: change.Kept{Tree: "8cde2142f0b23c3c957883a73a3d3198426adc64"}, written: change.Locating{Saw: change.Kept{Tree: "8cde2142f0b23c3c957883a73a3d3198426adc64"}}, want: change.Lateness{Since: change.Lines{}, Before: change.Lines{}}, wantErr: `<nil>`},
		{name: "when WrittenSince with a seen tree the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, seen: change.Kept{Tree: "538ca5fdc73780064c4cade0f91d2fd69be26be3"}, written: change.Locating{Saw: change.Kept{Tree: "8cde2142f0b23c3c957883a73a3d3198426adc64"}}, want: change.Lateness{}, wantErr: `cannot diff the change since the latest review: exit status 128`},
		{name: "when WrittenSince with a start the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Known{Start: "eceb8538af2589857f645b02ec876f526766795d"}, seen: change.Kept{Tree: "8cde2142f0b23c3c957883a73a3d3198426adc64"}, written: change.Locating{Saw: change.Kept{Tree: "8cde2142f0b23c3c957883a73a3d3198426adc64"}}, want: change.Lateness{}, wantErr: `cannot diff the change up to the latest review: exit status 128`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := WrittenSince(tt.created, tt.seen, tt.written)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
