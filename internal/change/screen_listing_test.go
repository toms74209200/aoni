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
			{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 3, End: 3}}, Touch: Touched{}, Messages: []ScreenMessage{{ID: "m1", Body: "a"}, {ID: "m2", Body: "b", Author: "agent"}}},
		}}, wantErr: `<nil>`},
		{name: "when ParseScreenListing with a thread on a range then returns it on the range", listing: `{"threads": [{"id": "t1", "filePath": "g", "position": {"side": "old", "line": {"start": 1, "end": 2}}, "messages": []}]}`, want: ScreenListing{Threads: []ScreenThread{
			{ID: "t1", Place: KnownPlace{At: Position{File: "g", Side: OldSide{}, Start: 1, End: 2}}, Touch: Touched{}, Messages: []ScreenMessage{}},
		}}, wantErr: `<nil>`},
		{name: "when ParseScreenListing with a thread on a side neither old nor new then returns it on an unknown place naming the side", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "both", "line": 1}, "messages": []}]}`, want: ScreenListing{Threads: []ScreenThread{
			{ID: "t1", Place: UnknownPlace{Reason: `at.side "both" is neither "old" nor "new"`}, Touch: Touched{}, Messages: []ScreenMessage{}},
		}}, wantErr: `<nil>`},
		{name: "when ParseScreenListing with a thread in no file then returns it on an unknown place", listing: `{"threads": [{"id": "t1", "position": {"side": "new", "line": 1}, "messages": []}]}`, want: ScreenListing{Threads: []ScreenThread{
			{ID: "t1", Place: UnknownPlace{Reason: `at lacks "file"`}, Touch: Touched{}, Messages: []ScreenMessage{}},
		}}, wantErr: `<nil>`},
		{name: "when ParseScreenListing with a thread on a range ending before its start then returns it on an unknown place", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": {"start": 2, "end": 1}}, "messages": []}]}`, want: ScreenListing{Threads: []ScreenThread{
			{ID: "t1", Place: UnknownPlace{Reason: `at.end 1 is before at.start 2`}, Touch: Touched{}, Messages: []ScreenMessage{}},
		}}, wantErr: `<nil>`},
		{name: "when ParseScreenListing with a thread of one message updated when created then returns it untouched", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 1}, "messages": [{"id": "m1", "body": "a", "author": "aoni"}], "createdAt": "2026-12-16T09:00:00.000Z", "updatedAt": "2026-12-16T09:00:00.000Z"}]}`, want: ScreenListing{Threads: []ScreenThread{
			{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Touch: Untouched{}, Messages: []ScreenMessage{{ID: "m1", Body: "a", Author: "aoni"}}},
		}}, wantErr: `<nil>`},
		{name: "when ParseScreenListing with a thread of one message updated after it was created then returns it touched", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 1}, "messages": [{"id": "m1", "body": "b", "author": "aoni"}], "createdAt": "2026-12-16T09:00:00.000Z", "updatedAt": "2026-12-16T09:05:00.000Z"}]}`, want: ScreenListing{Threads: []ScreenThread{
			{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Touch: Touched{}, Messages: []ScreenMessage{{ID: "m1", Body: "b", Author: "aoni"}}},
		}}, wantErr: `<nil>`},
		{name: "when ParseScreenListing with a thread of two messages updated when created then returns it touched", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 1}, "messages": [{"id": "m1", "body": "a", "author": "aoni"}, {"id": "m2", "body": "c"}], "createdAt": "2026-12-16T09:00:00.000Z", "updatedAt": "2026-12-16T09:00:00.000Z"}]}`, want: ScreenListing{Threads: []ScreenThread{
			{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Touch: Touched{}, Messages: []ScreenMessage{{ID: "m1", Body: "a", Author: "aoni"}, {ID: "m2", Body: "c"}}},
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
