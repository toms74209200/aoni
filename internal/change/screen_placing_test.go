//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestParsePlacing(t *testing.T) {
	tests := []struct {
		name    string
		listing ScreenListing
		copied  ScreenCopy
		open    []ListedThread
		replies []ScreenReply
		want    ScreenPlacing
	}{
		{name: "when ParsePlacing with a reply to a thread alone at its place then returns the replies placed", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}}, {ID: "t2", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 2}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2}}, open: []ListedThread{{ID: 1}, {ID: 2}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", Body: "push-back: g"}}}, want: RepliesPlaced{Replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", Body: "push-back: g"}}}}},
		{name: "when ParsePlacing with no reply and every open thread on the screen then returns no reply placed", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}}, {ID: "t2", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2}}, open: []ListedThread{{ID: 1}, {ID: 2}}, replies: []ScreenReply{}, want: RepliesPlaced{Replies: []ScreenReply{}}},
		{name: "when ParsePlacing with an open thread not on the screen then returns a restart naming it", listing: ScreenListing{Threads: []ScreenThread{}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{}}, open: []ListedThread{{ID: 1}}, replies: []ScreenReply{}, want: ScreenRestart{Threads: []ThreadID{1}}},
		{name: "when ParsePlacing with a reply to a thread sharing its file, side and lines with another on the screen then returns a restart naming it", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: OldSide{}, Start: 1, End: 2}}}, {ID: "t2", Place: KnownPlace{At: Position{File: "f", Side: OldSide{}, Start: 1, End: 2}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2}}, open: []ListedThread{{ID: 1}, {ID: 2}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}, {Shown: EntryShown{Thread: 1, Entry: 2}}}, want: ScreenRestart{Threads: []ThreadID{1}}},
		{name: "when ParsePlacing with a reply to a thread sharing its place with a thread on the screen that is not open then returns a restart naming it", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 3, End: 3}}}, {ID: "t9", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 3, End: 3}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}, want: ScreenRestart{Threads: []ThreadID{1}}},
		{name: "when ParsePlacing with a reply to a thread at the same lines of another file or side then returns the replies placed", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}}, {ID: "t2", Place: KnownPlace{At: Position{File: "g", Side: NewSide{}, Start: 1, End: 1}}}, {ID: "t3", Place: KnownPlace{At: Position{File: "f", Side: OldSide{}, Start: 1, End: 1}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2, "t3": 3}}, open: []ListedThread{{ID: 1}, {ID: 2}, {ID: 3}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}, want: RepliesPlaced{Replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}}},
		{name: "when ParsePlacing with an open thread not on the screen and a reply sharing its place then returns a restart naming both", listing: ScreenListing{Threads: []ScreenThread{{ID: "t2", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}}, {ID: "t3", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t2": 2, "t3": 3}}, open: []ListedThread{{ID: 1}, {ID: 2}, {ID: 3}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 3, Entry: 0}}}, want: ScreenRestart{Threads: []ThreadID{1, 3}}},
		{name: "when ParsePlacing with a reply to a thread sharing its place with two others on the screen then returns a restart naming it once", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 2, End: 2}}}, {ID: "t2", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 2, End: 2}}}, {ID: "t3", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 2, End: 2}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2, "t3": 3}}, open: []ListedThread{{ID: 1}, {ID: 2}, {ID: 3}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}, want: ScreenRestart{Threads: []ThreadID{1}}},
		{name: "when ParsePlacing with a reply to a thread on an unknown place beside another on the same unknown place then returns the replies placed", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: UnknownPlace{Reason: `at.side "both" is neither "old" nor "new"`}}, {ID: "t2", Place: UnknownPlace{Reason: `at.side "both" is neither "old" nor "new"`}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2}}, open: []ListedThread{{ID: 1}, {ID: 2}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}, want: RepliesPlaced{Replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}}},
		{name: "when ParsePlacing with a reply to a thread on the place of a note untouched then returns the replies placed", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Touch: Untouched{}}, {ID: "t2", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Touch: Untouched{}}}}, copied: ScreenCopy{Notes: map[ScreenID]bool{"t1": true}, Threads: map[ScreenID]ThreadID{"t2": 1}}, open: []ListedThread{{ID: 1}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}, want: RepliesPlaced{Replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}}},
		{name: "when ParsePlacing with a reply to a thread on the place of a note touched then returns a restart naming it", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Touch: Touched{}}, {ID: "t2", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Touch: Untouched{}}}}, copied: ScreenCopy{Notes: map[ScreenID]bool{"t1": true}, Threads: map[ScreenID]ThreadID{"t2": 1}}, open: []ListedThread{{ID: 1}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}, want: ScreenRestart{Threads: []ThreadID{1}}},
		{name: "when ParsePlacing with a reply to a thread on the place of another thread untouched then returns a restart naming it", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Touch: Untouched{}}, {ID: "t2", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Touch: Untouched{}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 2, "t2": 1}}, open: []ListedThread{{ID: 1}, {ID: 2}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}, want: ScreenRestart{Threads: []ThreadID{1}}},
		{name: "when ParsePlacing with a reply to a thread gone from the screen then returns the replies placed", listing: ScreenListing{Threads: []ScreenThread{{ID: "t2"}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2}}, open: []ListedThread{{ID: 1}, {ID: 2}}, replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}, want: RepliesPlaced{Replies: []ScreenReply{{Shown: EntryShown{Thread: 1, Entry: 0}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParsePlacing(tt.listing, tt.copied, tt.open, tt.replies)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
