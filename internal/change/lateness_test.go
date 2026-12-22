//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseLateness(t *testing.T) {
	tests := []struct {
		name      string
		since     string
		sinceErr  error
		before    string
		beforeErr error
		want      Lateness
		wantErr   string
	}{
		{name: "when ParseLateness with nothing changed on either side then returns no line on either", since: "", before: "", want: Lateness{Since: Lines{}, Before: Lines{}}, wantErr: `<nil>`},
		{name: "when ParseLateness with a line added since and a line removed before then returns each on its side", since: "--- /dev/null\n+++ b/a.go\n@@ -0,0 +1 @@\n+package a\n", before: "--- a/b.go\n+++ b/b.go\n@@ -2 +1,0 @@\n-b\n", want: Lateness{Since: Lines{{File: "a.go", Line: 1, Side: NewSide{}}: {}}, Before: Lines{{File: "b.go", Line: 2, Side: OldSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when ParseLateness with a diff since that is not one then returns an error naming it", since: "@@ -1\n", before: "", want: Lateness{}, wantErr: `the hunk header "@@ -1" of git diff has no ranges`},
		{name: "when ParseLateness with a change since the latest review git cannot diff then returns an error saying so", sinceErr: errors.New("bad object"), want: Lateness{}, wantErr: `cannot diff the change since the latest review: bad object`},
		{name: "when ParseLateness with a change up to the latest review git cannot diff then returns an error saying so", beforeErr: errors.New("bad object"), want: Lateness{}, wantErr: `cannot diff the change up to the latest review: bad object`},
		{name: "when ParseLateness with a diff before that is not one then returns an error naming it", since: "", before: "@@ -1\n", want: Lateness{}, wantErr: `the hunk header "@@ -1" of git diff has no ranges`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLateness(func() ([]byte, error) {
				return []byte(tt.since), tt.sinceErr
			}, func() ([]byte, error) {
				return []byte(tt.before), tt.beforeErr
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestLatenessJudge(t *testing.T) {
	lateness := Lateness{
		Since: map[FileLine]struct{}{
			{File: "b.go", Line: 1, Side: NewSide{}}: {},
		},
		Before: map[FileLine]struct{}{
			{File: "c.go", Line: 1, Side: OldSide{}}: {},
		},
	}
	tests := []struct {
		name    string
		placed  Placed
		wantErr string
	}{
		{name: "when Judge with a must finding at a line added since the latest review then returns nil", placed: Placed{fresh: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "b.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a line added before the latest review then returns an error naming its at", placed: Placed{fresh: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: `findings[0].at is late`},
		{name: "when Judge with a must finding at a line removed before the latest review then returns an error naming its at", placed: Placed{fresh: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "c.go", Line: 1, Side: OldSide{}}}}}}}, wantErr: `findings[0].at is late`},
		{name: "when Judge with a must finding at a line removed since the latest review then returns nil", placed: Placed{fresh: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "d.go", Line: 1, Side: OldSide{}}}}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a commit then returns nil", placed: Placed{fresh: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: Commit{Sha: "1234567", Part: WholeCommit{}}}}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a line of the body of a commit then returns nil", placed: Placed{fresh: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: Commit{Sha: "1234567", Part: BodyLine{Line: 1}}}}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a late line and a line added since then returns nil", placed: Placed{fresh: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, {index: 1, place: FileLine{File: "b.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding caused by a late line then returns an error naming its caused_by", placed: Placed{fresh: []spots{{finding: 0, field: "caused_by", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: `findings[0].caused_by is late`},
		{name: "when Judge with a late must finding judged only for its place then returns nil", placed: Placed{judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding added since then a late one then returns an error naming the second", placed: Placed{fresh: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "b.go", Line: 1, Side: NewSide{}}}}}, {finding: 1, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}}}, wantErr: `findings[1].at is late`},
		{name: "when Judge with two late must findings then returns an error naming each on a line of its own", placed: Placed{fresh: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}, {finding: 1, field: "caused_by", places: []spot{{index: 0, place: FileLine{File: "c.go", Line: 1, Side: OldSide{}}}}}}}, wantErr: "findings[0].at is late: none of its places is touched by the change since the latest review, which is the lines the diff from the tree the latest review recorded to the tree of the branch head adds, the lines it removes that were in the file when the branch was created, and the commits of the change; a must finding is found in the round its place is shown, or names in repeats the must finding of the latest review it finds left unfixed\nfindings[1].caused_by is late"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := lateness.Judge(tt.placed).Err()

			if !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
