//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseReplies(t *testing.T) {
	tests := []struct {
		name    string
		copied  ScreenCopy
		open    []ListedThread
		shown   map[ThreadID]map[EntryIndex]LedgerRead
		want    []ScreenReply
		wantErr string
	}{
		{name: "when ParseReplies with a reply the screen does not show then returns it as a reply of the agent marked by its entry", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g"}}}}, shown: map[ThreadID]map[EntryIndex]LedgerRead{1: {0: Absent{}}}, want: []ScreenReply{
			{Shown: EntryShown{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "push-back: g", Author: "agent"}},
		}, wantErr: `<nil>`},
		{name: "when ParseReplies with a reply the screen shows then returns no reply", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g"}}}}, shown: map[ThreadID]map[EntryIndex]LedgerRead{1: {0: Present{}}}, want: []ScreenReply{}, wantErr: `<nil>`},
		{name: "when ParseReplies with an answer of the human the screen does not show then returns no reply", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, ThreadAnswer{Answer: "b"}}}}, shown: map[ThreadID]map[EntryIndex]LedgerRead{1: {0: Absent{}}}, want: []ScreenReply{}, wantErr: `<nil>`},
		{name: "when ParseReplies with a reply in a thread the screen does not hold then returns no reply", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Ask{}, Grounds: "g"}}}}, shown: map[ThreadID]map[EntryIndex]LedgerRead{1: {0: Absent{}}}, want: []ScreenReply{}, wantErr: `<nil>`},
		{name: "when ParseReplies with replies unshown after an answer in two threads then returns them in the order of the threads and entries", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2}}, open: []ListedThread{
			{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g"}, ThreadAnswer{Answer: "b"}, Reply{Stance: Agree{}, Grounds: "h"}}},
			{ID: 2, At: Position{File: "g", Side: OldSide{}, Start: 2, End: 3}, Entries: Talk{Answer{Answer: "c"}, Reply{Stance: Ask{}, Grounds: "i"}}},
		}, shown: map[ThreadID]map[EntryIndex]LedgerRead{1: {0: Present{}, 1: Absent{}, 2: Absent{}}, 2: {0: Absent{}}}, want: []ScreenReply{
			{Shown: EntryShown{Thread: 1, Entry: 2}, Comment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "agree: h", Author: "agent"}},
			{Shown: EntryShown{Thread: 2, Entry: 0}, Comment: ScreenComment{Type: "reply", FilePath: "g", Position: ScreenPosition{Side: OldSide{}, Start: 2, End: 3}, Body: "ask: i", Author: "agent"}},
		}, wantErr: `<nil>`},
		{name: "when ParseReplies with whether a reply is shown unreadable then returns an error", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g"}}}}, shown: map[ThreadID]map[EntryIndex]LedgerRead{1: {0: Unreadable{Err: errors.New("permission denied")}}}, wantErr: `cannot read whether the review screen shows the entry 0 of the thread 1 in the ledger: permission denied`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReplies(tt.copied, tt.open, func(thread ThreadID, entry EntryIndex) LedgerRead {
				return tt.shown[thread][entry]
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
