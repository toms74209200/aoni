//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseLines(t *testing.T) {
	tests := []struct {
		name    string
		diff    string
		want    Lines
		wantErr string
	}{
		{name: "when parseLines with nothing changed then returns no line", diff: "", want: Lines{}, wantErr: `<nil>`},
		{name: "when parseLines with a file added then returns its lines on the new side", diff: "diff --git a/a.go b/a.go\nnew file mode 100644\nindex 0000000..1111111\n--- /dev/null\n+++ b/a.go\n@@ -0,0 +1,2 @@\n+package a\n+\n", want: Lines{{File: "a.go", Line: 1, Side: NewSide{}}: {}, {File: "a.go", Line: 2, Side: NewSide{}}: {}}, wantErr: `<nil>`},
		{name: "when parseLines with a file deleted then returns its lines on the old side", diff: "--- a/a.go\n+++ /dev/null\n@@ -1,2 +0,0 @@\n-package a\n-\n", want: Lines{{File: "a.go", Line: 1, Side: OldSide{}}: {}, {File: "a.go", Line: 2, Side: OldSide{}}: {}}, wantErr: `<nil>`},
		{name: "when parseLines with a line replaced then returns the removed line in the old file and the added line in the new", diff: "--- a/a.go\n+++ b/a.go\n@@ -3 +4 @@ func a() {\n-\treturn 1\n+\treturn 2\n", want: Lines{{File: "a.go", Line: 3, Side: OldSide{}}: {}, {File: "a.go", Line: 4, Side: NewSide{}}: {}}, wantErr: `<nil>`},
		{name: "when parseLines with a removed line that reads as a file header then returns it in the file of its hunk", diff: "--- a/a.md\n+++ b/a.md\n@@ -1 +1 @@\n--- a/b.md\n+++ b/c.md\n", want: Lines{{File: "a.md", Line: 1, Side: OldSide{}}: {}, {File: "a.md", Line: 1, Side: NewSide{}}: {}}, wantErr: `<nil>`},
		{name: "when parseLines with a line lacking its newline then returns the lines of the hunk", diff: "--- a/a.txt\n+++ b/a.txt\n@@ -1 +1,2 @@\n-a\n\\ No newline at end of file\n+a\n+b\n\\ No newline at end of file\n", want: Lines{{File: "a.txt", Line: 1, Side: OldSide{}}: {}, {File: "a.txt", Line: 1, Side: NewSide{}}: {}, {File: "a.txt", Line: 2, Side: NewSide{}}: {}}, wantErr: `<nil>`},
		{name: "when parseLines with two files then returns the lines of each in its own file", diff: "--- a/a.go\n+++ b/a.go\n@@ -0,0 +1 @@\n+a\n--- a/b.go\n+++ b/b.go\n@@ -0,0 +1 @@\n+b\n", want: Lines{{File: "a.go", Line: 1, Side: NewSide{}}: {}, {File: "b.go", Line: 1, Side: NewSide{}}: {}}, wantErr: `<nil>`},
		{name: "when parseLines with a quoted path then returns its lines in the unquoted file", diff: "--- /dev/null\n+++ \"b/caf\\303\\251 \\\"a\\\".txt\"\n@@ -0,0 +1 @@\n+a\n", want: Lines{{File: "café \"a\".txt", Line: 1, Side: NewSide{}}: {}}, wantErr: `<nil>`},
		{name: "when parseLines with a path holding a space then returns its lines in the file without the tab git ends it with", diff: "--- /dev/null\n+++ b/a b.txt\t\n@@ -0,0 +1 @@\n+a\n", want: Lines{{File: "a b.txt", Line: 1, Side: NewSide{}}: {}}, wantErr: `<nil>`},
		{name: "when parseLines with a binary file then returns no line of it", diff: "diff --git a/logo.png b/logo.png\nBinary files /dev/null and b/logo.png differ\n", want: Lines{}, wantErr: `<nil>`},
		{name: "when parseLines with a hunk header of one range then returns an error naming it", diff: "--- a/a.go\n+++ b/a.go\n@@ -1\n", want: nil, wantErr: `the hunk header "@@ -1" of git diff has no ranges`},
		{name: "when parseLines with a hunk header lacking the old range then returns an error naming it", diff: "--- a/a.go\n+++ b/a.go\n@@ 1 +1 @@\n", want: nil, wantErr: `the hunk header "@@ 1 +1 @@" of git diff has no range "-"`},
		{name: "when parseLines with a hunk header lacking the new range then returns an error naming it", diff: "--- a/a.go\n+++ b/a.go\n@@ -1 1 @@\n", want: nil, wantErr: `the hunk header "@@ -1 1 @@" of git diff has no range "+"`},
		{name: "when parseLines with a hunk header starting at no number then returns an error naming it", diff: "--- a/a.go\n+++ b/a.go\n@@ -x +1 @@\n", want: nil, wantErr: `the hunk header "@@ -x +1 @@" of git diff starts at no line: strconv.ParseUint: parsing "x": invalid syntax`},
		{name: "when parseLines with a hunk header counting no number then returns an error naming it", diff: "--- a/a.go\n+++ b/a.go\n@@ -1 +1,y @@\n", want: nil, wantErr: `the hunk header "@@ -1 +1,y @@" of git diff counts no lines: strconv.ParseUint: parsing "y": invalid syntax`},
		{name: "when parseLines with a quoted path git cannot have written then returns an error naming it", diff: "--- /dev/null\n+++ \"b/a\n", want: nil, wantErr: `the line "+++ \"b/a" of git diff names no path: invalid syntax`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseLines(tt.diff)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
