//go:build medium

package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestWritten(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		bin     string
		path    string
		created change.Known
		want    change.Extent
		wantErr string
	}{
		{name: "when Written with a file changed in two commits since the start then returns the tree of the head with the lines of both sides and the commits latest first", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && git config diff.noprefix true && git config color.diff always && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first && printf '2\n3\n' > a.txt && git commit -q -am second && printf '2\n3\n4\n' > a.txt && git commit -q -am third -m body`), bin: "bin", path: "PATH", created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, want: change.Extent{Tree: "71d853137d9c1b3884c9fe3550217852a1cad7fd", Lines: change.Lines{{File: "a.txt", Line: 1, Side: change.OldSide{}}: {}, {File: "a.txt", Line: 2, Side: change.NewSide{}}: {}, {File: "a.txt", Line: 3, Side: change.NewSide{}}: {}}, Commits: []change.CommitID{"6921e81348a2bc3b75863c87cfb6f33533fbbc4d", "1407c137587afa25ce10e7aad2d293af071af26a"}}, wantErr: `<nil>`},
		{name: "when Written with the head at the start then returns its tree with no line and no commit", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), bin: "bin", path: "PATH", created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, want: change.Extent{Tree: "8cde2142f0b23c3c957883a73a3d3198426adc64", Lines: change.Lines{}}, wantErr: `<nil>`},
		{name: "when Written with a start the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), bin: "bin", path: "PATH", created: change.Known{Start: "eceb8538af2589857f645b02ec876f526766795d"}, want: change.Extent{}, wantErr: `cannot diff the change: exit status 128`},
		{name: "when Written with a line of git log that names no commit then returns an error quoting its subject", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first && printf '2\n3\n' > a.txt && git commit -q -am second && mkdir bin && printf '#!/bin/sh\n"%s" "$@" | sed "s/^1407c137587afa25ce10e7aad2d293af071af26a second$/xyz second/"\n' "$(command -v git)" > bin/git && chmod +x bin/git`), bin: "bin", path: "PATH", created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, want: change.Extent{}, wantErr: "the line \"xyz second\\n\" of git log names no commit: \"xyz\" is not a hex object id of 40 or 64 digits"},
		{name: "when Written with a repository without commits then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main`), bin: "bin", path: "PATH", created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, want: change.Extent{}, wantErr: `cannot read the tree of the branch head: exit status 128`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			t.Setenv(tt.path, filepath.Join(dir, tt.bin)+string(os.PathListSeparator)+os.Getenv(tt.path))

			got, err := Written(tt.created)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
