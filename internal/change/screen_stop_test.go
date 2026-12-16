//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestStopOnce(t *testing.T) {
	tests := []struct {
		name       string
		screen     RecordedScreen
		claimed    Recording
		stop       error
		want       Stopping
		wantClaims []RecordedScreen
		wantStops  []Opened
		wantErr    string
	}{
		{name: "when StopOnce with the mark claimed and the screen stopped then returns tried having stopped it", screen: RecordedScreen{Review: 1, Index: 2, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, claimed: Recorded{}, stop: nil, want: StopTried{}, wantClaims: []RecordedScreen{{Review: 1, Index: 2, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}}, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, wantErr: `<nil>`},
		{name: "when StopOnce with the mark claimed and the screen not stopped then returns failed with the reason", screen: RecordedScreen{Review: 1, Index: 2, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, claimed: Recorded{}, stop: errors.New("operation not permitted"), want: StopFailed{Err: errors.New("operation not permitted")}, wantClaims: []RecordedScreen{{Review: 1, Index: 2, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}}, wantStops: []Opened{{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, wantErr: `<nil>`},
		{name: "when StopOnce with the mark claimed before then returns skipped stopping nothing", screen: RecordedScreen{Review: 1, Index: 2, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, claimed: Preempted{}, stop: nil, want: StopSkipped{}, wantClaims: []RecordedScreen{{Review: 1, Index: 2, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}}, wantStops: nil, wantErr: `<nil>`},
		{name: "when StopOnce with the mark not recorded then returns an error stopping nothing", screen: RecordedScreen{Review: 1, Index: 2, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, claimed: RecordFailed{Err: errors.New("permission denied")}, stop: nil, want: nil, wantClaims: []RecordedScreen{{Review: 1, Index: 2, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}}, wantStops: nil, wantErr: `cannot mark in the ledger that aoni stops the review screen at http://localhost:4966: permission denied`},
		{name: "when StopOnce with the mark recorded in no way then returns an error stopping nothing", screen: RecordedScreen{Review: 1, Index: 2, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}, claimed: nil, stop: nil, want: nil, wantClaims: []RecordedScreen{{Review: 1, Index: 2, Opened: Opened{Port: 4966, URL: "http://localhost:4966", Pid: 41}}}, wantStops: nil, wantErr: `the stop of the review screen at http://localhost:4966 was marked in no known way: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var claims []RecordedScreen
			var stops []Opened

			got, err := StopOnce(func(screen RecordedScreen) Recording {
				claims = append(claims, screen)
				return tt.claimed
			}, func(opened Opened) error {
				stops = append(stops, opened)
				return tt.stop
			}, tt.screen)

			if !reflect.DeepEqual(got, tt.want) || !reflect.DeepEqual(claims, tt.wantClaims) || !reflect.DeepEqual(stops, tt.wantStops) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, claims %v, stops %v, %v, want %#v, claims %v, stops %v, %v", got, claims, stops, err, tt.want, tt.wantClaims, tt.wantStops, tt.wantErr)
			}
		})
	}
}
