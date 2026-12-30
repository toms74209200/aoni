//go:build small

package change

import (
	"fmt"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseChangedLines(t *testing.T) {
	tests := []struct {
		name    string
		numstat string
		want    ChangedLines
		wantErr string
	}{
		{name: "when ParseChangedLines with nothing changed then returns no line", numstat: "", want: ChangedLines{}, wantErr: `<nil>`},
		{name: "when ParseChangedLines with one file added then returns its lines", numstat: "100\t0\tadd-greeting.txt\n", want: ChangedLines{Added: 100}, wantErr: `<nil>`},
		{name: "when ParseChangedLines with files added and deleted then returns the lines of both sides apart", numstat: "3\t2\tgreeting.go\n0\t7\told.go\n", want: ChangedLines{Added: 3, Deleted: 9}, wantErr: `<nil>`},
		{name: "when ParseChangedLines with a binary file then returns the lines of the others", numstat: "-\t-\tlogo.png\n4\t1\tgreeting.go\n", want: ChangedLines{Added: 4, Deleted: 1}, wantErr: `<nil>`},
		{name: "when ParseChangedLines with a renamed file then returns its lines", numstat: "1\t1\t{old => new}/greeting.go\n", want: ChangedLines{Added: 1, Deleted: 1}, wantErr: `<nil>`},
		{name: "when ParseChangedLines with a last line lacking its newline then returns its lines", numstat: "2\t0\tgreeting.go", want: ChangedLines{Added: 2}, wantErr: `<nil>`},
		{name: "when ParseChangedLines with a line of no path then returns an error naming it", numstat: "2\t0\n", want: ChangedLines{}, wantErr: `the line "2\t0\n" of git diff --numstat has no path`},
		{name: "when ParseChangedLines with a count that is not a number then returns an error naming the line", numstat: "two\t0\tgreeting.go\n", want: ChangedLines{}, wantErr: `the line "two\t0\tgreeting.go\n" of git diff --numstat counts no lines: strconv.ParseUint: parsing "two": invalid syntax`},
		{name: "when ParseChangedLines with a negative count then returns an error naming the line", numstat: "1\t-1\tgreeting.go\n", want: ChangedLines{}, wantErr: `the line "1\t-1\tgreeting.go\n" of git diff --numstat counts no lines: strconv.ParseUint: parsing "-1": invalid syntax`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseChangedLines(tt.numstat)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseChangedLinesProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseChangedLines with any paths then returns the sums of the lines added and of those deleted", property: func(files []struct {
			Added   uint16
			Deleted uint16
			Path    string
		}) bool {
			var numstat strings.Builder
			want := ChangedLines{}
			for _, file := range files {
				fmt.Fprintf(&numstat, "%d\t%d\t%s\n", file.Added, file.Deleted, strings.ReplaceAll(file.Path, "\n", " "))
				want.Added += Tally(file.Added)
				want.Deleted += Tally(file.Deleted)
			}
			got, err := ParseChangedLines(numstat.String())
			return got == want && err == nil
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
