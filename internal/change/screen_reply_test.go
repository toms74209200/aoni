//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func TestParseReplies(t *testing.T) {
	tests := []struct {
		name    string
		copied  ScreenCopy
		open    []ListedThread
		marked  map[ScreenMark]LedgerRead
		want    []ScreenReply
		wantErr string
	}{
		{name: "when ParseReplies with a reply the screen does not show then returns it as a reply of the agent marked by its entry", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g"}}}}, marked: map[ScreenMark]LedgerRead{EntryShown{Thread: 1, Entry: 0}: Absent{}}, want: []ScreenReply{
			{Thread: 1, Mark: EntryShown{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "push-back: g", Author: "agent"}},
		}, wantErr: `<nil>`},
		{name: "when ParseReplies with a reply the screen shows then returns no reply", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g"}}}}, marked: map[ScreenMark]LedgerRead{EntryShown{Thread: 1, Entry: 0}: Present{}}, want: []ScreenReply{}, wantErr: `<nil>`},
		{name: "when ParseReplies with a reply the start of the screen preloaded and no mark of it then returns no reply", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}, Shown: map[EntryShown]bool{{Thread: 1, Entry: 0}: true}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g"}}}}, marked: map[ScreenMark]LedgerRead{EntryShown{Thread: 1, Entry: 0}: Absent{}}, want: []ScreenReply{}, wantErr: `<nil>`},
		{name: "when ParseReplies with an answer of the human the screen does not show then returns no reply", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, ThreadAnswer{Answer: "b"}}}}, marked: map[ScreenMark]LedgerRead{EntryShown{Thread: 1, Entry: 0}: Absent{}}, want: []ScreenReply{}, wantErr: `<nil>`},
		{name: "when ParseReplies with a reply in a thread the screen does not hold then returns no reply", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Ask{}, Grounds: "g"}}}}, marked: map[ScreenMark]LedgerRead{EntryShown{Thread: 1, Entry: 0}: Absent{}}, want: []ScreenReply{}, wantErr: `<nil>`},
		{name: "when ParseReplies with replies unshown after an answer in two threads then returns them in the order of the threads and entries", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1, "t2": 2}}, open: []ListedThread{
			{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g"}, ThreadAnswer{Answer: "b"}, Reply{Stance: Agree{}, Grounds: "h"}}},
			{ID: 2, At: Position{File: "g", Side: OldSide{}, Start: 2, End: 3}, Entries: Talk{Answer{Answer: "c"}, Reply{Stance: Ask{}, Grounds: "i"}}},
		}, marked: map[ScreenMark]LedgerRead{EntryShown{Thread: 1, Entry: 0}: Present{}, EntryShown{Thread: 1, Entry: 1}: Absent{}, EntryShown{Thread: 1, Entry: 2}: Absent{}, EntryShown{Thread: 2, Entry: 0}: Absent{}}, want: []ScreenReply{
			{Thread: 1, Mark: EntryShown{Thread: 1, Entry: 2}, Comment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "agree: h", Author: "agent"}},
			{Thread: 2, Mark: EntryShown{Thread: 2, Entry: 0}, Comment: ScreenComment{Type: "reply", FilePath: "g", Position: ScreenPosition{Side: OldSide{}, Start: 2, End: 3}, Body: "ask: i", Author: "agent"}},
		}, wantErr: `<nil>`},
		{name: "when ParseReplies with a reply that classifies the thread unshown then returns it and the message of aoni of its classification after it", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{}, ShiftRight: ShiftedRight{}}}}}}, marked: map[ScreenMark]LedgerRead{EntryShown{Thread: 1, Entry: 0}: Absent{}, EntryClassified{Thread: 1, Entry: 0}: Absent{}}, want: []ScreenReply{
			{Thread: 1, Mark: EntryShown{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "agree: g", Author: "agent"}},
			{Thread: 1, Mark: EntryClassified{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "read as must, shift right", Author: "aoni"}},
		}, wantErr: `<nil>`},
		{name: "when ParseReplies with an answer of the human that reads the thread unshown then returns the message of aoni of its severity alone", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}}}}}, marked: map[ScreenMark]LedgerRead{EntryClassified{Thread: 1, Entry: 0}: Absent{}}, want: []ScreenReply{
			{Thread: 1, Mark: EntryClassified{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "read as nit", Author: "aoni"}},
		}, wantErr: `<nil>`},
		{name: "when ParseReplies with a classification the screen shows then returns no reply", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: Unread{}, ShiftRight: NotShiftedRight{}}}}}}, marked: map[ScreenMark]LedgerRead{EntryClassified{Thread: 1, Entry: 0}: Present{}}, want: []ScreenReply{}, wantErr: `<nil>`},
		{name: "when ParseReplies with a classification the start of the screen preloaded then returns no reply", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}, Shown: map[EntryShown]bool{{Thread: 1, Entry: 0}: true}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: ReadAsImo{}, ShiftRight: Unmarked{}}}}}}, marked: map[ScreenMark]LedgerRead{EntryClassified{Thread: 1, Entry: 0}: Absent{}}, want: []ScreenReply{}, wantErr: `<nil>`},
		{name: "when ParseReplies with whether a reply is shown unreadable then returns an error", copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}}, open: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g"}}}}, marked: map[ScreenMark]LedgerRead{EntryShown{Thread: 1, Entry: 0}: Unreadable{Err: errors.New("permission denied")}}, wantErr: `cannot read whether the review screen shows the entry 0 of the thread 1 in the ledger: permission denied`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReplies(tt.copied, tt.open, func(mark ScreenMark) LedgerRead {
				return tt.marked[mark]
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestShownOnce(t *testing.T) {
	tests := []struct {
		name      string
		reply     ScreenReply
		unclaimed error
		adds      []error
		wantAdded []ScreenComment
		wantErrs  string
	}{
		{name: "when ShownOnce with the claim recorded then returns nil adding the reply after the claim", reply: ScreenReply{Thread: 1, Mark: EntryShown{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "push-back: g", Author: "agent"}}, adds: []error{nil}, wantAdded: []ScreenComment{{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "push-back: g", Author: "agent"}}, wantErrs: `[<nil>]`},
		{name: "when ShownOnce with two runs claiming the same reply then returns nil adding it once", reply: ScreenReply{Thread: 2, Mark: EntryShown{Thread: 2, Entry: 1}, Comment: ScreenComment{Type: "reply", FilePath: "g", Position: ScreenPosition{Side: OldSide{}, Start: 2, End: 3}, Body: "agree: h", Author: "agent"}}, adds: []error{nil, nil}, wantAdded: []ScreenComment{{Type: "reply", FilePath: "g", Position: ScreenPosition{Side: OldSide{}, Start: 2, End: 3}, Body: "agree: h", Author: "agent"}}, wantErrs: `[<nil> <nil>]`},
		{name: "when ShownOnce with a run failing between the claim and the add then returns its failure and nil to the next run adding nothing twice", reply: ScreenReply{Thread: 1, Mark: EntryShown{Thread: 1, Entry: 2}, Comment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "ask: i", Author: "agent"}}, adds: []error{errors.New("killed"), nil}, wantAdded: []ScreenComment{{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "ask: i", Author: "agent"}}, wantErrs: `[killed <nil>]`},
		{name: "when ShownOnce with the claim failed then returns an error adding nothing", reply: ScreenReply{Thread: 1, Mark: EntryShown{Thread: 1, Entry: 0}, Comment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "push-back: g", Author: "agent"}}, unclaimed: errors.New("permission denied"), adds: []error{nil}, wantAdded: nil, wantErrs: `[cannot record in the ledger that the review screen shows it: permission denied]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claimed, added, errs := []ScreenMark{}, []ScreenComment(nil), []error{}
			claim := func(shown ScreenMark) Recording {
				switch {
				case tt.unclaimed != nil:
					return RecordFailed{Err: tt.unclaimed}
				case slices.Contains(claimed, shown):
					return Preempted{}
				}
				claimed = append(claimed, shown)
				return Recorded{}
			}

			for _, outcome := range tt.adds {
				errs = append(errs, ShownOnce(claim, func(comment ScreenComment) error {
					added = append(added, comment)
					return outcome
				})(tt.reply))
			}

			if !reflect.DeepEqual(added, tt.wantAdded) || fmt.Sprint(errs) != tt.wantErrs {
				t.Errorf("got added %v, %v, want added %v, %v", added, errs, tt.wantAdded, tt.wantErrs)
			}
		})
	}
}
