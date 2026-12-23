//go:build medium

package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestWritten(t *testing.T) {
	tests := []struct {
		name        string
		arrange     *exec.Cmd
		bin         string
		path        string
		created     change.Known
		review      string
		want        change.Kept
		wantOutside string
		wantErr     string
	}{
		{name: "when Written with findings at the lines of both sides and the commits of two commits since the start and one at a line they leave then returns the tree of the head with that one outside", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && git config diff.noprefix true && git config color.diff always && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first && printf '2\n3\n' > a.txt && git commit -q -am second && printf '2\n3\n4\n' > a.txt && git commit -q -am third -m body`), bin: "bin", path: "PATH", created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, review: `{"findings":[{"severity":"must","policy":"p","at":[{"file":"a.txt","line":1,"side":"old"},{"file":"a.txt","line":2},{"file":"a.txt","line":3},{"commit":"6921e81348a2bc3b75863c87cfb6f33533fbbc4d"},{"commit":"1407c137587afa25ce10e7aad2d293af071af26a"},{"file":"a.txt","line":1}],"evidence":"e","fix":"f"}]}`, want: change.Kept{Tree: "71d853137d9c1b3884c9fe3550217852a1cad7fd"}, wantOutside: `findings[0].at[5] {"file":"a.txt","line":1} is outside the change, which is the lines the diff from the commit the branch was created from to its head adds or removes, and the commits the branch stacked since; a must finding is placed in the change, or names in caused_by the places of the change that cause it`, wantErr: `<nil>`},
		{name: "when Written with the head at the start then returns its tree with a finding at a line of it outside", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), bin: "bin", path: "PATH", created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, review: `{"findings":[{"severity":"must","policy":"p","at":[{"file":"a.txt","line":1}],"evidence":"e","fix":"f"}]}`, want: change.Kept{Tree: "8cde2142f0b23c3c957883a73a3d3198426adc64"}, wantOutside: `findings[0].at[0] {"file":"a.txt","line":1} is outside the change, which is the lines the diff from the commit the branch was created from to its head adds or removes, and the commits the branch stacked since; a must finding is placed in the change, or names in caused_by the places of the change that cause it`, wantErr: `<nil>`},
		{name: "when Written with a finding placed and a start the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), bin: "bin", path: "PATH", created: change.Known{Start: "eceb8538af2589857f645b02ec876f526766795d"}, review: `{"findings":[{"severity":"must","policy":"p","at":[{"file":"a.txt","line":1}],"evidence":"e","fix":"f"}]}`, want: change.Kept{}, wantOutside: `<nil>`, wantErr: `cannot diff the change: exit status 128`},
		{name: "when Written with no finding placed and a start the repository lacks then returns the tree of the head", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), bin: "bin", path: "PATH", created: change.Known{Start: "eceb8538af2589857f645b02ec876f526766795d"}, review: `{"findings":[{"severity":"nit","fix":"f"}]}`, want: change.Kept{Tree: "8cde2142f0b23c3c957883a73a3d3198426adc64"}, wantOutside: `<nil>`, wantErr: `<nil>`},
		{name: "when Written with a line of git log that names no commit then returns an error quoting its subject", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first && printf '2\n3\n' > a.txt && git commit -q -am second && mkdir bin && printf '#!/bin/sh\n"%s" "$@" | sed "s/^1407c137587afa25ce10e7aad2d293af071af26a second$/xyz second/"\n' "$(command -v git)" > bin/git && chmod +x bin/git`), bin: "bin", path: "PATH", created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, review: `{"findings":[{"severity":"must","policy":"p","at":[{"file":"a.txt","line":1}],"evidence":"e","fix":"f"}]}`, want: change.Kept{}, wantOutside: `<nil>`, wantErr: "the line \"xyz second\\n\" of git log names no commit: \"xyz\" is not a hex object id of 40 or 64 digits"},
		{name: "when Written with a repository without commits then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main`), bin: "bin", path: "PATH", created: change.Known{Start: "fabbc0f77389dcd4e82c48475e0a54ff565c2c30"}, review: `{"findings":[{"severity":"must","policy":"p","at":[{"file":"a.txt","line":1}],"evidence":"e","fix":"f"}]}`, want: change.Kept{}, wantOutside: `<nil>`, wantErr: `cannot read the tree of the branch head: exit status 128`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			t.Setenv(tt.path, filepath.Join(dir, tt.bin)+string(os.PathListSeparator)+os.Getenv(tt.path))
			gathering, err := change.ParseReview([]byte(tt.review), change.FirstRound{})
			if err != nil {
				t.Fatal(err)
			}

			got, err := Written(tt.created, gathering.Places())

			if got.Saw != tt.want || fmt.Sprint(got.Outside.Err()) != tt.wantOutside || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v outside %v, %v", got, err, tt.want, tt.wantOutside, tt.wantErr)
			}
		})
	}
}
