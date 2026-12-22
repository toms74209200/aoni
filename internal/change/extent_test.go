//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseExtent(t *testing.T) {
	tests := []struct {
		name     string
		tree     Tree
		diff     string
		subjects string
		want     Extent
		wantErr  string
	}{
		{name: "when ParseExtent with nothing changed then returns the tree with no line and no commit", tree: "1111111111111111111111111111111111111111", diff: "", subjects: "", want: Extent{Tree: "1111111111111111111111111111111111111111", Lines: Lines{}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a file added then returns its lines", diff: "--- /dev/null\n+++ b/a.go\n@@ -0,0 +1 @@\n+package a\n", subjects: "", want: Extent{Lines: Lines{{File: "a.go", Line: 1, Side: NewSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a diff of no ranges then returns an error naming it", diff: "@@ -1\n", subjects: "", want: Extent{}, wantErr: `the hunk header "@@ -1" of git diff has no ranges`},
		{name: "when ParseExtent with commits then returns their hashes", diff: "", subjects: "1111111111111111111111111111111111111111 Add a\n2222222222222222222222222222222222222222 Add b\n", want: Extent{Lines: Lines{}, Commits: []CommitID{"1111111111111111111111111111111111111111", "2222222222222222222222222222222222222222"}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a commit of no hash then returns an error naming it", diff: "", subjects: "xyz Add a\n", want: Extent{}, wantErr: `the line "xyz Add a\n" of git log names no commit: "xyz" is not a hex object id of 40 or 64 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseExtent(tt.tree, tt.diff, tt.subjects)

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
