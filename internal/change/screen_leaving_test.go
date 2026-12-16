//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseLeftScreen(t *testing.T) {
	tests := []struct {
		name        string
		state       State
		reviews     Count
		screens     map[ReviewIndex]Count
		opened      map[ReviewIndex]map[ScreenIndex]LedgerRead
		want        LastScreen
		wantScreens []ReviewIndex
		wantErr     string
	}{
		{name: "when ParseLeftScreen with the change in HumanReview then returns no screen to stop reading no screen", state: HumanReview{Review: 1}, reviews: Counted{Entries: 2}, screens: map[ReviewIndex]Count{1: Counted{Entries: 1}}, want: NoLastScreen{}, wantScreens: nil, wantErr: `<nil>`},
		{name: "when ParseLeftScreen with the change in Editing and no review then returns no screen to stop reading no screen", state: Editing{}, reviews: Counted{}, want: NoLastScreen{}, wantScreens: nil, wantErr: `<nil>`},
		{name: "when ParseLeftScreen with the change in Editing and no screen recorded then returns no screen to stop", state: Editing{}, reviews: Counted{Entries: 2}, screens: map[ReviewIndex]Count{0: Counted{}, 1: Counted{}}, want: NoLastScreen{}, wantScreens: []ReviewIndex{1, 0}, wantErr: `<nil>`},
		{name: "when ParseLeftScreen with the change in PR and two screens in the last review then returns the second of them", state: PR{}, reviews: Counted{Entries: 2}, screens: map[ReviewIndex]Count{1: Counted{Entries: 2}}, opened: map[ReviewIndex]map[ScreenIndex]LedgerRead{1: {1: Present{Content: []byte(`{"port":4967,"url":"http://localhost:4967","pid":42,"threads":[]}`)}}}, want: RecordedScreen{Review: 1, Index: 1, Opened: Opened{Port: 4967, URL: "http://localhost:4967", Pid: 42}}, wantScreens: []ReviewIndex{1}, wantErr: `<nil>`},
		{name: "when ParseLeftScreen with the change in Merged and the last review that started no screen then returns the screen of the review before it", state: Merged{}, reviews: Counted{Entries: 2}, screens: map[ReviewIndex]Count{0: Counted{Entries: 1}, 1: Counted{}}, opened: map[ReviewIndex]map[ScreenIndex]LedgerRead{0: {0: Present{Content: []byte(`{"port":4966,"url":"http://localhost:4966","pid":41,"threads":[]}`)}}}, want: RecordedScreen{Review: 0, Index: 0, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, wantScreens: []ReviewIndex{1, 0}, wantErr: `<nil>`},
		{name: "when ParseLeftScreen with the change in Abandoned and the reviews that cannot be counted then returns an error", state: Abandoned{}, reviews: Uncountable{Err: errors.New("permission denied")}, want: nil, wantScreens: nil, wantErr: `cannot count the reviews in the ledger: permission denied`},
		{name: "when ParseLeftScreen with the change in no state then returns an error", state: nil, reviews: Counted{Entries: 1}, want: nil, wantScreens: nil, wantErr: `the change is in no state: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var read []ReviewIndex

			got, err := ParseLeftScreen(tt.state, tt.reviews, func(review ReviewIndex) Count {
				read = append(read, review)
				return tt.screens[review]
			}, func(review ReviewIndex, index ScreenIndex) LedgerRead {
				return tt.opened[review][index]
			})

			if !reflect.DeepEqual(got, tt.want) || !reflect.DeepEqual(read, tt.wantScreens) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, read %v, %v, want %#v, read %v, %v", got, read, err, tt.want, tt.wantScreens, tt.wantErr)
			}
		})
	}
}

func TestLeftScreen(t *testing.T) {
	tests := []struct {
		name       string
		last       LastScreen
		claimed    Recording
		stop       error
		want       []string
		wantClaims []RecordedScreen
		wantStops  []Opened
		wantErr    string
	}{
		{name: "when LeftScreen with no screen to stop then returns no line claiming and stopping nothing", last: NoLastScreen{}, claimed: Recorded{}, stop: nil, want: nil, wantClaims: nil, wantStops: nil, wantErr: `<nil>`},
		{name: "when LeftScreen with a screen stopped then returns a line saying its url is stopped and what was written there is not recorded", last: RecordedScreen{Review: 1, Index: 0, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, claimed: Recorded{}, stop: nil, want: []string{"the review screen at http://localhost:4966 is stopped, as the change has left HumanReview, and what the human wrote there since its last sync is not recorded; the human says it in the conversation if it is still meant"}, wantClaims: []RecordedScreen{{Review: 1, Index: 0, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}}, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, wantErr: `<nil>`},
		{name: "when LeftScreen with a screen that cannot be stopped then returns a line naming it by its url and pid with the reason", last: RecordedScreen{Review: 1, Index: 0, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, claimed: Recorded{}, stop: errors.New("operation not permitted"), want: []string{"the review screen at http://localhost:4966, of the process 41, cannot be stopped (operation not permitted), so it still takes what the human writes there, which aoni does not record; close it and say in the conversation what is still meant"}, wantClaims: []RecordedScreen{{Review: 1, Index: 0, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}}, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, wantErr: `<nil>`},
		{name: "when LeftScreen with a screen marked stop then returns no line stopping nothing", last: RecordedScreen{Review: 1, Index: 0, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, claimed: Preempted{}, stop: nil, want: nil, wantClaims: []RecordedScreen{{Review: 1, Index: 0, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}}, wantStops: nil, wantErr: `<nil>`},
		{name: "when LeftScreen with a screen whose stop cannot be marked then returns an error stopping nothing", last: RecordedScreen{Review: 1, Index: 0, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, claimed: RecordFailed{Err: errors.New("permission denied")}, stop: nil, want: nil, wantClaims: []RecordedScreen{{Review: 1, Index: 0, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}}, wantStops: nil, wantErr: `cannot mark in the ledger that aoni stops the review screen at http://localhost:4966: permission denied`},
		{name: "when LeftScreen with no known last screen then returns an error", last: nil, claimed: Recorded{}, stop: nil, want: nil, wantClaims: nil, wantStops: nil, wantErr: `the last review screen was found in no known way: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var claims []RecordedScreen
			var stops []Opened

			got, err := LeftScreen(tt.last, func(screen RecordedScreen) Recording {
				claims = append(claims, screen)
				return tt.claimed
			}, func(opened Opened) error {
				stops = append(stops, opened)
				return tt.stop
			})

			if !reflect.DeepEqual(got, tt.want) || !reflect.DeepEqual(claims, tt.wantClaims) || !reflect.DeepEqual(stops, tt.wantStops) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %q, claims %v, stops %v, %v, want %q, claims %v, stops %v, %v", got, claims, stops, err, tt.want, tt.wantClaims, tt.wantStops, tt.wantErr)
			}
		})
	}
}
