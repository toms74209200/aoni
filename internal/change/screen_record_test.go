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
		{name: "when ParseOpened with the port, url and pid of difit then returns the port and url", started: `{"port": 4966, "url": "http://localhost:4966", "pid": 12}`, want: Opened{Port: 4966, URL: "http://localhost:4966"}, wantErr: `<nil>`},
		{name: "when ParseOpened with no JSON then returns an error", started: `started`, wantErr: `the review screen gave no JSON of its port and url`},
		{name: "when ParseOpened with no url then returns an error", started: `{"port": 4966}`, wantErr: `the review screen gave no port and url in {"port": 4966}`},
		{name: "when ParseOpened with no port then returns an error", started: `{"url": "http://localhost:4966"}`, wantErr: `the review screen gave no port and url in {"url": "http://localhost:4966"}`},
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

func TestParseScreenRecords(t *testing.T) {
	tests := []struct {
		name    string
		opened  Opened
		listing string
		threads []ListedThread
		want    []ScreenRecord
		wantErr string
	}{
		{name: "when ParseScreenRecords with no thread then returns the screen alone", opened: Opened{Port: 1, URL: "u"}, listing: `{"version": 0, "threads": []}`, threads: []ListedThread{}, want: []ScreenRecord{Opened{Port: 1, URL: "u"}}, wantErr: `<nil>`},
		{name: "when ParseScreenRecords with threads shown as preloaded then returns the screen, the ids of its threads, its messages seen and the entries shown", opened: Opened{Port: 1, URL: "u"}, listing: `{"version": 1, "threads": [{"id": "t1", "messages": [{"id": "m1"}, {"id": "m2"}]}, {"id": "t2", "messages": [{"id": "m3"}]}]}`, threads: []ListedThread{{ID: 1, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Ask{}, Grounds: "g"}}}, {ID: 3, Entries: Talk{Answer{Answer: "b"}}}}, want: []ScreenRecord{
			Opened{Port: 1, URL: "u"},
			ThreadMapped{Thread: 1, ID: "t1"}, MessageSeen{Seen: 0, ID: "m1"}, MessageSeen{Seen: 1, ID: "m2"}, EntryShown{Thread: 1, Entry: 0},
			ThreadMapped{Thread: 3, ID: "t2"}, MessageSeen{Seen: 2, ID: "m3"},
		}, wantErr: `<nil>`},
		{name: "when ParseScreenRecords with no JSON then returns an error", opened: Opened{Port: 1, URL: "u"}, listing: `threads`, threads: []ListedThread{}, wantErr: `the review screen gave no JSON of its threads`},
		{name: "when ParseScreenRecords with more threads than preloaded then returns an error counting both", opened: Opened{Port: 1, URL: "u"}, listing: `{"threads": [{"id": "t1", "messages": [{"id": "m1"}]}]}`, threads: []ListedThread{}, wantErr: `the review screen shows 1 threads, but aoni started it with the 0 open threads of the round`},
		{name: "when ParseScreenRecords with a thread of fewer messages than entries then returns an error counting both", opened: Opened{Port: 1, URL: "u"}, listing: `{"threads": [{"id": "t1", "messages": [{"id": "m1"}]}]}`, threads: []ListedThread{{ID: 2, Entries: Talk{Answer{Answer: "a"}, ThreadAnswer{Answer: "b"}}}}, wantErr: `the thread t1 of the review screen holds 1 messages, but aoni started it with the 2 entries of the thread 2`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseScreenRecords(tt.opened, []byte(tt.listing), tt.threads)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
