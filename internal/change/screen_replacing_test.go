//go:build small

package change

import (
	"errors"
	"fmt"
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
		name      string
		replacing Replacing
		stopping  ScreenStopping
		url       string
		want      []string
		wantStops []Opened
		wantErr   string
	}{
		{name: "when Replaced with no screen to replace then returns no line stopping nothing", replacing: ReplacingNone{}, want: nil, wantStops: nil, url: "http://localhost:4967", wantErr: `<nil>`},
		{name: "when Replaced with a screen of the round started again that is gone then returns no line", replacing: ReplacingRestarted{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, stopping: ScreenGone{}, want: nil, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, url: "http://localhost:4967", wantErr: `<nil>`},
		{name: "when Replaced with a screen of the round started again that stops then returns no line", replacing: ReplacingRestarted{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, stopping: ScreenStopped{}, want: nil, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, url: "http://localhost:4967", wantErr: `<nil>`},
		{name: "when Replaced with a screen of the round started again that cannot be stopped then returns a line naming it by its url and pid", replacing: ReplacingRestarted{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, stopping: ScreenUnstopped{Err: errors.New("os: process already finished")}, want: []string{"the earlier review screen at http://localhost:4966, of the process 41, cannot be stopped (os: process already finished), so it still takes what the human writes there, which aoni does not record; close it and go on in the new review screen at http://localhost:4967"}, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, url: "http://localhost:4967", wantErr: `<nil>`},
		{name: "when Replaced with a screen of an earlier round that stops then returns a line saying its url is stopped and what was written there is not recorded", replacing: ReplacingRound{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, stopping: ScreenStopped{}, want: []string{"the review screen of the earlier round at http://localhost:4966 is stopped, and what the human wrote there since its last sync is not recorded; the human writes it again in the new review screen at http://localhost:4967 if it is still meant"}, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, url: "http://localhost:4967", wantErr: `<nil>`},
		{name: "when Replaced with a screen of an earlier round that is gone then returns a line saying its url is stopped and what was written there is not recorded", replacing: ReplacingRound{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, stopping: ScreenGone{}, want: []string{"the review screen of the earlier round at http://localhost:4966 is stopped, and what the human wrote there since its last sync is not recorded; the human writes it again in the new review screen at http://localhost:4967 if it is still meant"}, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, url: "http://localhost:4967", wantErr: `<nil>`},
		{name: "when Replaced with a screen of an earlier round that cannot be stopped then returns a line naming it by its url and pid", replacing: ReplacingRound{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, stopping: ScreenUnstopped{Err: errors.New("operation not permitted")}, want: []string{"the earlier review screen at http://localhost:4966, of the process 41, cannot be stopped (operation not permitted), so it still takes what the human writes there, which aoni does not record; close it and go on in the new review screen at http://localhost:4967"}, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, url: "http://localhost:4967", wantErr: `<nil>`},
		{name: "when Replaced with a screen of the round started again stopped in no way then returns an error", replacing: ReplacingRestarted{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, stopping: nil, want: nil, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, url: "http://localhost:4967", wantErr: `the earlier review screen at http://localhost:4966 was stopped in no known way`},
		{name: "when Replaced with a screen of an earlier round stopped in no way then returns an error", replacing: ReplacingRound{Earlier: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, stopping: nil, want: nil, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, url: "http://localhost:4967", wantErr: `the earlier review screen at http://localhost:4966 was stopped in no known way`},
		{name: "when Replaced with a screen replaced in no way then returns an error", replacing: nil, want: nil, wantStops: nil, url: "http://localhost:4967", wantErr: `the earlier review screen is replaced in no known way: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stops []Opened

			got, err := Replaced(tt.replacing, func(screen Opened) ScreenStopping {
				stops = append(stops, screen)
				return tt.stopping
			}, tt.url)

			if !reflect.DeepEqual(got, tt.want) || !reflect.DeepEqual(stops, tt.wantStops) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %q, stops %v, %v, want %q, stops %v, %v", got, stops, err, tt.want, tt.wantStops, tt.wantErr)
			}
		})
	}
}
