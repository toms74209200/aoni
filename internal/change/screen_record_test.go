//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseOpened(t *testing.T) {
	tests := []struct {
		name    string
		started string
		want    Opened
		wantErr string
	}{
		{name: "when ParseOpened with the port, url and pid of difit then returns the port, url and pid", started: `{"port": 4966, "url": "http://localhost:4966", "pid": 12}`, want: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 12}, wantErr: `<nil>`},
		{name: "when ParseOpened with no JSON then returns an error", started: `started`, wantErr: `the review screen gave no JSON of its port, url and pid`},
		{name: "when ParseOpened with no url then returns an error", started: `{"port": 4966, "pid": 12}`, wantErr: `the review screen gave no port, url and pid in {"port": 4966, "pid": 12}`},
		{name: "when ParseOpened with no port then returns an error", started: `{"url": "http://localhost:4966", "pid": 12}`, wantErr: `the review screen gave no port, url and pid in {"url": "http://localhost:4966", "pid": 12}`},
		{name: "when ParseOpened with no pid then returns an error", started: `{"port": 4966, "url": "http://localhost:4966"}`, wantErr: `the review screen gave no port, url and pid in {"port": 4966, "url": "http://localhost:4966"}`},
		{name: "when ParseOpened with the pid 0 then returns an error", started: `{"port": 4966, "url": "http://localhost:4966", "pid": 0}`, wantErr: `the review screen gave no port, url and pid in {"port": 4966, "url": "http://localhost:4966", "pid": 0}`},
		{name: "when ParseOpened with a negative pid then returns an error", started: `{"port": 4966, "url": "http://localhost:4966", "pid": -1}`, wantErr: `the review screen gave no port, url and pid in {"port": 4966, "url": "http://localhost:4966", "pid": -1}`},
		{name: "when ParseOpened with a pid of a fraction then returns an error", started: `{"port": 4966, "url": "http://localhost:4966", "pid": 1.5}`, wantErr: `the review screen gave no JSON of its port, url and pid`},
		{name: "when ParseOpened with a pid of a string then returns an error", started: `{"port": 4966, "url": "http://localhost:4966", "pid": "4242"}`, wantErr: `the review screen gave no JSON of its port, url and pid`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseOpened([]byte(tt.started))

			if got != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseRoundScreen(t *testing.T) {
	tests := []struct {
		name    string
		screens Count
		want    RoundScreen
		wantErr string
	}{
		{name: "when ParseRoundScreen with no screen started then returns the first to start", screens: Counted{}, want: ScreenUnstarted{Index: 0}, wantErr: `<nil>`},
		{name: "when ParseRoundScreen with two screens started then returns the second as started", screens: Counted{Entries: 2}, want: ScreenStarted{Index: 1}, wantErr: `<nil>`},
		{name: "when ParseRoundScreen with screens that cannot be counted then returns an error", screens: Uncountable{Err: errors.New("permission denied")}, want: nil, wantErr: `cannot count the review screens of the round in the ledger: permission denied`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRoundScreen(tt.screens)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseScreenStart(t *testing.T) {
	tests := []struct {
		name    string
		opened  Opened
		listing string
		notes   []ScreenComment
		threads []ListedThread
		want    ScreenStart
		wantErr string
	}{
		{name: "when ParseScreenStart with no thread then returns the screen preloading no thread", opened: Opened{Port: 1, URL: "u"}, listing: `{"version": 0, "threads": []}`, threads: []ListedThread{}, want: ScreenStart{Opened: Opened{Port: 1, URL: "u"}, Notes: []ScreenID{}, Threads: []Preloaded{}}, wantErr: `<nil>`},
		{name: "when ParseScreenStart with threads shown as preloaded then returns the screen with the id of each thread and of its messages in one record", opened: Opened{Port: 1, URL: "u"}, listing: `{"version": 1, "threads": [{"id": "t1", "messages": [{"id": "m1"}, {"id": "m2"}]}, {"id": "t2", "messages": [{"id": "m3"}]}]}`, threads: []ListedThread{{ID: 1, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Ask{}, Grounds: "g"}}}, {ID: 3, Entries: Talk{Answer{Answer: "b"}}}}, want: ScreenStart{Opened: Opened{Port: 1, URL: "u"}, Notes: []ScreenID{}, Threads: []Preloaded{
			{Thread: 1, ID: "t1", Messages: []ScreenID{"m1", "m2"}},
			{Thread: 3, ID: "t2", Messages: []ScreenID{"m3"}},
		}}, wantErr: `<nil>`},
		{name: "when ParseScreenStart with notes before a thread holding a message of aoni then returns the notes apart and the thread without the message of aoni", opened: Opened{Port: 1, URL: "u"}, listing: `{"threads": [{"id": "t1", "messages": [{"id": "m1", "author": "aoni"}]}, {"id": "t2", "messages": [{"id": "m2", "author": "aoni"}]}, {"id": "t3", "messages": [{"id": "m3", "author": "human"}, {"id": "m4", "author": "agent"}, {"id": "m5", "author": "aoni"}]}]}`, notes: []ScreenComment{{Body: "Scoping"}, {Body: "Asking"}}, threads: []ListedThread{{ID: 1, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}}}}}, want: ScreenStart{Opened: Opened{Port: 1, URL: "u"}, Notes: []ScreenID{"t1", "t2"}, Threads: []Preloaded{{Thread: 1, ID: "t3", Messages: []ScreenID{"m3", "m4"}}}}, wantErr: `<nil>`},
		{name: "when ParseScreenStart with a note of two messages then returns an error", opened: Opened{Port: 1, URL: "u"}, listing: `{"threads": [{"id": "t1", "messages": [{"id": "m1", "author": "aoni"}, {"id": "m2"}]}]}`, notes: []ScreenComment{{Body: "Scoping"}}, threads: []ListedThread{}, wantErr: `the note t1 of the review screen holds 2 messages, but aoni started it with one`},
		{name: "when ParseScreenStart with no JSON then returns an error", opened: Opened{Port: 1, URL: "u"}, listing: `threads`, threads: []ListedThread{}, wantErr: `the review screen gave no JSON of its threads`},
		{name: "when ParseScreenStart with more threads than preloaded then returns an error counting both", opened: Opened{Port: 1, URL: "u"}, listing: `{"threads": [{"id": "t1", "messages": [{"id": "m1"}]}]}`, threads: []ListedThread{}, wantErr: `the review screen shows 1 threads, but aoni started it with 0 notes and the 0 open threads of the round`},
		{name: "when ParseScreenStart with a thread of fewer messages than entries then returns an error counting both", opened: Opened{Port: 1, URL: "u"}, listing: `{"threads": [{"id": "t1", "messages": [{"id": "m1"}]}]}`, threads: []ListedThread{{ID: 2, Entries: Talk{Answer{Answer: "a"}, ThreadAnswer{Answer: "b"}}}}, wantErr: `the thread t1 of the review screen holds 1 messages besides those of aoni, but aoni started it with the 2 entries of the thread 2`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseScreenStart(tt.opened, []byte(tt.listing), tt.notes, tt.threads)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
