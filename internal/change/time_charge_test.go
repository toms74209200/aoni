//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestParseTimeCharge(t *testing.T) {
	tests := []struct {
		name    string
		earlier []Overruns
		current Overruns
		keeping Timekeeping
		want    TimeCharge
	}{
		{name: "when ParseTimeCharge with no overrun then returns in time with nothing burnt", earlier: nil, current: Overruns{"lint": false}, keeping: Timekeeping{Budget: TimeCount{Violations: 1, Runs: 20}, Stop: TimeCount{Violations: 1, Runs: 5}}, want: TimeCharge{Burnt: []TimeReport{}, Stop: InTime{}}},
		{name: "when ParseTimeCharge with the overruns reaching the budget alone then returns it burnt in time", earlier: []Overruns{{"lint": true}}, current: Overruns{"lint": true}, keeping: Timekeeping{Budget: TimeCount{Violations: 2, Runs: 20}, Stop: TimeCount{Violations: 3, Runs: 5}}, want: TimeCharge{Burnt: []TimeReport{{Check: "lint", Overruns: 2, Counted: 2, Limit: TimeCount{Violations: 2, Runs: 20}}}, Stop: InTime{}}},
		{name: "when ParseTimeCharge with the overruns reaching the stop then returns it out of time", earlier: []Overruns{{"lint": true}}, current: Overruns{"lint": true}, keeping: Timekeeping{Budget: TimeCount{Violations: 3, Runs: 20}, Stop: TimeCount{Violations: 2, Runs: 5}}, want: TimeCharge{Burnt: []TimeReport{}, Stop: OutOfTime{First: TimeReport{Check: "lint", Overruns: 2, Counted: 2, Limit: TimeCount{Violations: 2, Runs: 5}}, Rest: []TimeReport{}}}},
		{name: "when ParseTimeCharge with an overrun before the latest runs then returns it in time", earlier: []Overruns{{"lint": true}, {"lint": false}}, current: Overruns{"lint": true}, keeping: Timekeeping{Budget: TimeCount{Violations: 2, Runs: 2}, Stop: TimeCount{Violations: 2, Runs: 2}}, want: TimeCharge{Burnt: []TimeReport{}, Stop: InTime{}}},
		{name: "when ParseTimeCharge with runs of other checks between the overruns then returns the check out of time", earlier: []Overruns{{"lint": true}, {"test": false}, {"test": false}}, current: Overruns{"lint": true}, keeping: Timekeeping{Budget: TimeCount{Violations: 3, Runs: 20}, Stop: TimeCount{Violations: 2, Runs: 2}}, want: TimeCharge{Burnt: []TimeReport{}, Stop: OutOfTime{First: TimeReport{Check: "lint", Overruns: 2, Counted: 2, Limit: TimeCount{Violations: 2, Runs: 2}}, Rest: []TimeReport{}}}},
		{name: "when ParseTimeCharge with an earlier overrun of a check that did not run now then returns in time", earlier: []Overruns{{"test": true}, {"test": true}}, current: Overruns{"lint": false}, keeping: Timekeeping{Budget: TimeCount{Violations: 1, Runs: 20}, Stop: TimeCount{Violations: 1, Runs: 5}}, want: TimeCharge{Burnt: []TimeReport{}, Stop: InTime{}}},
		{name: "when ParseTimeCharge with several checks over the stop then returns each in the order of their names", earlier: nil, current: Overruns{"test": true, "lint": true}, keeping: Timekeeping{Budget: TimeCount{Violations: 1, Runs: 20}, Stop: TimeCount{Violations: 1, Runs: 1}}, want: TimeCharge{Burnt: []TimeReport{{Check: "lint", Overruns: 1, Counted: 1, Limit: TimeCount{Violations: 1, Runs: 20}}, {Check: "test", Overruns: 1, Counted: 1, Limit: TimeCount{Violations: 1, Runs: 20}}}, Stop: OutOfTime{First: TimeReport{Check: "lint", Overruns: 1, Counted: 1, Limit: TimeCount{Violations: 1, Runs: 1}}, Rest: []TimeReport{{Check: "test", Overruns: 1, Counted: 1, Limit: TimeCount{Violations: 1, Runs: 1}}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseTimeCharge(tt.earlier, tt.current, tt.keeping)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
