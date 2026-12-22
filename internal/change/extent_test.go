//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseExtent(t *testing.T) {
	tests := []struct {
		name    string
		head    string
		headErr error
		diff    map[CommitID]string
		diffErr error
		log     map[CommitID]string
		logErr  error
		want    Extent
		wantErr string
	}{
		{name: "when ParseExtent with nothing changed then returns the tree of the head with no line and no commit", head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", want: Extent{Tree: "2222222222222222222222222222222222222222", Lines: Lines{}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a file added in two commits then returns its lines and the hashes of the commits up to the head", head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", diff: map[CommitID]string{"1111111111111111111111111111111111111111": "--- /dev/null\n+++ b/a.go\n@@ -0,0 +1 @@\n+package a\n"}, log: map[CommitID]string{"1111111111111111111111111111111111111111": "3333333333333333333333333333333333333333 Greet by name\n4444444444444444444444444444444444444444 Add a.go\n"}, want: Extent{Tree: "2222222222222222222222222222222222222222", Lines: Lines{{File: "a.go", Line: 1, Side: NewSide{}}: {}}, Commits: []CommitID{"3333333333333333333333333333333333333333", "4444444444444444444444444444444444444444"}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a head git cannot read then returns an error saying so", headErr: errors.New("exit status 128"), want: Extent{}, wantErr: `cannot read the tree of the branch head: exit status 128`},
		{name: "when ParseExtent with a head of no commit then returns an error naming it", head: "c 2222222222222222222222222222222222222222\n", want: Extent{}, wantErr: `git gave no commit of the branch head: "c" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseExtent with a head of no tree then returns an error naming it", head: "1111111111111111111111111111111111111111 t\n", want: Extent{}, wantErr: `git gave no tree of the branch head: "t" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseExtent with a change git cannot diff then returns an error saying so", head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", diffErr: errors.New("bad object"), want: Extent{}, wantErr: `cannot diff the change: bad object`},
		{name: "when ParseExtent with commits git cannot list then returns an error saying so", head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", logErr: errors.New("bad revision"), want: Extent{}, wantErr: `cannot list the commits of the change: bad revision`},
		{name: "when ParseExtent with a diff of no ranges then returns an error naming it", head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", diff: map[CommitID]string{"1111111111111111111111111111111111111111": "@@ -1\n"}, want: Extent{}, wantErr: `the hunk header "@@ -1" of git diff has no ranges`},
		{name: "when ParseExtent with a commit of no hash then returns an error quoting its subject", head: "1111111111111111111111111111111111111111 2222222222222222222222222222222222222222\n", log: map[CommitID]string{"1111111111111111111111111111111111111111": "xyz Add a.go\n"}, want: Extent{}, wantErr: `the line "xyz Add a.go\n" of git log names no commit: "xyz" is not a hex object id of 40 or 64 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseExtent(func() ([]byte, error) {
				return []byte(tt.head), tt.headErr
			}, func(to CommitID) ([]byte, error) {
				return []byte(tt.diff[to]), tt.diffErr
			}, func(to CommitID) ([]byte, error) {
				return []byte(tt.log[to]), tt.logErr
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestExtentJudge(t *testing.T) {
	extent := Extent{
		Lines: map[FileLine]struct{}{
			{File: "a.go", Line: 1, Side: NewSide{}}: {},
			{File: "a.go", Line: 2, Side: NewSide{}}: {},
			{File: "b.go", Line: 3, Side: OldSide{}}: {},
		},
		Commits: []CommitID{"1234567890abcdef1234567890abcdef12345678"},
	}
	tests := []struct {
		name    string
		placed  Placed
		wantErr string
	}{
		{name: "when Judge with a must finding at an added line then returns nil", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 2, Side: NewSide{}}}}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a removed line then returns nil", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "b.go", Line: 3, Side: OldSide{}}}}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a commit of the change by a prefix then returns nil", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: Commit{Sha: "1234567", Part: WholeCommit{}}}}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a line of the body of a commit of the change then returns nil", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: Commit{Sha: "1234567890abcdef1234567890abcdef12345678", Part: BodyLine{Line: 4}}}}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a line past the added lines then returns an error naming its path", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 3, Side: NewSide{}}}}}}}, wantErr: `findings[0].at[0] {"file":"a.go","line":3} is outside the change`},
		{name: "when Judge with a must finding at a removed line on the new side then returns an error naming its path", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "b.go", Line: 3, Side: NewSide{}}}}}}}, wantErr: `findings[0].at[0] {"file":"b.go","line":3} is outside the change`},
		{name: "when Judge with a must finding at an added line on the old side then returns an error naming its path", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: OldSide{}}}}}}}, wantErr: `findings[0].at[0] {"file":"a.go","line":1,"side":"old"} is outside the change`},
		{name: "when Judge with a must finding at a commit outside the change then returns an error naming its path", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: Commit{Sha: "abcdef0", Part: WholeCommit{}}}}}}}, wantErr: `findings[0].at[0] {"commit":"abcdef0"} is outside the change`},
		{name: "when Judge with a must finding at a line of the change and a line outside then returns an error naming the second", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, {index: 1, place: FileLine{File: "c.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: `findings[0].at[1] {"file":"c.go","line":1} is outside the change`},
		{name: "when Judge with a place judged beside a place of the wrong shape then returns an error naming the place by its index in the input", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 2, place: FileLine{File: "c.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: `findings[0].at[2] {"file":"c.go","line":1} is outside the change`},
		{name: "when Judge with a must finding caused by a line outside then returns an error naming the cause", placed: Placed{judged: []spots{{finding: 0, field: "caused_by", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 2, Side: NewSide{}}}, {index: 1, place: FileLine{File: "c.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: `findings[0].caused_by[1] {"file":"c.go","line":1} is outside the change`},
		{name: "when Judge with a must finding of the change then one outside then returns an error naming the second", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}, {finding: 1, field: "at", places: []spot{{index: 0, place: FileLine{File: "c.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: `findings[1].at[0] {"file":"c.go","line":1} is outside the change`},
		{name: "when Judge with two places outside the change then returns an error naming each on a line of its own", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "c.go", Line: 1, Side: NewSide{}}}, {index: 1, place: FileLine{File: "d.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: "findings[0].at[0] {\"file\":\"c.go\",\"line\":1} is outside the change, which is the lines the diff from the commit the branch was created from to its head adds or removes, and the commits the branch stacked since; a must finding is placed in the change, or names in caused_by the places of the change that cause it\nfindings[0].at[1] {\"file\":\"d.go\",\"line\":1} is outside the change"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := extent.Judge(tt.placed).Err()

			if !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
