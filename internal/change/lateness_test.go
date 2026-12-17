//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseLateness(t *testing.T) {
	tests := []struct {
		name    string
		since   string
		before  string
		want    Lateness
		wantErr string
	}{
		{name: "when ParseLateness with nothing changed on either side then returns no line on either", since: "", before: "", want: Lateness{since: Extent{lines: map[FileLine]struct{}{}}, before: Extent{lines: map[FileLine]struct{}{}}}, wantErr: `<nil>`},
		{name: "when ParseLateness with a line added since and a line removed before then returns each on its side", since: "--- /dev/null\n+++ b/a.go\n@@ -0,0 +1 @@\n+package a\n", before: "--- a/b.go\n+++ b/b.go\n@@ -2 +1,0 @@\n-b\n", want: Lateness{since: Extent{lines: map[FileLine]struct{}{{File: "a.go", Line: 1, Side: NewSide{}}: {}}}, before: Extent{lines: map[FileLine]struct{}{{File: "b.go", Line: 2, Side: OldSide{}}: {}}}}, wantErr: `<nil>`},
		{name: "when ParseLateness with a diff since that is not one then returns an error naming it", since: "@@ -1\n", before: "", want: Lateness{}, wantErr: `the hunk header "@@ -1" of git diff has no ranges`},
		{name: "when ParseLateness with a diff before that is not one then returns an error naming it", since: "", before: "@@ -1\n", want: Lateness{}, wantErr: `the hunk header "@@ -1" of git diff has no ranges`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLateness(tt.since, tt.before)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestLatenessJudge(t *testing.T) {
	lateness := Lateness{
		since: Extent{lines: map[FileLine]struct{}{
			{File: "b.go", Line: 1, Side: NewSide{}}: {},
		}},
		before: Extent{lines: map[FileLine]struct{}{
			{File: "c.go", Line: 1, Side: OldSide{}}: {},
		}},
	}
	tests := []struct {
		name    string
		review  Review
		wantErr string
	}{
		{name: "when Judge with no finding then returns nil", review: Review{Findings: []Finding{}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a line added since the latest review then returns nil", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "b.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a line added before the latest review then returns an error naming its at", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].at is late`},
		{name: "when Judge with a must finding at a line removed before the latest review then returns an error naming its at", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "c.go", Line: 1, Side: OldSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].at is late`},
		{name: "when Judge with a must finding at a line removed since the latest review then returns nil", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "d.go", Line: 1, Side: OldSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a commit then returns nil", review: Review{Findings: []Finding{Must{At: []Place{Commit{Sha: "1234567", Part: WholeCommit{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a line of the body of a commit then returns nil", review: Review{Findings: []Finding{Must{At: []Place{Commit{Sha: "1234567", Part: BodyLine{Line: 1}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a late line and a line added since then returns nil", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}, FileLine{File: "b.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a line added since caused by a late line then returns an error naming its caused_by", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "b.go", Line: 1, Side: NewSide{}}}, CausedBy: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].caused_by is late`},
		{name: "when Judge with a must finding at a late line caused by a line added since then returns nil", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, CausedBy: []Place{FileLine{File: "b.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a late line that repeats one then returns nil", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsUndisputed(1)}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding added since then a late one then returns an error naming the second", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "b.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}, Must{At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[1].at is late`},
		{name: "when Judge with findings other than must then returns nil", review: Review{Findings: []Finding{Task{Title: "t"}, Imo{Alternative: "a"}, Nit{Fix: "f"}}}, wantErr: `<nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := lateness.Judge(tt.review)

			if !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
