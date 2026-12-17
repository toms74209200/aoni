//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseScreenCopy(t *testing.T) {
	tests := []struct {
		name     string
		screen   ScreenIndex
		started  LedgerRead
		threads  Count
		opening  map[ThreadID]LedgerRead
		said     map[ThreadID]Count
		recorded map[ThreadID][]LedgerRead
		want     ScreenCopy
		wantErr  string
	}{
		{name: "when ParseScreenCopy with a start preloading a thread of two messages beside a thread it did not preload then returns the screen with the preloaded thread mapped, its messages seen and its reply shown", started: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966","pid":7,"threads":[{"thread":1,"id":"t1","messages":["m1","m2"]}]}`)}, threads: Counted{Entries: 2}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, 2: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID]Count{1: Counted{Entries: 1}, 2: Counted{}}, recorded: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g"}`)}}}, want: ScreenCopy{Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 7}, Notes: map[ScreenID]bool{}, Threads: map[ScreenID]ThreadID{"t1": 1}, Seen: map[ScreenID]bool{"m1": true, "m2": true}, Shown: map[EntryShown]bool{{Thread: 1, Entry: 0}: true}}, wantErr: `<nil>`},
		{name: "when ParseScreenCopy with a start preloading notes then returns the screen with its notes", started: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966","pid":7,"notes":["t1","t2"],"threads":[]}`)}, threads: Counted{}, want: ScreenCopy{Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 7}, Notes: map[ScreenID]bool{"t1": true, "t2": true}, Threads: map[ScreenID]ThreadID{}, Seen: map[ScreenID]bool{}, Shown: map[EntryShown]bool{}}, wantErr: `<nil>`},
		{name: "when ParseScreenCopy with a start preloading no thread then returns the screen alone", started: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966","pid":7,"threads":[]}`)}, threads: Counted{}, want: ScreenCopy{Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 7}, Notes: map[ScreenID]bool{}, Threads: map[ScreenID]ThreadID{}, Seen: map[ScreenID]bool{}, Shown: map[EntryShown]bool{}}, wantErr: `<nil>`},
		{name: "when ParseScreenCopy with a thread and its answer copied from the screen then returns the thread mapped and both messages seen", screen: 1, started: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966","pid":7,"threads":[]}`)}, threads: Counted{Entries: 1}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"screen":{"index":1,"thread":"t9","message":"m7"}}`)}}, said: map[ThreadID]Count{1: Counted{Entries: 2}}, recorded: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"b","screen":{"index":1,"message":"m8"}}`)}}}, want: ScreenCopy{Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 7}, Notes: map[ScreenID]bool{}, Threads: map[ScreenID]ThreadID{"t9": 1}, Seen: map[ScreenID]bool{"m7": true, "m8": true}, Shown: map[EntryShown]bool{}}, wantErr: `<nil>`},
		{name: "when ParseScreenCopy with a thread and its answer copied from an earlier screen then returns neither", screen: 1, started: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966","pid":7,"threads":[{"thread":1,"id":"t2","messages":["m3"]}]}`)}, threads: Counted{Entries: 1}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"screen":{"index":0,"thread":"t1","message":"m1"}}`)}}, said: map[ThreadID]Count{1: Counted{Entries: 1}}, recorded: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"answer":"b","screen":{"index":0,"message":"m2"}}`)}}}, want: ScreenCopy{Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 7}, Notes: map[ScreenID]bool{}, Threads: map[ScreenID]ThreadID{"t2": 1}, Seen: map[ScreenID]bool{"m3": true}, Shown: map[EntryShown]bool{}}, wantErr: `<nil>`},
		{name: "when ParseScreenCopy with the screen absent then returns an error", started: Absent{}, threads: Counted{}, wantErr: `the ledger is broken: it holds no review screen of the round`},
		{name: "when ParseScreenCopy with the screen unreadable then returns an error", started: Unreadable{Err: errors.New("permission denied")}, threads: Counted{}, wantErr: `cannot read the review screen of the round in the ledger: permission denied`},
		{name: "when ParseScreenCopy with the screen of no port then returns an error", started: Present{Content: []byte(`{"url":"u","pid":7,"threads":[]}`)}, threads: Counted{}, wantErr: `the ledger is broken: the review screen gave no port, url and pid`},
		{name: "when ParseScreenCopy with the screen recorded without the threads it preloaded then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u","pid":7}`)}, threads: Counted{}, wantErr: `the ledger is broken: the review screen of the round holds no threads it preloaded: {"port":1,"url":"u","pid":7}`},
		{name: "when ParseScreenCopy with the threads it preloaded of no list then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u","pid":7,"threads":{}}`)}, threads: Counted{}, wantErr: `the ledger is broken: the review screen of the round holds no threads it preloaded: {"port":1,"url":"u","pid":7,"threads":{}}`},
		{name: "when ParseScreenCopy with threads that cannot be counted then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u","pid":7,"threads":[]}`)}, threads: Uncountable{Err: errors.New("permission denied")}, wantErr: `cannot count the threads of the round in the ledger: permission denied`},
		{name: "when ParseScreenCopy with a thread absent then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u","pid":7,"threads":[]}`)}, threads: Counted{Entries: 1}, opening: map[ThreadID]LedgerRead{1: Absent{}}, wantErr: `the ledger is broken: it holds no thread 1 of the round`},
		{name: "when ParseScreenCopy with a thread of no JSON then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u","pid":7,"threads":[]}`)}, threads: Counted{Entries: 1}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`thread`)}}, wantErr: `the ledger is broken: the thread 1 of the round is not one JSON object: `},
		{name: "when ParseScreenCopy with entries that cannot be counted then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u","pid":7,"threads":[]}`)}, threads: Counted{Entries: 1}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID]Count{1: Uncountable{Err: errors.New("permission denied")}}, wantErr: `cannot count the entries of the thread 1 of the round in the ledger: permission denied`},
		{name: "when ParseScreenCopy with an entry unreadable then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u","pid":7,"threads":[]}`)}, threads: Counted{Entries: 1}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID]Count{1: Counted{Entries: 1}}, recorded: map[ThreadID][]LedgerRead{1: {Unreadable{Err: errors.New("permission denied")}}}, wantErr: `cannot read the entry 0 of the thread 1 of the round in the ledger: permission denied`},
		{name: "when ParseScreenCopy with an entry of no JSON then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u","pid":7,"threads":[]}`)}, threads: Counted{Entries: 1}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID]Count{1: Counted{Entries: 1}}, recorded: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`entry`)}}}, wantErr: `the ledger is broken: the entry 0 of the thread 1 of the round is not one JSON object: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseScreenCopy(tt.screen, tt.started, tt.threads, func(thread ThreadID) LedgerRead {
				return tt.opening[thread]
			}, func(thread ThreadID) Count {
				return tt.said[thread]
			}, func(thread ThreadID, at EntryIndex) LedgerRead {
				return tt.recorded[thread][at]
			})

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseCopies(t *testing.T) {
	tests := []struct {
		name    string
		listing ScreenListing
		copied  ScreenCopy
		open    []ListedThread
		want    []ScreenCopying
	}{
		{name: "when ParseCopies with no thread then returns nothing to copy", listing: ScreenListing{Threads: []ScreenThread{}}, copied: ScreenCopy{}, want: []ScreenCopying{}},
		{name: "when ParseCopies with a new thread of the human on a line then returns its opening with the human's later messages", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 3, End: 3}}, Messages: []ScreenMessage{{ID: "m1", Body: "a"}, {ID: "m2", Body: "b", Author: "agent"}, {ID: "m3", Body: "c", Author: "user"}}}}}, copied: ScreenCopy{}, want: []ScreenCopying{
			ScreenOpening{Thread: "t1", Message: "m1", Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 3, End: 3}}, Answers: []ScreenSaid{ScreenAnswer{Message: "m3", Body: "c", Answer: ThreadAnswer{Answer: "c", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}},
		}},
		{name: "when ParseCopies with a message of the human under a note then returns its refusal as a note takes no answer", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Messages: []ScreenMessage{{ID: "m1", Body: "Scoping", Author: "aoni"}, {ID: "m2", Body: "why", Author: "user"}, {ID: "m3", Body: "g", Author: "agent"}}}}}, copied: ScreenCopy{Notes: map[ScreenID]bool{"t1": true}}, want: []ScreenCopying{
			ScreenRefusal{Message: "m2", Body: "why", Reason: "a note takes no answer"},
		}},
		{name: "when ParseCopies with a note edited or removed then returns nothing to copy", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Messages: []ScreenMessage{{ID: "m1", Body: "edited", Author: "user"}}}}}, copied: ScreenCopy{Notes: map[ScreenID]bool{"t1": true, "t2": true}}, want: []ScreenCopying{}},
		{name: "when ParseCopies with a new thread opened by aoni then returns nothing to copy", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Messages: []ScreenMessage{{ID: "m1", Body: "Scoping", Author: "aoni"}}}}}, copied: ScreenCopy{}, want: []ScreenCopying{}},
		{name: "when ParseCopies with a message of aoni in a thread aoni knows then returns nothing to copy", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Messages: []ScreenMessage{{ID: "m1", Body: "a"}, {ID: "m2", Body: "read as must", Author: "aoni"}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}, Seen: map[ScreenID]bool{"m1": true}}, open: []ListedThread{{ID: 1}}, want: []ScreenCopying{}},
		{name: "when ParseCopies with a new thread of the human on a range then returns its opening on the range", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: OldSide{}, Start: 1, End: 2}}, Messages: []ScreenMessage{{ID: "m1", Body: "a"}}}}}, copied: ScreenCopy{}, want: []ScreenCopying{
			ScreenOpening{Thread: "t1", Message: "m1", Comment: Comment{Answer: "a", At: Position{File: "f", Side: OldSide{}, Start: 1, End: 2}}, Answers: []ScreenSaid{}},
		}},
		{name: "when ParseCopies with a new thread the agent opened then returns nothing to copy", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Messages: []ScreenMessage{{ID: "m1", Body: "a", Author: "agent"}, {ID: "m2", Body: "b"}}}}}, copied: ScreenCopy{}, want: []ScreenCopying{}},
		{name: "when ParseCopies with a new thread of no message then returns nothing to copy", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Messages: []ScreenMessage{}}}}, copied: ScreenCopy{}, want: []ScreenCopying{}},
		{name: "when ParseCopies with a new thread on no side then returns its refusal", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: UnknownPlace{Reason: `at.side "both" is neither "old" nor "new"`}, Messages: []ScreenMessage{{ID: "m1", Body: "a"}}}}}, copied: ScreenCopy{}, want: []ScreenCopying{
			ScreenRefusal{Message: "m1", Body: "a", Reason: `at.side "both" is neither "old" nor "new"`},
		}},
		{name: "when ParseCopies with a new thread on no side whose first message is empty then returns the refusal of the empty message", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: UnknownPlace{Reason: `at.side "both" is neither "old" nor "new"`}, Messages: []ScreenMessage{{ID: "m1", Body: ""}}}}}, copied: ScreenCopy{}, want: []ScreenCopying{
			ScreenRefusal{Message: "m1", Body: "", Reason: `answer is empty, null or only white space`},
		}},
		{name: "when ParseCopies with a known thread on no side then returns the new message of the human in the thread", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: UnknownPlace{Reason: `at.side "both" is neither "old" nor "new"`}, Messages: []ScreenMessage{{ID: "m1", Body: "a"}, {ID: "m2", Body: "b"}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}, Seen: map[ScreenID]bool{"m1": true}}, open: []ListedThread{{ID: 1}}, want: []ScreenCopying{
			ScreenAnswering{Thread: 1, Said: ScreenAnswer{Message: "m2", Body: "b", Answer: ThreadAnswer{Answer: "b", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}},
		}},
		{name: "when ParseCopies with a known thread holding a message seen, a new message of the human and one of the agent then returns the new message of the human alone", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Messages: []ScreenMessage{{ID: "m1", Body: "a"}, {ID: "m2", Body: "b", Author: "agent"}, {ID: "m3", Body: "c"}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 2}, Seen: map[ScreenID]bool{"m1": true}}, open: []ListedThread{{ID: 2}}, want: []ScreenCopying{
			ScreenAnswering{Thread: 2, Said: ScreenAnswer{Message: "m3", Body: "c", Answer: ThreadAnswer{Answer: "c", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}},
		}},
		{name: "when ParseCopies with an empty message of the human in a known thread then returns its refusal in the thread", listing: ScreenListing{Threads: []ScreenThread{{ID: "t1", Place: KnownPlace{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Messages: []ScreenMessage{{ID: "m1", Body: "a"}, {ID: "m2", Body: ""}}}}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}, Seen: map[ScreenID]bool{"m1": true}}, open: []ListedThread{{ID: 1}}, want: []ScreenCopying{
			ScreenAnswering{Thread: 1, Said: ScreenRefusal{Message: "m2", Body: "", Reason: `answer is empty, null or only white space`}},
		}},
		{name: "when ParseCopies with known threads gone from the screen then returns the resolutions of those open in the ledger in their order", listing: ScreenListing{Threads: []ScreenThread{}}, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t3": 3, "t1": 1, "t2": 2}}, open: []ListedThread{{ID: 1}, {ID: 3}}, want: []ScreenCopying{
			ScreenRemoval{Thread: 1, Turn: Resolve{Answer: "Resolved in the review screen", Choice: Resolving{}}},
			ScreenRemoval{Thread: 3, Turn: Resolve{Answer: "Resolved in the review screen", Choice: Resolving{}}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseCopies(tt.listing, tt.copied, tt.open)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
