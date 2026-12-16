//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseScreenListing(t *testing.T) {
	tests := []struct {
		name    string
		listing string
		want    ScreenListing
		wantErr string
	}{
		{name: "when ParseScreenListing with no thread then returns no thread", listing: `{"version": 0, "threads": []}`, want: ScreenListing{Threads: []ScreenThread{}}, wantErr: `<nil>`},
		{name: "when ParseScreenListing with a thread on a line then returns it starting and ending at the line with its messages", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 3}, "messages": [{"id": "m1", "body": "a"}, {"id": "m2", "body": "b", "author": "agent"}]}]}`, want: ScreenListing{Threads: []ScreenThread{
			{ID: "t1", Place: ScreenPlace{File: "f", Side: "new", Start: 3, End: 3}, Messages: []ScreenMessage{{ID: "m1", Body: "a"}, {ID: "m2", Body: "b", Author: "agent"}}},
		}}, wantErr: `<nil>`},
		{name: "when ParseScreenListing with a thread on a range then returns it on the range", listing: `{"threads": [{"id": "t1", "filePath": "g", "position": {"side": "old", "line": {"start": 1, "end": 2}}, "messages": []}]}`, want: ScreenListing{Threads: []ScreenThread{
			{ID: "t1", Place: ScreenPlace{File: "g", Side: "old", Start: 1, End: 2}, Messages: []ScreenMessage{}},
		}}, wantErr: `<nil>`},
		{name: "when ParseScreenListing with a listing that is not JSON then returns an error", listing: `not json`, wantErr: `the review screen gave no JSON of its threads: invalid character 'o' in literal null (expecting 'u')`},
		{name: "when ParseScreenListing with a thread on no lines then returns an error", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": "x"}}]}`, wantErr: `the review screen gives the thread t1 on no lines: "x"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseScreenListing([]byte(tt.listing))

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
