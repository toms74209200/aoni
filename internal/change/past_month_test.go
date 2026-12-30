//go:build small

package change

import (
	"reflect"
	"testing"
	"time"
)

func TestParsePastMonths(t *testing.T) {
	tests := []struct {
		name   string
		listed string
		at     time.Time
		want   []PastMonth
	}{
		{name: "when ParsePastMonths with no ref then returns no month", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), want: []PastMonth{}},
		{name: "when ParsePastMonths with refs of several months then returns each that is over in order with the archives before the clones", listed: "c1\trefs/aoni/telemetry/2026-11/A\nc2\trefs/aoni/telemetry/2026-10/B\nc3\trefs/aoni/telemetry/2026-11/archive-Z\nc4\trefs/aoni/telemetry/2026-10/a\nc5\trefs/aoni/telemetry/2026-11/archive-Y\n", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), want: []PastMonth{
			{Month: "2026-10", Clones: []RemoteRef{{Object: "c2", Name: "refs/aoni/telemetry/2026-10/B"}, {Object: "c4", Name: "refs/aoni/telemetry/2026-10/a"}}},
			{Month: "2026-11", Archives: []RemoteRef{{Object: "c3", Name: "refs/aoni/telemetry/2026-11/archive-Z"}, {Object: "c5", Name: "refs/aoni/telemetry/2026-11/archive-Y"}}, Clones: []RemoteRef{{Object: "c1", Name: "refs/aoni/telemetry/2026-11/A"}}},
		}},
		{name: "when ParsePastMonths with the running month in UTC and one to come then returns neither", listed: "c1\trefs/aoni/telemetry/2026-11/A\nc2\trefs/aoni/telemetry/9999-12/A\n", at: time.Date(2026, 12, 1, 8, 59, 59, 0, time.FixedZone("JST", 9*60*60)), want: []PastMonth{}},
		{name: "when ParsePastMonths with a month in one archive alone then returns it not", listed: "c1\trefs/aoni/telemetry/2026-10/archive-A\n", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), want: []PastMonth{}},
		{name: "when ParsePastMonths with a month in several archives alone then returns it", listed: "c1\trefs/aoni/telemetry/2026-10/archive-A\nc2\trefs/aoni/telemetry/2026-10/archive-B\n", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), want: []PastMonth{{Month: "2026-10", Archives: []RemoteRef{{Object: "c1", Name: "refs/aoni/telemetry/2026-10/archive-A"}, {Object: "c2", Name: "refs/aoni/telemetry/2026-10/archive-B"}}}}},
		{name: "when ParsePastMonths with refs of no month then returns them not", listed: "c1\trefs/aoni/telemetry/2026-00/A\nc2\trefs/aoni/telemetry/2026-10\n", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), want: []PastMonth{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParsePastMonths(tt.listed, tt.at); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
