//go:build small

package change

import (
	"errors"
	"fmt"
	"testing"
)

func TestParseLocating(t *testing.T) {
	tests := []struct {
		name        string
		places      Placement
		head        string
		headErr     error
		diff        map[CommitID]string
		diffErr     error
		log         map[CommitID]string
		logErr      error
		want        Kept
		wantOutside string
		wantErr     string
	}{
		{name: "when ParseLocating with no finding placed then returns the tree of the head without reading the diff or the commits", places: Unplaced{}, head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", diffErr: errors.New("bad object"), logErr: errors.New("bad revision"), want: Kept{Tree: "2222222222222222222222222222222222222222"}, wantOutside: `<nil>`, wantErr: `<nil>`},
		{name: "when ParseLocating with a finding at a line of the diff up to the head and at each of its commits then returns the tree of the head with nothing outside", places: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, {index: 1, place: Commit{Sha: "3333333", Part: WholeCommit{}}}, {index: 2, place: Commit{Sha: "4444444", Part: WholeCommit{}}}}}}}, head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", diff: map[CommitID]string{"1111111111111111111111111111111111111111": "--- /dev/null\n+++ b/a.go\n@@ -0,0 +1 @@\n+package a\n"}, log: map[CommitID]string{"1111111111111111111111111111111111111111": "3333333333333333333333333333333333333333 Greet by name\n4444444444444444444444444444444444444444 Add a.go\n"}, want: Kept{Tree: "2222222222222222222222222222222222222222"}, wantOutside: `<nil>`, wantErr: `<nil>`},
		{name: "when ParseLocating with a finding outside the diff then returns the tree of the head with it outside", places: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "b.go", Line: 1, Side: NewSide{}}}}}}}, head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", diff: map[CommitID]string{"1111111111111111111111111111111111111111": "--- /dev/null\n+++ b/a.go\n@@ -0,0 +1 @@\n+package a\n"}, log: map[CommitID]string{"1111111111111111111111111111111111111111": "3333333333333333333333333333333333333333 Greet by name\n4444444444444444444444444444444444444444 Add a.go\n"}, want: Kept{Tree: "2222222222222222222222222222222222222222"}, wantOutside: `findings[0].at[0] {"file":"b.go","line":1} is outside the change, which is the lines the diff from the commit the branch was created from to its head adds or removes, and the commits the branch stacked since; a must finding is placed in the change, or names in caused_by the places of the change that cause it`, wantErr: `<nil>`},
		{name: "when ParseLocating with a head git cannot read then returns an error saying so", places: Unplaced{}, headErr: errors.New("exit status 128"), want: Kept{}, wantOutside: `<nil>`, wantErr: `cannot read the tree of the branch head: exit status 128`},
		{name: "when ParseLocating with a head of no commit then returns an error naming it", places: Unplaced{}, head: "c 2222222222222222222222222222222222222222\n", want: Kept{}, wantOutside: `<nil>`, wantErr: `git gave no commit of the branch head: "c" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseLocating with a head of no tree then returns an error naming it", places: Unplaced{}, head: "1111111111111111111111111111111111111111 t\n", want: Kept{}, wantOutside: `<nil>`, wantErr: `git gave no tree of the branch head: "t" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseLocating with a finding placed and a change git cannot diff then returns an error saying so", places: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}}}, head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", diffErr: errors.New("bad object"), want: Kept{}, wantOutside: `<nil>`, wantErr: `cannot diff the change: bad object`},
		{name: "when ParseLocating with a finding placed and commits git cannot list then returns an error saying so", places: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}}}, head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", logErr: errors.New("bad revision"), want: Kept{}, wantOutside: `<nil>`, wantErr: `cannot list the commits of the change: bad revision`},
		{name: "when ParseLocating with a finding placed and a diff of no ranges then returns an error naming it", places: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}}}, head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", diff: map[CommitID]string{"1111111111111111111111111111111111111111": "@@ -1\n"}, want: Kept{}, wantOutside: `<nil>`, wantErr: `the hunk header "@@ -1" of git diff has no ranges`},
		{name: "when ParseLocating with a finding placed and a commit of no hash then returns an error quoting its subject", places: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}}}, head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", log: map[CommitID]string{"1111111111111111111111111111111111111111": "xyz Add a.go\n"}, want: Kept{}, wantOutside: `<nil>`, wantErr: `the line "xyz Add a.go\n" of git log names no commit: "xyz" is not a hex object id of 40 or 64 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLocating(tt.places, func() ([]byte, error) {
				return []byte(tt.head), tt.headErr
			}, func(to CommitID) ([]byte, error) {
				return []byte(tt.diff[to]), tt.diffErr
			}, func(to CommitID) ([]byte, error) {
				return []byte(tt.log[to]), tt.logErr
			})

			if got.Saw != tt.want || fmt.Sprint(got.Outside.Err()) != tt.wantOutside || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v outside %v, %v", got, err, tt.want, tt.wantOutside, tt.wantErr)
			}
		})
	}
}
