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
		diff     string
		subjects string
		want     Extent
		wantErr  string
	}{
		{name: "when ParseExtent with nothing changed then returns no line and no commit", diff: "", subjects: "", want: Extent{lines: map[FileLine]struct{}{}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a file added then returns its lines on the new side", diff: "diff --git a/a.go b/a.go\nnew file mode 100644\nindex 0000000..1111111\n--- /dev/null\n+++ b/a.go\n@@ -0,0 +1,2 @@\n+package a\n+\n", subjects: "", want: Extent{lines: map[FileLine]struct{}{{File: "a.go", Line: 1, Side: NewSide{}}: {}, {File: "a.go", Line: 2, Side: NewSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a file deleted then returns its lines on the old side", diff: "--- a/a.go\n+++ /dev/null\n@@ -1,2 +0,0 @@\n-package a\n-\n", subjects: "", want: Extent{lines: map[FileLine]struct{}{{File: "a.go", Line: 1, Side: OldSide{}}: {}, {File: "a.go", Line: 2, Side: OldSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a line replaced then returns the removed line in the old file and the added line in the new", diff: "--- a/a.go\n+++ b/a.go\n@@ -3 +4 @@ func a() {\n-\treturn 1\n+\treturn 2\n", subjects: "", want: Extent{lines: map[FileLine]struct{}{{File: "a.go", Line: 3, Side: OldSide{}}: {}, {File: "a.go", Line: 4, Side: NewSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a removed line that reads as a file header then returns it in the file of its hunk", diff: "--- a/a.md\n+++ b/a.md\n@@ -1 +1 @@\n--- a/b.md\n+++ b/c.md\n", subjects: "", want: Extent{lines: map[FileLine]struct{}{{File: "a.md", Line: 1, Side: OldSide{}}: {}, {File: "a.md", Line: 1, Side: NewSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a line lacking its newline then returns the lines of the hunk", diff: "--- a/a.txt\n+++ b/a.txt\n@@ -1 +1,2 @@\n-a\n\\ No newline at end of file\n+a\n+b\n\\ No newline at end of file\n", subjects: "", want: Extent{lines: map[FileLine]struct{}{{File: "a.txt", Line: 1, Side: OldSide{}}: {}, {File: "a.txt", Line: 1, Side: NewSide{}}: {}, {File: "a.txt", Line: 2, Side: NewSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when ParseExtent with two files then returns the lines of each in its own file", diff: "--- a/a.go\n+++ b/a.go\n@@ -0,0 +1 @@\n+a\n--- a/b.go\n+++ b/b.go\n@@ -0,0 +1 @@\n+b\n", subjects: "", want: Extent{lines: map[FileLine]struct{}{{File: "a.go", Line: 1, Side: NewSide{}}: {}, {File: "b.go", Line: 1, Side: NewSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a quoted path then returns its lines in the unquoted file", diff: "--- /dev/null\n+++ \"b/caf\\303\\251 \\\"a\\\".txt\"\n@@ -0,0 +1 @@\n+a\n", subjects: "", want: Extent{lines: map[FileLine]struct{}{{File: "café \"a\".txt", Line: 1, Side: NewSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a path holding a space then returns its lines in the file without the tab git ends it with", diff: "--- /dev/null\n+++ b/a b.txt\t\n@@ -0,0 +1 @@\n+a\n", subjects: "", want: Extent{lines: map[FileLine]struct{}{{File: "a b.txt", Line: 1, Side: NewSide{}}: {}}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a binary file then returns no line of it", diff: "diff --git a/logo.png b/logo.png\nBinary files /dev/null and b/logo.png differ\n", subjects: "", want: Extent{lines: map[FileLine]struct{}{}}, wantErr: `<nil>`},
		{name: "when ParseExtent with commits then returns their hashes", diff: "", subjects: "1111111111111111111111111111111111111111 Add a\n2222222222222222222222222222222222222222 Add b\n", want: Extent{lines: map[FileLine]struct{}{}, commits: []CommitID{"1111111111111111111111111111111111111111", "2222222222222222222222222222222222222222"}}, wantErr: `<nil>`},
		{name: "when ParseExtent with a hunk header of one range then returns an error naming it", diff: "--- a/a.go\n+++ b/a.go\n@@ -1\n", subjects: "", want: Extent{}, wantErr: `the hunk header "@@ -1" of git diff has no ranges`},
		{name: "when ParseExtent with a hunk header lacking the old range then returns an error naming it", diff: "--- a/a.go\n+++ b/a.go\n@@ 1 +1 @@\n", subjects: "", want: Extent{}, wantErr: `the hunk header "@@ 1 +1 @@" of git diff has no range "-"`},
		{name: "when ParseExtent with a hunk header lacking the new range then returns an error naming it", diff: "--- a/a.go\n+++ b/a.go\n@@ -1 1 @@\n", subjects: "", want: Extent{}, wantErr: `the hunk header "@@ -1 1 @@" of git diff has no range "+"`},
		{name: "when ParseExtent with a hunk header starting at no number then returns an error naming it", diff: "--- a/a.go\n+++ b/a.go\n@@ -x +1 @@\n", subjects: "", want: Extent{}, wantErr: `the hunk header "@@ -x +1 @@" of git diff starts at no line: strconv.ParseUint: parsing "x": invalid syntax`},
		{name: "when ParseExtent with a hunk header counting no number then returns an error naming it", diff: "--- a/a.go\n+++ b/a.go\n@@ -1 +1,y @@\n", subjects: "", want: Extent{}, wantErr: `the hunk header "@@ -1 +1,y @@" of git diff counts no lines: strconv.ParseUint: parsing "y": invalid syntax`},
		{name: "when ParseExtent with a quoted path git cannot have written then returns an error naming it", diff: "--- /dev/null\n+++ \"b/a\n", subjects: "", want: Extent{}, wantErr: `the line "+++ \"b/a" of git diff names no path: invalid syntax`},
		{name: "when ParseExtent with a commit of no hash then returns an error naming it", diff: "", subjects: "xyz Add a\n", want: Extent{}, wantErr: `the line "xyz Add a\n" of git log names no commit: "xyz" is not a hex object id of 40 or 64 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseExtent(tt.diff, tt.subjects)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestExtentJudge(t *testing.T) {
	extent := Extent{
		lines: map[FileLine]struct{}{
			{File: "a.go", Line: 1, Side: NewSide{}}: {},
			{File: "a.go", Line: 2, Side: NewSide{}}: {},
			{File: "b.go", Line: 3, Side: OldSide{}}: {},
		},
		commits: []CommitID{"1234567890abcdef1234567890abcdef12345678"},
	}
	tests := []struct {
		name    string
		review  Review
		wantErr string
	}{
		{name: "when Judge with no finding then returns nil", review: Review{Findings: []Finding{}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at an added line then returns nil", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "a.go", Line: 2, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a removed line then returns nil", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "b.go", Line: 3, Side: OldSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a commit of the change by a prefix then returns nil", review: Review{Findings: []Finding{Must{At: []Place{Commit{Sha: "1234567", Part: WholeCommit{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a commit of the change by an uppercase prefix then returns nil", review: Review{Findings: []Finding{Must{At: []Place{Commit{Sha: "1234567890ABCDEF", Part: WholeCommit{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a commit of the change by a prefix of 4 characters then returns nil", review: Review{Findings: []Finding{Must{At: []Place{Commit{Sha: "1234", Part: WholeCommit{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a commit of the change by a prefix of 3 characters then returns an error naming its path", review: Review{Findings: []Finding{Must{At: []Place{Commit{Sha: "123", Part: WholeCommit{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].at[0] {"commit":"123"} is outside the change`},
		{name: "when Judge with a must finding at a commit of no characters then returns an error naming its path", review: Review{Findings: []Finding{Must{At: []Place{Commit{Sha: "", Part: WholeCommit{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].at[0] {"commit":""} is outside the change`},
		{name: "when Judge with a must finding at a line of the body of a commit of the change then returns nil", review: Review{Findings: []Finding{Must{At: []Place{Commit{Sha: "1234567890abcdef1234567890abcdef12345678", Part: BodyLine{Line: 4}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding at a line past the added lines then returns an error naming its path", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "a.go", Line: 3, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].at[0] {"file":"a.go","line":3} is outside the change`},
		{name: "when Judge with a must finding at a removed line on the new side then returns an error naming its path", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "b.go", Line: 3, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].at[0] {"file":"b.go","line":3} is outside the change`},
		{name: "when Judge with a must finding at an added line on the old side then returns an error naming its path", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "a.go", Line: 1, Side: OldSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].at[0] {"file":"a.go","line":1,"side":"old"} is outside the change`},
		{name: "when Judge with a must finding at a commit outside the change then returns an error naming its path", review: Review{Findings: []Finding{Must{At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].at[0] {"commit":"abcdef0"} is outside the change`},
		{name: "when Judge with a must finding at a line of the change and a line outside then returns an error naming the second", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}, FileLine{File: "c.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].at[1] {"file":"c.go","line":1} is outside the change`},
		{name: "when Judge with a must finding outside the change caused by a line of the change then returns nil", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "c.go", Line: 1, Side: NewSide{}}}, CausedBy: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when Judge with a must finding of the change caused by a line outside then returns an error naming the cause", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, CausedBy: []Place{FileLine{File: "a.go", Line: 2, Side: NewSide{}}, FileLine{File: "c.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[0].caused_by[1] {"file":"c.go","line":1} is outside the change`},
		{name: "when Judge with a must finding outside the change that repeats one then returns an error naming its path", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "c.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsUndisputed(1)}}}, wantErr: `findings[0].at[0] {"file":"c.go","line":1} is outside the change`},
		{name: "when Judge with a must finding of the change then one outside then returns an error naming the second", review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}, Must{At: []Place{FileLine{File: "c.go", Line: 1, Side: NewSide{}}}, Repeats: RepeatsNothing{}}}}, wantErr: `findings[1].at[0] {"file":"c.go","line":1} is outside the change`},
		{name: "when Judge with findings other than must then returns nil", review: Review{Findings: []Finding{Task{Title: "t"}, Imo{Alternative: "a"}, Nit{Fix: "f"}}}, wantErr: `<nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := extent.Judge(tt.review)

			if !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
