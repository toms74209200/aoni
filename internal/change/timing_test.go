//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestParseTiming(t *testing.T) {
	tests := []struct {
		name    string
		elapsed []Elapsed
		want    Timing
	}{
		{name: "when ParseTiming with no checks run then returns Untimed", elapsed: nil, want: Untimed{}},
		{name: "when ParseTiming with checks without a size alone then returns Untimed", elapsed: []Elapsed{{Check: Check{Name: "lint", Size: Unsized{}}, Took: time.Hour}}, want: Untimed{}},
		{name: "when ParseTiming with checks with and without a size then returns the sized ones timed in their order", elapsed: []Elapsed{{Check: Check{Name: "test", Size: Sized{Size: Medium{}}}, Took: 3 * time.Second}, {Check: Check{Name: "lint", Size: Unsized{}}, Took: time.Second}, {Check: Check{Name: "e2e", Size: Sized{Size: Large{}}}, Took: 2 * time.Second}}, want: Timed{Runs: []TimedRun{{Check: "test", Size: Medium{}, Took: 3 * time.Second}, {Check: "e2e", Size: Large{}, Took: 2 * time.Second}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseTiming(tt.elapsed)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestTimedOverruns(t *testing.T) {
	tests := []struct {
		name  string
		timed Timed
		sizes TestSizes
		want  Overruns
	}{
		{name: "when Overruns with a run as long as the time of its size then returns it not over", timed: Timed{Runs: []TimedRun{{Check: "lint", Size: Small{}, Took: time.Second}}}, sizes: TestSizes{Small: time.Second, Medium: time.Hour, Large: time.Hour}, want: Overruns{"lint": false}},
		{name: "when Overruns with a run longer than the time of its size then returns it over", timed: Timed{Runs: []TimedRun{{Check: "lint", Size: Small{}, Took: time.Second + 1}}}, sizes: TestSizes{Small: time.Second, Medium: time.Hour, Large: time.Hour}, want: Overruns{"lint": true}},
		{name: "when Overruns with runs of each size then returns each against the time of its own size", timed: Timed{Runs: []TimedRun{{Check: "unit", Size: Small{}, Took: 2 * time.Second}, {Check: "test", Size: Medium{}, Took: 2 * time.Second}, {Check: "e2e", Size: Large{}, Took: 4 * time.Second}}}, sizes: TestSizes{Small: 3 * time.Second, Medium: time.Second, Large: 3 * time.Second}, want: Overruns{"unit": false, "test": true, "e2e": true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.timed.Overruns(tt.sizes)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseOverruns(t *testing.T) {
	tests := []struct {
		name    string
		count   Count
		records []LedgerRead
		want    []Overruns
		wantErr error
	}{
		{name: "when ParseOverruns with no timed run then returns none", count: Counted{}, records: nil, want: []Overruns{}, wantErr: nil},
		{name: "when ParseOverruns with timed runs then returns them in their order", count: Counted{Entries: 2}, records: []LedgerRead{Present{Content: []byte(`{"lint":true}` + "\n")}, Present{Content: []byte(`{"lint":false,"test":true}`)}}, want: []Overruns{{"lint": true}, {"lint": false, "test": true}}, wantErr: nil},
		{name: "when ParseOverruns with timed runs that cannot be counted then returns the error", count: Uncountable{Err: errors.New("permission denied")}, records: nil, want: nil, wantErr: errors.New("cannot count the timed runs in the ledger: permission denied")},
		{name: "when ParseOverruns with a timed run counted but absent then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Absent{}}, want: nil, wantErr: errors.New("the ledger is broken: it counts 1 timed runs but holds no timed run 0")},
		{name: "when ParseOverruns with a timed run that cannot be read then returns the error", count: Counted{Entries: 1}, records: []LedgerRead{Unreadable{Err: errors.New("permission denied")}}, want: nil, wantErr: errors.New("cannot read the timed run 0 in the ledger: permission denied")},
		{name: "when ParseOverruns with a timed run not read then returns an error", count: Counted{Entries: 1}, records: []LedgerRead{nil}, want: nil, wantErr: errors.New("the timed run 0 in the ledger was not read: <nil>")},
		{name: "when ParseOverruns with a timed run that is JSON null then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Present{Content: []byte(`null`)}}, want: nil, wantErr: errors.New("the ledger is broken: the timed run 0 is not one JSON object of checks and whether they ran over their time: null")},
		{name: "when ParseOverruns with a timed run of the wrong shape then returns the ledger broken", count: Counted{Entries: 1}, records: []LedgerRead{Present{Content: []byte(`{"lint":1}`)}}, want: nil, wantErr: errors.New("the ledger is broken: the timed run 0 is not one JSON object of checks and whether they ran over their time: {\"lint\":1}")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseOverruns(tt.count, func(index TimingIndex) LedgerRead {
				return tt.records[index]
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
