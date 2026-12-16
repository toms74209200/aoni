//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParsePlacing(t *testing.T) {
	tests := []struct {
		name    string
		listing string
		copied  ScreenCopy
		open    []ListedThread
		replies []ScreenReply
		want    ScreenPlacing
		wantErr string
	}{
		{name: "when ParsePlacing with a reply to a thread alone at its place then returns the replies placed", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 1}}, {"id": "t2", "filePath": "f", "position": {"side": "new", "line": {"start": 1, "end": 2}}}]}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2}}, open: []ListedThread{{ID: 1}, {ID: 2}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", Body: "push-back: g"}}}, want: RepliesPlaced{Replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", Body: "push-back: g"}}}}, wantErr: `<nil>`},
		{name: "when ParsePlacing with no reply and every open thread on the screen then returns no reply placed", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 1}}, {"id": "t2", "filePath": "f", "position": {"side": "new", "line": 1}}]}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2}}, open: []ListedThread{{ID: 1}, {ID: 2}}, replies: []ScreenReply{}, want: RepliesPlaced{Replies: []ScreenReply{}}, wantErr: `<nil>`},
		{name: "when ParsePlacing with an open thread not on the screen then returns a restart naming it", listing: `{"threads": []}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{}}, open: []ListedThread{{ID: 1}}, replies: []ScreenReply{}, want: ScreenRestart{Threads: []ThreadID{1}}, wantErr: `<nil>`},
		{name: "when ParsePlacing with a reply to a thread sharing its file, side and lines with another on the screen then returns a restart naming it", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "old", "line": {"start": 1, "end": 2}}}, {"id": "t2", "filePath": "f", "position": {"side": "old", "line": {"start": 1, "end": 2}}}]}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2}}, open: []ListedThread{{ID: 1}, {ID: 2}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}, {Shown: EntryShown{Thread: 1, Entry: 2}}}, want: ScreenRestart{Threads: []ThreadID{1}}, wantErr: `<nil>`},
		{name: "when ParsePlacing with a reply to a thread sharing its place with a thread on the screen that is not open then returns a restart naming it", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 3}}, {"id": "t9", "filePath": "f", "position": {"side": "new", "line": 3}}]}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}, want: ScreenRestart{Threads: []ThreadID{1}}, wantErr: `<nil>`},
		{name: "when ParsePlacing with a reply to a thread at the same lines of another file or side then returns the replies placed", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 1}}, {"id": "t2", "filePath": "g", "position": {"side": "new", "line": 1}}, {"id": "t3", "filePath": "f", "position": {"side": "old", "line": 1}}]}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2, "t3": 3}}, open: []ListedThread{{ID: 1}, {ID: 2}, {ID: 3}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}, want: RepliesPlaced{Replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}}, wantErr: `<nil>`},
		{name: "when ParsePlacing with an open thread not on the screen and a reply sharing its place then returns a restart naming both", listing: `{"threads": [{"id": "t2", "filePath": "f", "position": {"side": "new", "line": 1}}, {"id": "t3", "filePath": "f", "position": {"side": "new", "line": 1}}]}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t2": 2, "t3": 3}}, open: []ListedThread{{ID: 1}, {ID: 2}, {ID: 3}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 3, Entry: 0}}}, want: ScreenRestart{Threads: []ThreadID{1, 3}}, wantErr: `<nil>`},
		{name: "when ParsePlacing with a listing that is not JSON then returns an error", listing: `not json`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{}}, open: []ListedThread{}, replies: []ScreenReply{}, wantErr: `the review screen gave no JSON of its threads: invalid character 'o' in literal null (expecting 'u')`},
		{name: "when ParsePlacing with a thread on no lines then returns an error", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": "x"}}]}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1}}, replies: []ScreenReply{}, wantErr: `the review screen gives the thread t1 on no lines: "x"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePlacing([]byte(tt.listing), tt.copied, tt.open, tt.replies)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
