//go:build small

package change

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestParseEarlierRound(t *testing.T) {
	tests := []struct {
		name    string
		review  ReviewIndex
		screens map[ReviewIndex]Count
		opened  map[ReviewIndex]map[ScreenIndex]LedgerRead
		want    Replacing
		wantErr string
	}{
		{name: "when ParseEarlierRound with the first round then returns no screen to replace", review: 0, want: ReplacingNone{}, wantErr: `<nil>`},
		{name: "when ParseEarlierRound with no earlier round that started a screen then returns no screen to replace", review: 2, screens: map[ReviewIndex]Count{0: Counted{}, 1: Counted{}}, want: ReplacingNone{}, wantErr: `<nil>`},
		{name: "when ParseEarlierRound with two screens in the round before then returns the second of them", review: 1, screens: map[ReviewIndex]Count{0: Counted{Entries: 2}}, opened: map[ReviewIndex]map[ScreenIndex]LedgerRead{0: {1: Present{Content: []byte(`{"port":4967,"url":"http://localhost:4967","pid":42,"threads":[]}`)}}}, want: ReplacingRound{Earlier: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}}, wantErr: `<nil>`},
		{name: "when ParseEarlierRound with a round before that started no screen then returns the screen of the round before it", review: 2, screens: map[ReviewIndex]Count{0: Counted{Entries: 1}, 1: Counted{}}, opened: map[ReviewIndex]map[ScreenIndex]LedgerRead{0: {0: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966","pid":41,"threads":[]}`)}}}, want: ReplacingRound{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, wantErr: `<nil>`},
		{name: "when ParseEarlierRound with screens that cannot be counted then returns an error", review: 1, screens: map[ReviewIndex]Count{0: Uncountable{Err: errors.New("permission denied")}}, wantErr: `cannot count the review screens of the round of the review 0 in the ledger: permission denied`},
		{name: "when ParseEarlierRound with the screen absent then returns an error", review: 1, screens: map[ReviewIndex]Count{0: Counted{Entries: 1}}, opened: map[ReviewIndex]map[ScreenIndex]LedgerRead{0: {0: Absent{}}}, wantErr: `the ledger is broken: it holds no review screen 0 of the round of the review 0`},
		{name: "when ParseEarlierRound with the screen unreadable then returns an error", review: 1, screens: map[ReviewIndex]Count{0: Counted{Entries: 1}}, opened: map[ReviewIndex]map[ScreenIndex]LedgerRead{0: {0: Unreadable{Err: errors.New("permission denied")}}}, wantErr: `cannot read the review screen 0 of the round of the review 0 in the ledger: permission denied`},
		{name: "when ParseEarlierRound with the screen recorded without its pid then returns an error", review: 1, screens: map[ReviewIndex]Count{0: Counted{Entries: 1}}, opened: map[ReviewIndex]map[ScreenIndex]LedgerRead{0: {0: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966","threads":[]}`)}}}, wantErr: `the ledger is broken: the review screen 0 of the round of the review 0: the review screen gave no port, url and pid in {"port":4966,"url":"http://localhost:4966","threads":[]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEarlierRound(tt.review, func(review ReviewIndex) Count {
				return tt.screens[review]
			}, func(review ReviewIndex, index ScreenIndex) LedgerRead {
				return tt.opened[review][index]
			})

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestReplaced(t *testing.T) {
	tests := []struct {
		name        string
		replacing   Replacing
		answers     error
		signal      error
		opened      Opened
		want        []string
		wantAsked   []Port
		wantSignals []Pid
		wantErr     string
	}{
		{name: "when Replaced with no screen to replace then returns no line asking and signalling nothing", replacing: ReplacingNone{}, answers: nil, signal: nil, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: nil, wantAsked: nil, wantSignals: nil, wantErr: `<nil>`},
		{name: "when Replaced with a screen of the round found stopped then returns no line asking and signalling nothing", replacing: ReplacingStopped{}, answers: nil, signal: nil, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: nil, wantAsked: nil, wantSignals: nil, wantErr: `<nil>`},
		{name: "when Replaced with a screen of the round started again that does not answer then returns no line signalling nothing", replacing: ReplacingRestarted{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, answers: errors.New("exit status 1"), signal: nil, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: nil, wantAsked: []Port{4966}, wantSignals: nil, wantErr: `<nil>`},
		{name: "when Replaced with a screen of the round started again that answers then returns no line signalling its pid", replacing: ReplacingRestarted{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, answers: nil, signal: nil, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: nil, wantAsked: []Port{4966}, wantSignals: []Pid{41}, wantErr: `<nil>`},
		{name: "when Replaced with a screen of the round started again that cannot be signalled then returns a line naming it by its url and pid", replacing: ReplacingRestarted{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, answers: nil, signal: errors.New("operation not permitted"), opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: []string{"the earlier review screen at http://localhost:4966, of the process 41, cannot be stopped (operation not permitted), so it still takes what the human writes there, which aoni does not record; close it and go on in the new review screen at http://localhost:4967"}, wantAsked: []Port{4966}, wantSignals: []Pid{41}, wantErr: `<nil>`},
		{name: "when Replaced with a screen of an earlier round that answers then returns a line saying its url is stopped and what was written there is not recorded", replacing: ReplacingRound{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, answers: nil, signal: nil, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: []string{"the review screen of the earlier round at http://localhost:4966 is stopped, and what the human wrote there since its last sync is not recorded; the human writes it again in the new review screen at http://localhost:4967 if it is still meant"}, wantAsked: []Port{4966}, wantSignals: []Pid{41}, wantErr: `<nil>`},
		{name: "when Replaced with a screen of an earlier round that does not answer then returns a line saying its url is stopped signalling nothing", replacing: ReplacingRound{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, answers: errors.New("exit status 1"), signal: nil, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: []string{"the review screen of the earlier round at http://localhost:4966 is stopped, and what the human wrote there since its last sync is not recorded; the human writes it again in the new review screen at http://localhost:4967 if it is still meant"}, wantAsked: []Port{4966}, wantSignals: nil, wantErr: `<nil>`},
		{name: "when Replaced with a screen of an earlier round that cannot be signalled then returns a line naming it by its url and pid", replacing: ReplacingRound{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, answers: nil, signal: errors.New("operation not permitted"), opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: []string{"the earlier review screen at http://localhost:4966, of the process 41, cannot be stopped (operation not permitted), so it still takes what the human writes there, which aoni does not record; close it and go on in the new review screen at http://localhost:4967"}, wantAsked: []Port{4966}, wantSignals: []Pid{41}, wantErr: `<nil>`},
		{name: "when Replaced with a screen of the round started again on the port of the new screen then returns no line asking and signalling nothing", replacing: ReplacingRestarted{Earlier: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 41}}, answers: nil, signal: nil, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: nil, wantAsked: nil, wantSignals: nil, wantErr: `<nil>`},
		{name: "when Replaced with a screen of an earlier round on the port of the new screen then returns a line saying its url is stopped asking and signalling nothing", replacing: ReplacingRound{Earlier: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 41}}, answers: nil, signal: nil, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: []string{"the review screen of the earlier round at http://localhost:4967 is stopped, and what the human wrote there since its last sync is not recorded; the human writes it again in the new review screen at http://localhost:4967 if it is still meant"}, wantAsked: nil, wantSignals: nil, wantErr: `<nil>`},
		{name: "when Replaced with a screen of the round started again answering on its own port whose process has finished then returns a line naming it by its url and pid", replacing: ReplacingRestarted{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, answers: nil, signal: os.ErrProcessDone, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: []string{"the earlier review screen at http://localhost:4966, of the process 41, cannot be stopped (os: process already finished), so it still takes what the human writes there, which aoni does not record; close it and go on in the new review screen at http://localhost:4967"}, wantAsked: []Port{4966}, wantSignals: []Pid{41}, wantErr: `<nil>`},
		{name: "when Replaced with a screen of an earlier round answering on its own port whose process has finished then returns a line naming it by its url and pid", replacing: ReplacingRound{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, answers: nil, signal: os.ErrProcessDone, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: []string{"the earlier review screen at http://localhost:4966, of the process 41, cannot be stopped (os: process already finished), so it still takes what the human writes there, which aoni does not record; close it and go on in the new review screen at http://localhost:4967"}, wantAsked: []Port{4966}, wantSignals: []Pid{41}, wantErr: `<nil>`},
		{name: "when Replaced with a screen replaced in no way then returns an error", replacing: nil, answers: nil, signal: nil, opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}, want: nil, wantAsked: nil, wantSignals: nil, wantErr: `the earlier review screen is replaced in no known way: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var asked []Port
			var signals []Pid

			got, err := Replaced(tt.replacing, func(port Port) error {
				asked = append(asked, port)
				return tt.answers
			}, func(pid Pid) error {
				signals = append(signals, pid)
				return tt.signal
			}, tt.opened)

			if !reflect.DeepEqual(got, tt.want) || !reflect.DeepEqual(asked, tt.wantAsked) || !reflect.DeepEqual(signals, tt.wantSignals) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %q, asked %v, signals %v, %v, want %q, asked %v, signals %v, %v", got, asked, signals, err, tt.want, tt.wantAsked, tt.wantSignals, tt.wantErr)
			}
		})
	}
}
