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
		name      string
		screen    ScreenIndex
		started   LedgerRead
		threads   Count
		mapped    map[ThreadID]LedgerRead
		opening   map[ThreadID]LedgerRead
		said      map[ThreadID]Count
		recorded  map[ThreadID][]LedgerRead
		sightings Count
		sighting  []LedgerRead
		want      ScreenCopy
		wantErr   string
	}{
		{name: "when ParseScreenCopy with a thread mapped, a thread unmapped and two messages seen then returns the screen with its threads and messages", started: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966"}`)}, threads: Counted{Entries: 2}, mapped: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"id":"t1"}`)}, 2: Absent{}}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, 2: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID]Count{1: Counted{}, 2: Counted{}}, sightings: Counted{Entries: 2}, sighting: []LedgerRead{Present{Content: []byte(`{"id":"m1"}`)}, Present{Content: []byte(`{"id":"m2"}`)}}, want: ScreenCopy{Opened: Opened{Port: 4966, URL: "http://localhost:4966"}, Threads: map[ScreenID]ThreadID{"t1": 1}, Seen: map[ScreenID]bool{"m1": true, "m2": true}}, wantErr: `<nil>`},
		{name: "when ParseScreenCopy with no thread and no message seen then returns the screen alone", started: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966"}`)}, threads: Counted{}, mapped: map[ThreadID]LedgerRead{}, sightings: Counted{}, sighting: []LedgerRead{}, want: ScreenCopy{Opened: Opened{Port: 4966, URL: "http://localhost:4966"}, Threads: map[ScreenID]ThreadID{}, Seen: map[ScreenID]bool{}}, wantErr: `<nil>`},
		{name: "when ParseScreenCopy with a thread and its answer copied from the screen with no mark beside them then returns the thread mapped and both messages seen", screen: 1, started: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966"}`)}, threads: Counted{Entries: 1}, mapped: map[ThreadID]LedgerRead{1: Absent{}}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"screen":{"index":1,"thread":"t9","message":"m7"}}`)}}, said: map[ThreadID]Count{1: Counted{Entries: 2}}, recorded: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"b","screen":{"index":1,"message":"m8"}}`)}}}, sightings: Counted{}, sighting: []LedgerRead{}, want: ScreenCopy{Opened: Opened{Port: 4966, URL: "http://localhost:4966"}, Threads: map[ScreenID]ThreadID{"t9": 1}, Seen: map[ScreenID]bool{"m7": true, "m8": true}}, wantErr: `<nil>`},
		{name: "when ParseScreenCopy with a thread and its answer copied from an earlier screen then returns neither", screen: 1, started: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966"}`)}, threads: Counted{Entries: 1}, mapped: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"id":"t2"}`)}}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"screen":{"index":0,"thread":"t1","message":"m1"}}`)}}, said: map[ThreadID]Count{1: Counted{Entries: 1}}, recorded: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`{"answer":"b","screen":{"index":0,"message":"m2"}}`)}}}, sightings: Counted{Entries: 1}, sighting: []LedgerRead{Present{Content: []byte(`{"id":"m3"}`)}}, want: ScreenCopy{Opened: Opened{Port: 4966, URL: "http://localhost:4966"}, Threads: map[ScreenID]ThreadID{"t2": 1}, Seen: map[ScreenID]bool{"m3": true}}, wantErr: `<nil>`},
		{name: "when ParseScreenCopy with the screen absent then returns an error", started: Absent{}, threads: Counted{}, sightings: Counted{}, wantErr: `the ledger is broken: it holds no review screen of the round`},
		{name: "when ParseScreenCopy with the screen unreadable then returns an error", started: Unreadable{Err: errors.New("permission denied")}, threads: Counted{}, sightings: Counted{}, wantErr: `cannot read the review screen of the round in the ledger: permission denied`},
		{name: "when ParseScreenCopy with the screen of no port then returns an error", started: Present{Content: []byte(`{"url":"u"}`)}, threads: Counted{}, sightings: Counted{}, wantErr: `the ledger is broken: the review screen gave no port and url`},
		{name: "when ParseScreenCopy with threads that cannot be counted then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Uncountable{Err: errors.New("permission denied")}, sightings: Counted{}, wantErr: `cannot count the threads of the round in the ledger: permission denied`},
		{name: "when ParseScreenCopy with the id of a thread unreadable then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Counted{Entries: 1}, mapped: map[ThreadID]LedgerRead{1: Unreadable{Err: errors.New("permission denied")}}, sightings: Counted{}, wantErr: `cannot read the id the review screen gives the thread 1 in the ledger: permission denied`},
		{name: "when ParseScreenCopy with the id of a thread empty then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Counted{Entries: 1}, mapped: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{}`)}}, sightings: Counted{}, wantErr: `the ledger is broken: the id the review screen gives the thread 1 holds no id: {}`},
		{name: "when ParseScreenCopy with a thread absent then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Counted{Entries: 1}, mapped: map[ThreadID]LedgerRead{1: Absent{}}, opening: map[ThreadID]LedgerRead{1: Absent{}}, sightings: Counted{}, wantErr: `the ledger is broken: it holds no thread 1 of the round`},
		{name: "when ParseScreenCopy with a thread of no JSON then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Counted{Entries: 1}, mapped: map[ThreadID]LedgerRead{1: Absent{}}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`thread`)}}, sightings: Counted{}, wantErr: `the ledger is broken: the thread 1 of the round is not one JSON object: `},
		{name: "when ParseScreenCopy with entries that cannot be counted then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Counted{Entries: 1}, mapped: map[ThreadID]LedgerRead{1: Absent{}}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID]Count{1: Uncountable{Err: errors.New("permission denied")}}, sightings: Counted{}, wantErr: `cannot count the entries of the thread 1 of the round in the ledger: permission denied`},
		{name: "when ParseScreenCopy with an entry unreadable then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Counted{Entries: 1}, mapped: map[ThreadID]LedgerRead{1: Absent{}}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID]Count{1: Counted{Entries: 1}}, recorded: map[ThreadID][]LedgerRead{1: {Unreadable{Err: errors.New("permission denied")}}}, sightings: Counted{}, wantErr: `cannot read the entry 0 of the thread 1 of the round in the ledger: permission denied`},
		{name: "when ParseScreenCopy with an entry of no JSON then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Counted{Entries: 1}, mapped: map[ThreadID]LedgerRead{1: Absent{}}, opening: map[ThreadID]LedgerRead{1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[ThreadID]Count{1: Counted{Entries: 1}}, recorded: map[ThreadID][]LedgerRead{1: {Present{Content: []byte(`entry`)}}}, sightings: Counted{}, wantErr: `the ledger is broken: the entry 0 of the thread 1 of the round is not one JSON object: `},
		{name: "when ParseScreenCopy with messages seen that cannot be counted then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Counted{}, sightings: Uncountable{Err: errors.New("permission denied")}, wantErr: `cannot count the messages of the review screen seen in the ledger: permission denied`},
		{name: "when ParseScreenCopy with a message seen absent then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Counted{}, sightings: Counted{Entries: 1}, sighting: []LedgerRead{Absent{}}, wantErr: `the ledger is broken: it holds no message 0 of the review screen seen`},
		{name: "when ParseScreenCopy with a message seen of no JSON then returns an error", started: Present{Content: []byte(`{"port":1,"url":"u"}`)}, threads: Counted{}, sightings: Counted{Entries: 1}, sighting: []LedgerRead{Present{Content: []byte(`seen`)}}, wantErr: `the ledger is broken: the message 0 of the review screen seen holds no id: seen`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseScreenCopy(tt.screen, tt.started, tt.threads, func(thread ThreadID) LedgerRead {
				return tt.mapped[thread]
			}, func(thread ThreadID) LedgerRead {
				return tt.opening[thread]
			}, func(thread ThreadID) Count {
				return tt.said[thread]
			}, func(thread ThreadID, at EntryIndex) LedgerRead {
				return tt.recorded[thread][at]
			}, tt.sightings, func(seen SeenIndex) LedgerRead {
				return tt.sighting[seen]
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
		listing string
		copied  ScreenCopy
		open    []ListedThread
		want    []ScreenCopying
		wantErr string
	}{
		{name: "when ParseCopies with no JSON then returns an error", listing: `threads`, copied: ScreenCopy{}, wantErr: `the review screen gave no JSON of its threads`},
		{name: "when ParseCopies with no thread then returns nothing to copy", listing: `{"version": 0, "threads": []}`, copied: ScreenCopy{}, want: []ScreenCopying{}, wantErr: `<nil>`},
		{name: "when ParseCopies with a new thread of the human on a line then returns its opening with the human's later messages", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 3}, "messages": [{"id": "m1", "body": "a"}, {"id": "m2", "body": "b", "author": "agent"}, {"id": "m3", "body": "c", "author": "user"}]}]}`, copied: ScreenCopy{}, want: []ScreenCopying{
			ScreenOpening{Thread: "t1", Message: "m1", Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 3, End: 3}}, Answers: []ScreenSaid{ScreenAnswer{Message: "m3", Body: "c", Answer: ThreadAnswer{Answer: "c", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}},
		}, wantErr: `<nil>`},
		{name: "when ParseCopies with a new thread of the human on a range then returns its opening on the range", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "old", "line": {"start": 1, "end": 2}}, "messages": [{"id": "m1", "body": "a"}]}]}`, copied: ScreenCopy{}, want: []ScreenCopying{
			ScreenOpening{Thread: "t1", Message: "m1", Comment: Comment{Answer: "a", At: Position{File: "f", Side: OldSide{}, Start: 1, End: 2}}, Answers: []ScreenSaid{}},
		}, wantErr: `<nil>`},
		{name: "when ParseCopies with a new thread the agent opened then returns nothing to copy", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 1}, "messages": [{"id": "m1", "body": "a", "author": "agent"}, {"id": "m2", "body": "b"}]}]}`, copied: ScreenCopy{}, want: []ScreenCopying{}, wantErr: `<nil>`},
		{name: "when ParseCopies with a new thread of no message then returns nothing to copy", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 1}, "messages": []}]}`, copied: ScreenCopy{}, want: []ScreenCopying{}, wantErr: `<nil>`},
		{name: "when ParseCopies with a new thread on no side then returns its refusal", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "both", "line": 1}, "messages": [{"id": "m1", "body": "a"}]}]}`, copied: ScreenCopy{}, want: []ScreenCopying{
			ScreenRefusal{Message: "m1", Body: "a", Reason: `at.side "both" is neither "old" nor "new"`},
		}, wantErr: `<nil>`},
		{name: "when ParseCopies with a known thread holding a message seen, a new message of the human and one of the agent then returns the new message of the human alone", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 1}, "messages": [{"id": "m1", "body": "a"}, {"id": "m2", "body": "b", "author": "agent"}, {"id": "m3", "body": "c"}]}]}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 2}, Seen: map[ScreenID]bool{"m1": true}}, open: []ListedThread{{ID: 2}}, want: []ScreenCopying{
			ScreenAnswering{Thread: 2, Said: ScreenAnswer{Message: "m3", Body: "c", Answer: ThreadAnswer{Answer: "c", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}},
		}, wantErr: `<nil>`},
		{name: "when ParseCopies with an empty message of the human in a known thread then returns its refusal in the thread", listing: `{"threads": [{"id": "t1", "filePath": "f", "position": {"side": "new", "line": 1}, "messages": [{"id": "m1", "body": "a"}, {"id": "m2", "body": ""}]}]}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t1": 1}, Seen: map[ScreenID]bool{"m1": true}}, open: []ListedThread{{ID: 1}}, want: []ScreenCopying{
			ScreenAnswering{Thread: 1, Said: ScreenRefusal{Message: "m2", Body: "", Reason: `answer is empty or null`}},
		}, wantErr: `<nil>`},
		{name: "when ParseCopies with known threads gone from the screen then returns the resolutions of those open in the ledger in their order", listing: `{"threads": []}`, copied: ScreenCopy{Threads: map[ScreenID]ThreadID{"t3": 3, "t1": 1, "t2": 2}}, open: []ListedThread{{ID: 1}, {ID: 3}}, want: []ScreenCopying{
			ScreenRemoval{Thread: 1, Turn: Resolve{Answer: "Resolved in the review screen", Choice: Resolving{}}},
			ScreenRemoval{Thread: 3, Turn: Resolve{Answer: "Resolved in the review screen", Choice: Resolving{}}},
		}, wantErr: `<nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCopies([]byte(tt.listing), tt.copied, tt.open)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
