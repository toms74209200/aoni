//go:build small

package change

import (
	"fmt"
	"testing"
)

func TestFileLineMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		place   FileLine
		want    string
		wantErr string
	}{
		{name: "when MarshalJSON with a line on the new side then returns its file and line", place: FileLine{File: "a.go", Line: 3, Side: NewSide{}}, want: `{"file":"a.go","line":3}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a line on the old side then returns it with the old side", place: FileLine{File: "a.go", Line: 3, Side: OldSide{}}, want: `{"file":"a.go","line":3,"side":"old"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a line on no side then returns an error", place: FileLine{File: "a.go", Line: 3}, want: ``, wantErr: `the line 3 of "a.go" is on no side: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.place.MarshalJSON()

			if string(got) != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestCommitMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		place   Commit
		want    string
		wantErr string
	}{
		{name: "when MarshalJSON with a whole commit then returns its sha", place: Commit{Sha: "abc", Part: WholeCommit{}}, want: `{"commit":"abc"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a line of a commit message then returns it with the body line", place: Commit{Sha: "abc", Part: BodyLine{Line: 2}}, want: `{"commit":"abc","body-line":2}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a commit of no part then returns an error", place: Commit{Sha: "abc"}, want: ``, wantErr: `the commit "abc" has no part: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.place.MarshalJSON()

			if string(got) != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
