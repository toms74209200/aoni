//go:build small

package change

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseThreads(t *testing.T) {
	tests := []struct {
		name     string
		review   ReviewIndex
		saw      Saw
		opened   Count
		comments map[ThreadID]LedgerRead
		said     map[ThreadID][]LedgerRead
		counted  map[ThreadID]Count
		filed    map[ThreadID]LedgerRead
		want     Verdict
		wantErr  error
	}{
		{name: "when ParseThreads with no thread then returns Clean of the review with no thread settled", review: 2, saw: Unkept{}, opened: Counted{}, want: Clean{Review: 2, Saw: Unkept{}, Threads: SettledThreads{Discussions: Discussions{}}}},
		{name: "when ParseThreads with a comment alone then returns Clean with the thread open", review: 1, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":2}}`)}}, want: Clean{Review: 1, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: OpenThreads{Discussions: Discussions{OpenThread{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 2}}, Entries: []Entry{}}}}}},
		{name: "when ParseThreads with a reply and an answer after the comment then returns the thread open with them in order", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"old","start":3,"end":3}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"b"}`)}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: OpenThreads{Discussions: Discussions{OpenThread{Comment: Comment{Answer: "a", At: Position{File: "f", Side: OldSide{}, Start: 3, End: 3}}, Entries: []Entry{Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}}}},
		{name: "when ParseThreads with the only thread resolved after an agreeing reply then returns Fixing", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Fixing{Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}},
		{name: "when ParseThreads with the only thread resolved after a reply that asks then returns Clean with the thread resolved", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"ask","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{ResolvedThread{Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}},
		{name: "when ParseThreads with the only thread resolved with no reply then returns Clean with the thread resolved", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{ResolvedThread{Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}},
		{name: "when ParseThreads with a thread resolved after an agreement and a later push-back then returns Clean with the thread resolved", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"b"}`)}, Present{Content: []byte(`{"stance":"push-back","grounds":"h"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{ResolvedThread{Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}},
		{name: "when ParseThreads with a thread to fix beside an open one then returns Clean with the threads open", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 2}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, 2: Present{Content: []byte(`{"answer":"c","at":{"file":"g","side":"old","start":2,"end":4}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: OpenThreads{Discussions: Discussions{ThreadToFix{Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, OpenThread{Comment: Comment{Answer: "c", At: Position{File: "g", Side: OldSide{}, Start: 2, End: 4}}, Entries: []Entry{}}}}}},
		{name: "when ParseThreads with a thread to fix beside one resolved then returns Fixing", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 2}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, 2: Present{Content: []byte(`{"answer":"c","at":{"file":"g","side":"old","start":2,"end":4}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}, 2: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Fixing{Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}},
		{name: "when ParseThreads with a thread resolved after a reply read as must then returns it resolved as must", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"must","shift-right":true}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{ResolvedThread{Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: ShiftedRight{}}}}}}},
		{name: "when ParseThreads with a resolution that corrects the reply then returns the thread resolved as corrected", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"ask","grounds":"g","severity":"must","shift-right":true}`)}, Present{Content: []byte(`{"answer":"b","severity":"imo"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve","shift-right":false}`)}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{ResolvedThread{Classification: Classification{Severity: ReadAsImo{}, ShiftRight: NotShiftedRight{}}}}}}},
		{name: "when ParseThreads with a thread to fix read as nit beside an open one then returns the thread to fix as nit", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 2}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, 2: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"agree","grounds":"g","severity":"nit"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: OpenThreads{Discussions: Discussions{ThreadToFix{Classification: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}}, OpenThread{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Entries: Talk{}}}}}},
		{name: "when ParseThreads with threads that cannot be counted then returns the error", review: 3, opened: Uncountable{Err: errors.New("permission denied")}, wantErr: errors.New("cannot count the threads of the review 3 in the ledger: permission denied")},
		{name: "when ParseThreads with a thread counted but absent then returns an error", review: 1, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Absent{}}, wantErr: errors.New("the ledger is broken: it counts 1 threads of the review 1 but holds no thread 1")},
		{name: "when ParseThreads with a thread that cannot be read then returns the error", review: 1, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Unreadable{Err: errors.New("permission denied")}}, wantErr: errors.New("cannot read the thread 1 of the review 1 in the ledger: permission denied")},
		{name: "when ParseThreads with a thread not read then returns an error", review: 1, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{}, wantErr: errors.New("the thread 1 of the review 1 in the ledger was not read: <nil>")},
		{name: "when ParseThreads with a comment that does not parse then returns an error", review: 1, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a"}`)}}, wantErr: errors.New(`the ledger is broken: the thread 1 of the review 1: the comment lacks "at"`)},
		{name: "when ParseThreads with a thread whose entries cannot be counted then returns the error", review: 1, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, counted: map[ThreadID]Count{1: Uncountable{Err: errors.New("permission denied")}}, wantErr: errors.New("cannot count the entries of the thread 1 of the review 1 in the ledger: permission denied")},
		{name: "when ParseThreads with an entry counted but absent then returns an error", review: 1, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Absent{}}}, wantErr: errors.New("the ledger is broken: it counts 1 entries of the thread 1 of the review 1 but holds no entry 0")},
		{name: "when ParseThreads with an entry that cannot be read then returns the error", review: 1, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Unreadable{Err: errors.New("permission denied")}}}, wantErr: errors.New("cannot read the entry 0 of the thread 1 of the review 1 in the ledger: permission denied")},
		{name: "when ParseThreads with an entry not read then returns an error", review: 1, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {nil}}, wantErr: errors.New("the entry 0 of the thread 1 of the review 1 in the ledger was not read: <nil>")},
		{name: "when ParseThreads with an entry that does not parse then returns an error", review: 1, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"understood","grounds":"g"}`)}}}, wantErr: errors.New(`the ledger is broken: the entry 0 of the thread 1 of the review 1: stance "understood" is none of "agree", "push-back" and "ask"`)},
		{name: "when ParseThreads with an entry after the resolution then returns an error", review: 1, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}, Present{Content: []byte(`{"answer":"b"}`)}}}, wantErr: errors.New("the ledger is broken: it records 1 entries of the thread 1 of the review 1 after its resolution")},
		{name: "when ParseThreads with a thread resolved after a reply read as task and not filed then returns Clean with the task to file", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, filed: map[ThreadID]LedgerRead{1: Absent{}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: UnfiledThreads{Discussions: Discussions{TaskToFile{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Entries: Talk{Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}, Resolution: Resolve{Answer: "r", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}}}},
		{name: "when ParseThreads with a thread to fix read as task and not filed then returns Clean with the task to file in place of Fixing", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve","severity":"task"}`)}}}, filed: map[ThreadID]LedgerRead{1: Absent{}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: UnfiledThreads{Discussions: Discussions{TaskToFile{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Entries: Talk{Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}, Resolution: Resolve{Answer: "r", Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}, Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}}}},
		{name: "when ParseThreads with a thread to fix read as task and filed then returns Fixing", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"agree","grounds":"g","severity":"task"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, filed: map[ThreadID]LedgerRead{1: Present{Content: []byte{}}}, want: Fixing{Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}},
		{name: "when ParseThreads with a thread read as task that the human resolves as nit then returns it resolved as nit", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve","severity":"nit"}`)}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{ResolvedThread{Classification: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}}}}}},
		{name: "when ParseThreads with a thread resolved after a push-back read as task and filed then returns Clean with the task filed", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, filed: map[ThreadID]LedgerRead{1: Present{Content: []byte{}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{FiledTask{Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}}}},
		{name: "when ParseThreads with a thread resolved after an ask read as task and filed then returns Clean with the task filed", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"ask","grounds":"g","severity":"task"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, filed: map[ThreadID]LedgerRead{1: Present{Content: []byte{}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{FiledTask{Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}}}},
		{name: "when ParseThreads with a thread resolved as task with no reply and filed then returns Clean with the task filed", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"answer":"r","choice":"resolve","severity":"task"}`)}}}, filed: map[ThreadID]LedgerRead{1: Present{Content: []byte{}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{FiledTask{Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}}}},
		{name: "when ParseThreads with a task filed to fix beside an open one then returns Clean with the task filed to fix", review: 0, saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, opened: Counted{Entries: 2}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, 2: Present{Content: []byte(`{"answer":"c","at":{"file":"g","side":"old","start":2,"end":4}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"agree","grounds":"g","severity":"task"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, filed: map[ThreadID]LedgerRead{1: Present{Content: []byte{}}}, want: Clean{Review: 0, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: OpenThreads{Discussions: Discussions{FiledTaskToFix{Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}, OpenThread{Comment: Comment{Answer: "c", At: Position{File: "g", Side: OldSide{}, Start: 2, End: 4}}, Entries: Talk{}}}}}},
		{name: "when ParseThreads with a thread resolved as task whose filing cannot be read then returns the error", review: 2, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"answer":"r","choice":"resolve","severity":"task"}`)}}}, filed: map[ThreadID]LedgerRead{1: Unreadable{Err: errors.New("permission denied")}}, wantErr: errors.New("cannot read whether the task of the thread 1 of the review 2 is filed in the ledger: permission denied")},
		{name: "when ParseThreads with a thread resolved as task whose filing was not read then returns an error", review: 2, opened: Counted{Entries: 1}, comments: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"answer":"r","choice":"resolve","severity":"task"}`)}}}, filed: map[ThreadID]LedgerRead{}, wantErr: errors.New("whether the task of the thread 1 of the review 2 is filed was not read in the ledger: <nil>")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseThreads(tt.review, tt.saw, tt.opened, func(id ThreadID) LedgerRead {
				return tt.comments[id]
			}, func(id ThreadID) Count {
				return cmp.Or(tt.counted[id], Count(Counted{Entries: len(tt.said[id])}))
			}, func(id ThreadID, at EntryIndex) LedgerRead {
				return tt.said[id][at]
			}, func(id ThreadID) LedgerRead {
				return tt.filed[id]
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestDiscussionsListing(t *testing.T) {
	tests := []struct {
		name        string
		discussions Discussions
		want        []ListedThread
	}{
		{name: "when Listing with no thread then returns an empty list", discussions: Discussions{}, want: []ListedThread{}},
		{name: "when Listing with threads resolved then returns an empty list", discussions: Discussions{ResolvedThread{}, ThreadToFix{}, TaskToFile{}, FiledTask{}, FiledTaskToFix{}}, want: []ListedThread{}},
		{name: "when Listing with an open thread after resolved ones then returns it numbered by its place with the comment first", discussions: Discussions{ResolvedThread{}, ThreadToFix{}, OpenThread{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 2}}, Entries: []Entry{Reply{Stance: Ask{}, Grounds: "g"}}}}, want: []ListedThread{{ID: 3, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 2}, Entries: []Entry{Answer{Answer: "a"}, Reply{Stance: Ask{}, Grounds: "g"}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.discussions.Listing()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestListedThreadMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		listed  ListedThread
		want    string
		wantErr string
	}{
		{name: "when MarshalJSON with a thread on the new side then returns its id, position and entries", listed: ListedThread{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 2}, Entries: []Entry{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g"}, Reply{Stance: PushBack{}, Grounds: "h"}, Reply{Stance: Ask{}, Grounds: "i"}}}, want: `{"id":1,"at":{"file":"f","side":"new","start":1,"end":2},"entries":[{"answer":"a"},{"stance":"agree","grounds":"g"},{"stance":"push-back","grounds":"h"},{"stance":"ask","grounds":"i"}]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a reply that reads the thread as must then returns the thread read as must", listed: ListedThread{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}}}}, want: `{"id":1,"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"agree","grounds":"g","severity":"must"}],"severity":"must"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a reply of must that names a policy then returns the thread breaking the policy", listed: ListedThread{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}}}, want: `{"id":1,"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"agree","grounds":"g","severity":"must","policy":"tests"}],"severity":"must","policy":"tests"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a reply that reads the thread as imo then returns the thread read as imo", listed: ListedThread{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: ReadAsImo{}, ShiftRight: Unmarked{}}}}}, want: `{"id":1,"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"push-back","grounds":"g","severity":"imo"}],"severity":"imo"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a reply that reads the thread as nit then returns the thread read as nit", listed: ListedThread{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}}}}, want: `{"id":1,"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"agree","grounds":"g","severity":"nit"}],"severity":"nit"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a reply that reads the thread as task then returns the thread read as task", listed: ListedThread{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Ask{}, Grounds: "g", Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}}, want: `{"id":1,"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"ask","grounds":"g","severity":"task"}],"severity":"task"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a reply that marks the thread shift right then returns the thread marked", listed: ListedThread{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: ShiftedRight{}}}}}, want: `{"id":1,"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"push-back","grounds":"g","shift-right":true}],"shift-right":true}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a reply that marks the thread not shift right then returns the thread not marked", listed: ListedThread{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: NotShiftedRight{}}}}}, want: `{"id":1,"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"push-back","grounds":"g","shift-right":false}],"shift-right":false}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a thread on the old side then returns the side old", listed: ListedThread{ID: 2, At: Position{File: "f", Side: OldSide{}, Start: 3, End: 3}, Entries: []Entry{Answer{Answer: "a"}}}, want: `{"id":2,"at":{"file":"f","side":"old","start":3,"end":3},"entries":[{"answer":"a"}]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a position on no side then returns an error", listed: ListedThread{ID: 1, At: Position{File: "f", Start: 1, End: 2}, Entries: []Entry{}}, want: ``, wantErr: `json: error calling MarshalJSON for type *change.ListedThread: json: error calling MarshalJSON for type *change.Position: the lines 1 to 2 of "f" are on no side: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.listed)

			if string(got) != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestDiscussionsTasks(t *testing.T) {
	tests := []struct {
		name        string
		discussions Discussions
		want        []ListedTask
	}{
		{name: "when Tasks with no task to file then returns an empty list", discussions: Discussions{OpenThread{}, ResolvedThread{}, ThreadToFix{}, FiledTask{}, FiledTaskToFix{}}, want: []ListedTask{}},
		{name: "when Tasks with a task to file after other threads then returns it numbered by its place with the comment first and its resolution", discussions: Discussions{OpenThread{}, ResolvedThread{}, TaskToFile{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Entries: Talk{Reply{Stance: PushBack{}, Grounds: "g"}}, Resolution: Resolve{Answer: "r"}, Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}, want: []ListedTask{{ID: 3, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g"}}, Resolution: Resolve{Answer: "r"}, Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.discussions.Tasks()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestListedTaskMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		listed  ListedTask
		want    string
		wantErr string
	}{
		{name: "when MarshalJSON with a task to file then returns its id, position, entries with the resolution last and its classification", listed: ListedTask{ID: 2, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: ReadAsImo{}, ShiftRight: Unmarked{}}}}, Resolution: Resolve{Answer: "r", Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}, Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}, want: `{"id":2,"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"push-back","grounds":"g","severity":"imo"},{"answer":"r","choice":"resolve","severity":"task"}],"severity":"task"}`, wantErr: `<nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.listed)

			if string(got) != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestDiscussionsFile(t *testing.T) {
	tests := []struct {
		name        string
		discussions Discussions
		settling    Resolution
		want        ThreadID
		wantErr     error
	}{
		{name: "when File accepted with a task to file then returns its thread", discussions: Discussions{OpenThread{}, TaskToFile{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Entries: Talk{Reply{Stance: PushBack{}, Grounds: "g"}}, Resolution: Resolve{Answer: "r"}, Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}, settling: Resolution{ID: 2, Settlement: Accepted{}}, want: 2, wantErr: nil},
		{name: "when File declined with a task to file then returns an error", discussions: Discussions{TaskToFile{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Entries: Talk{Reply{Stance: PushBack{}, Grounds: "g"}}, Resolution: Resolve{Answer: "r"}, Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}, settling: Resolution{ID: 1, Settlement: Declined{}}, wantErr: errors.New("the task of the thread 1 is filed as accepted only: the human resolved the thread, and the classification it gave has the last word")},
		{name: "when File with a thread after the last then returns an error", discussions: Discussions{TaskToFile{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Entries: Talk{Reply{Stance: PushBack{}, Grounds: "g"}}, Resolution: Resolve{Answer: "r"}, Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}, settling: Resolution{ID: 2, Settlement: Accepted{}}, wantErr: errors.New("the thread 2 was never opened: this round of HumanReview holds 1 threads")},
		{name: "when File with an open thread then returns an error", discussions: Discussions{OpenThread{}}, settling: Resolution{ID: 1, Settlement: Accepted{}}, wantErr: errors.New("the thread 1 is open: it is no task to file until the human resolves it as task")},
		{name: "when File with a task filed then returns an error as already filed", discussions: Discussions{FiledTask{Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}, settling: Resolution{ID: 1, Settlement: Accepted{}}, wantErr: errors.New("the task of the thread 1 is already filed")},
		{name: "when File with a task filed to fix then returns an error as already filed", discussions: Discussions{FiledTaskToFix{Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}, settling: Resolution{ID: 1, Settlement: Accepted{}}, wantErr: errors.New("the task of the thread 1 is already filed")},
		{name: "when File with a thread resolved as imo then returns an error as no task", discussions: Discussions{ResolvedThread{Classification: Classification{Severity: ReadAsImo{}, ShiftRight: Unmarked{}}}}, settling: Resolution{ID: 1, Settlement: Accepted{}}, wantErr: errors.New("the thread 1 is no task to file: the human resolved it as no task")},
		{name: "when File with a thread to fix read as nothing then returns an error as no task", discussions: Discussions{ThreadToFix{Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}, settling: Resolution{ID: 1, Settlement: Accepted{}}, wantErr: errors.New("the thread 1 is no task to file: the human resolved it as no task")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.discussions.File(tt.settling)

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %d, %v, want %d, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestTalkClassification(t *testing.T) {
	tests := []struct {
		name string
		talk Talk
		want Classification
	}{
		{name: "when Classification with the comment alone then returns the thread unread and unmarked", talk: Talk{Answer{Answer: "a"}}, want: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}},
		{name: "when Classification with a reply of no classification then returns the thread unread and unmarked", talk: Talk{Answer{Answer: "a"}, Reply{Stance: Ask{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}, want: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}},
		{name: "when Classification with a reply that reads and marks the thread then returns both", talk: Talk{Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: ReadAsImo{}, ShiftRight: ShiftedRight{}}}}, want: Classification{Severity: ReadAsImo{}, ShiftRight: ShiftedRight{}}},
		{name: "when Classification with a later reply of another severity then returns the later severity", talk: Talk{Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}}, Reply{Stance: PushBack{}, Grounds: "h", Classification: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}}}, want: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}},
		{name: "when Classification with a later reply that gives neither then returns the earlier ones", talk: Talk{Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: ReadAsTask{}, ShiftRight: NotShiftedRight{}}}, Reply{Stance: Ask{}, Grounds: "h", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}, want: Classification{Severity: ReadAsTask{}, ShiftRight: NotShiftedRight{}}},
		{name: "when Classification with the human's answer after a reply then returns the answer's severity over the reply's", talk: Talk{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: ShiftedRight{}}}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}}}, want: Classification{Severity: ReadAsNit{}, ShiftRight: ShiftedRight{}}},
		{name: "when Classification with the human's answer that unmarks shift right then returns the thread not marked", talk: Talk{Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: ShiftedRight{}}}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: Unread{}, ShiftRight: NotShiftedRight{}}}}, want: Classification{Severity: Unread{}, ShiftRight: NotShiftedRight{}}},
		{name: "when Classification with a later reply that unmarks shift right then returns the earlier severity not marked", talk: Talk{Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: ShiftedRight{}}}, Reply{Stance: Ask{}, Grounds: "h", Classification: Classification{Severity: Unread{}, ShiftRight: NotShiftedRight{}}}}, want: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: NotShiftedRight{}}},
		{name: "when Classification with a later must that names no policy then returns must with no policy", talk: Talk{Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}}}, want: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}},
		{name: "when Classification with a later entry that gives no severity then returns the policy of the earlier must", talk: Talk{Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: Unread{}, ShiftRight: ShiftedRight{}}}}, want: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: ShiftedRight{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.talk.Classification()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseComment(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Comment
		wantErr string
	}{
		{name: "when ParseComment with an answer on lines of the new side then returns it", input: `{"answer":"a","at":{"file":"f","side":"new","start":2,"end":5}}`, want: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 2, End: 5}}, wantErr: `<nil>`},
		{name: "when ParseComment with an answer on one line of the old side then returns it", input: `{"answer":"a","at":{"file":"f","side":"old","start":4,"end":4}}`, want: Comment{Answer: "a", At: Position{File: "f", Side: OldSide{}, Start: 4, End: 4}}, wantErr: `<nil>`},
		{name: "when ParseComment with the screen it was copied from then returns the comment alone", input: `{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"screen":{"index":0,"thread":"t1","message":"m1"}}`, want: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, wantErr: `<nil>`},
		{name: "when ParseComment with input that is not JSON then returns an error", input: `answer: a`, wantErr: `the comment is not one JSON object: `},
		{name: "when ParseComment with no position then returns an error", input: `{"answer":"a"}`, wantErr: `the comment lacks "at"`},
		{name: "when ParseComment with an empty answer then returns an error", input: `{"answer":"","at":{"file":"f","side":"new","start":1,"end":1}}`, wantErr: `answer is empty, null or only white space`},
		{name: "when ParseComment with an unknown key then returns an error naming it", input: `{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"thread":1}`, wantErr: `thread is not a field of a comment`},
		{name: "when ParseComment with a position that is not an object then returns an error", input: `{"answer":"a","at":[1]}`, wantErr: `at is not one JSON object: `},
		{name: "when ParseComment with a null position then returns an error", input: `{"answer":"a","at":null}`, wantErr: `at is not one JSON object: null`},
		{name: "when ParseComment with a position of no file then returns an error", input: `{"answer":"a","at":{"side":"new","start":1,"end":1}}`, wantErr: `at lacks "file"`},
		{name: "when ParseComment with a position of an empty file then returns an error", input: `{"answer":"a","at":{"file":"","side":"new","start":1,"end":1}}`, wantErr: `at.file is empty or null`},
		{name: "when ParseComment with a position of no side then returns an error", input: `{"answer":"a","at":{"file":"f","start":1,"end":1}}`, wantErr: `at lacks "side"`},
		{name: "when ParseComment with a side other than old and new then returns an error", input: `{"answer":"a","at":{"file":"f","side":"both","start":1,"end":1}}`, wantErr: `at.side "both" is neither "old" nor "new"`},
		{name: "when ParseComment with a side that is not a string then returns an error", input: `{"answer":"a","at":{"file":"f","side":1,"start":1,"end":1}}`, wantErr: `at.side is of the wrong type: `},
		{name: "when ParseComment with a first line of 0 then returns an error", input: `{"answer":"a","at":{"file":"f","side":"new","start":0,"end":1}}`, wantErr: `at.start is 0, not a line number from 1`},
		{name: "when ParseComment with a last line of 0 then returns an error", input: `{"answer":"a","at":{"file":"f","side":"new","start":1,"end":0}}`, wantErr: `at.end is 0, not a line number from 1`},
		{name: "when ParseComment with a last line before the first then returns an error", input: `{"answer":"a","at":{"file":"f","side":"new","start":2,"end":1}}`, wantErr: `at.end 1 is before at.start 2`},
		{name: "when ParseComment with a line that is not a number then returns an error", input: `{"answer":"a","at":{"file":"f","side":"new","start":"1","end":1}}`, wantErr: `at.start is of the wrong type: `},
		{name: "when ParseComment with an unknown key in the position then returns an error naming it", input: `{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1,"column":1}}`, wantErr: `at.column is not a field of a position`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseComment([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseTurn(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Turn
		wantErr string
	}{
		{name: "when ParseTurn with an answer then returns the answer", input: `{"answer":"a"}`, want: ThreadAnswer{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with an answer and the screen it was copied from then returns the answer alone", input: `{"answer":"a","screen":{"index":1,"message":"m2"}}`, want: ThreadAnswer{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with an answer choosing to resolve then returns the resolution", input: `{"answer":"a","choice":"resolve"}`, want: Resolve{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with a reply that agrees then returns the reply", input: `{"stance":"agree","grounds":"g"}`, want: Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with a reply that pushes back then returns the reply", input: `{"stance":"push-back","grounds":"g"}`, want: Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with a reply that asks then returns the reply", input: `{"stance":"ask","grounds":"g"}`, want: Reply{Stance: Ask{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with a reply that reads the thread and marks it shift right then returns the reply with both", input: `{"stance":"push-back","grounds":"g","severity":"imo","shift-right":true}`, want: Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: ReadAsImo{}, ShiftRight: ShiftedRight{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with an answer that reads the thread as nit then returns the answer read as nit", input: `{"answer":"a","severity":"nit"}`, want: ThreadAnswer{Answer: "a", Classification: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with an answer that unmarks shift right then returns the answer not marked", input: `{"answer":"a","shift-right":false}`, want: ThreadAnswer{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: NotShiftedRight{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with an answer of the severity blocker then returns an error naming it", input: `{"answer":"a","severity":"blocker"}`, wantErr: `severity "blocker" is none of "must", "imo", "nit" and "task"`},
		{name: "when ParseTurn with an answer of an unknown key beside its severity then returns an error naming the keys", input: `{"answer":"a","severity":"nit","at":1}`, wantErr: `the entry of the thread holds the keys ["answer" "at"], but`},
		{name: "when ParseTurn with a resolution that reads the thread as must then returns the resolution read as must", input: `{"answer":"a","choice":"resolve","severity":"must"}`, want: Resolve{Answer: "a", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with a resolution of must that names a policy then returns the resolution breaking the policy", input: `{"answer":"a","choice":"resolve","severity":"must","policy":"tests"}`, want: Resolve{Answer: "a", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseTurn with an answer of a policy and no severity then returns an error", input: `{"answer":"a","policy":"tests"}`, wantErr: `policy is given with no severity`},
		{name: "when ParseTurn with a resolution of a shift right that is not true or false then returns an error naming it", input: `{"answer":"a","choice":"resolve","shift-right":"yes"}`, wantErr: `shift-right "yes" is neither true nor false`},
		{name: "when ParseTurn with input that is not JSON then returns an error", input: `answer: a`, wantErr: `the entry of the thread is not one JSON object: `},
		{name: "when ParseTurn with keys of no entry then returns an error naming them", input: `{"answer":"a","thread":1}`, wantErr: `the entry of the thread holds the keys ["answer" "thread"], but it takes an "answer", an "answer" with the "choice" "resolve", or a "stance" with its "grounds"`},
		{name: "when ParseTurn with an empty answer then returns an error", input: `{"answer":""}`, wantErr: `answer is empty, null or only white space`},
		{name: "when ParseTurn with a choice other than resolve then returns an error", input: `{"answer":"a","choice":"abandon"}`, wantErr: `choice "abandon" is not "resolve"`},
		{name: "when ParseTurn with a choice that is not a string then returns an error", input: `{"answer":"a","choice":1}`, wantErr: `choice is of the wrong type: `},
		{name: "when ParseTurn with a resolution of an empty answer then returns an error", input: `{"answer":"","choice":"resolve"}`, wantErr: `answer is empty, null or only white space`},
		{name: "when ParseTurn with a stance other than the three then returns an error", input: `{"stance":"resolve","grounds":"g"}`, wantErr: `stance "resolve" is none of "agree", "push-back" and "ask"`},
		{name: "when ParseTurn with a stance that is not a string then returns an error", input: `{"stance":true,"grounds":"g"}`, wantErr: `stance is of the wrong type: `},
		{name: "when ParseTurn with empty grounds then returns an error", input: `{"stance":"agree","grounds":""}`, wantErr: `grounds is empty, null or only white space`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTurn([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestDiscussionsNextThread(t *testing.T) {
	tests := []struct {
		name        string
		discussions Discussions
		want        ThreadID
	}{
		{name: "when NextThread with no thread then returns thread 1", discussions: Discussions{}, want: 1},
		{name: "when NextThread with threads open and resolved then returns the number after them", discussions: Discussions{ResolvedThread{}, OpenThread{}, ThreadToFix{}}, want: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.discussions.NextThread()

			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDiscussionsNextEntry(t *testing.T) {
	tests := []struct {
		name        string
		discussions Discussions
		thread      ThreadID
		want        EntryIndex
		wantErr     error
	}{
		{name: "when NextEntry with an open thread of no entry then returns entry 0", discussions: Discussions{ResolvedThread{}, OpenThread{Entries: []Entry{}}}, thread: 2, want: 0, wantErr: nil},
		{name: "when NextEntry with an open thread of entries then returns the entry after them", discussions: Discussions{OpenThread{Entries: []Entry{Reply{Stance: Ask{}, Grounds: "g"}, Answer{Answer: "a"}}}}, thread: 1, want: 2, wantErr: nil},
		{name: "when NextEntry with a resolved thread then returns an error", discussions: Discussions{ResolvedThread{}}, thread: 1, wantErr: errors.New("the thread 1 is resolved and takes no more entries; open a new thread instead")},
		{name: "when NextEntry with a task to file then returns an error", discussions: Discussions{TaskToFile{}}, thread: 1, wantErr: errors.New("the thread 1 is resolved and takes no more entries; open a new thread instead")},
		{name: "when NextEntry with a task filed then returns an error", discussions: Discussions{FiledTask{}}, thread: 1, wantErr: errors.New("the thread 1 is resolved and takes no more entries; open a new thread instead")},
		{name: "when NextEntry with a task filed to fix then returns an error", discussions: Discussions{FiledTaskToFix{}}, thread: 1, wantErr: errors.New("the thread 1 is resolved and takes no more entries; open a new thread instead")},
		{name: "when NextEntry with a thread to fix then returns an error", discussions: Discussions{OpenThread{}, ThreadToFix{}}, thread: 2, wantErr: errors.New("the thread 2 is resolved and takes no more entries; open a new thread instead")},
		{name: "when NextEntry with a thread after the last then returns an error", discussions: Discussions{OpenThread{}}, thread: 2, wantErr: errors.New("the thread 2 was never opened: this round of HumanReview holds 1 threads")},
		{name: "when NextEntry with thread 0 then returns an error", discussions: Discussions{OpenThread{}}, thread: 0, wantErr: errors.New("the thread 0 was never opened: this round of HumanReview holds 1 threads")},
		{name: "when NextEntry with a thread in no standing then returns an error", discussions: Discussions{nil}, thread: 1, wantErr: errors.New("the thread 1 is in no standing: <nil>")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.discussions.NextEntry(tt.thread)

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %d, %v, want %d, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestTurnMarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		turn any
		want string
	}{
		{name: "when MarshalJSON with a comment then returns its answer and position", turn: Comment{Answer: "a", At: Position{File: "f", Side: OldSide{}, Start: 1, End: 2}}, want: `{"answer":"a","at":{"file":"f","side":"old","start":1,"end":2}}`},
		{name: "when MarshalJSON with a resolution then returns its answer with the choice to resolve", turn: Resolve{Answer: "a"}, want: `{"answer":"a","choice":"resolve"}`},
		{name: "when MarshalJSON with a resolution of must that names a policy then returns the policy beside the severity", turn: Resolve{Answer: "a", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}, want: `{"answer":"a","choice":"resolve","severity":"must","policy":"tests"}`},
		{name: "when MarshalJSON with an answer of must that names a policy then returns the policy beside the severity", turn: ThreadAnswer{Answer: "a", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: ShiftedRight{}}}, want: `{"answer":"a","severity":"must","shift-right":true,"policy":"tests"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.turn)

			if string(got) != tt.want || err != nil {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}

func TestParseReply(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Reply
		wantErr string
	}{
		{name: "when ParseReply with a stance that agrees then returns the reply", input: `{"stance":"agree","grounds":"g"}`, want: Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with a stance that pushes back then returns the reply", input: `{"stance":"push-back","grounds":"h"}`, want: Reply{Stance: PushBack{}, Grounds: "h", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with a stance that asks then returns the reply", input: `{"stance":"ask","grounds":"i"}`, want: Reply{Stance: Ask{}, Grounds: "i", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with the severity must then returns the reply read as must", input: `{"stance":"agree","grounds":"g","severity":"must"}`, want: Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with the severity imo then returns the reply read as imo", input: `{"stance":"push-back","grounds":"g","severity":"imo"}`, want: Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: ReadAsImo{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with the severity nit then returns the reply read as nit", input: `{"stance":"agree","grounds":"h","severity":"nit"}`, want: Reply{Stance: Agree{}, Grounds: "h", Classification: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with the severity task then returns the reply read as task", input: `{"stance":"ask","grounds":"i","severity":"task"}`, want: Reply{Stance: Ask{}, Grounds: "i", Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with shift right true then returns the reply marked shift right", input: `{"stance":"push-back","grounds":"g","shift-right":true}`, want: Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: ShiftedRight{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with shift right false then returns the reply marked not shift right", input: `{"stance":"push-back","grounds":"g","shift-right":false}`, want: Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: NotShiftedRight{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with a severity and shift right then returns the reply with both", input: `{"stance":"agree","grounds":"g","severity":"must","shift-right":true}`, want: Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: ShiftedRight{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with the severity must and a policy then returns the reply read as must breaking the policy", input: `{"stance":"agree","grounds":"g","severity":"must","policy":"tests"}`, want: Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with a policy and no severity then returns an error naming the policy", input: `{"stance":"agree","grounds":"g","policy":"tests"}`, wantErr: `policy is given with no severity`},
		{name: "when ParseReply with a policy beside the severity nit then returns an error naming both", input: `{"stance":"agree","grounds":"g","severity":"nit","policy":"tests"}`, wantErr: `policy is given beside the severity "nit"`},
		{name: "when ParseReply with a policy beside the severity task then returns an error naming both", input: `{"stance":"agree","grounds":"g","severity":"task","policy":"tests"}`, wantErr: `policy is given beside the severity "task"`},
		{name: "when ParseReply with an empty policy then returns an error", input: `{"stance":"agree","grounds":"g","severity":"must","policy":""}`, wantErr: `policy is empty, null or only white space`},
		{name: "when ParseReply with a policy that is not a string then returns an error", input: `{"stance":"agree","grounds":"g","severity":"must","policy":["tests"]}`, wantErr: `policy is of the wrong type: `},
		{name: "when ParseReply with the severity blocker then returns an error naming it", input: `{"stance":"push-back","grounds":"g","severity":"blocker"}`, wantErr: `severity "blocker" is none of "must", "imo", "nit" and "task"`},
		{name: "when ParseReply with a severity that is not a string then returns an error", input: `{"stance":"push-back","grounds":"g","severity":1}`, wantErr: `severity is of the wrong type: `},
		{name: "when ParseReply with a shift right that is a string then returns an error naming it", input: `{"stance":"push-back","grounds":"g","shift-right":"yes"}`, wantErr: `shift-right "yes" is neither true nor false`},
		{name: "when ParseReply with a null shift right then returns an error", input: `{"stance":"push-back","grounds":"g","shift-right":null}`, wantErr: `shift-right null is neither true nor false`},
		{name: "when ParseReply with input that is not JSON then returns an error", input: `stance: agree`, wantErr: `the reply is not one JSON object: `},
		{name: "when ParseReply with no stance then returns an error", input: `{"grounds":"g"}`, wantErr: `the reply lacks "stance"`},
		{name: "when ParseReply with no grounds then returns an error", input: `{"stance":"agree"}`, wantErr: `the reply lacks "grounds"`},
		{name: "when ParseReply with empty grounds then returns an error", input: `{"stance":"agree","grounds":""}`, wantErr: `grounds is empty, null or only white space`},
		{name: "when ParseReply with grounds of only white space then returns an error", input: `{"stance":"agree","grounds":" \t\n  　"}`, wantErr: `grounds is empty, null or only white space`},
		{name: "when ParseReply with grounds that only acknowledge then returns the reply", input: `{"stance":"agree","grounds":"understood"}`, want: Reply{Stance: Agree{}, Grounds: "understood", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, wantErr: `<nil>`},
		{name: "when ParseReply with the stance resolve then returns an error", input: `{"stance":"resolve","grounds":"g"}`, wantErr: `stance "resolve" is none of "agree", "push-back" and "ask"`},
		{name: "when ParseReply with a choice to resolve then returns an error naming it", input: `{"stance":"agree","grounds":"g","choice":"resolve"}`, wantErr: `choice is not a field of a reply`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReply([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
