//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestParseSignal(t *testing.T) {
	tests := []struct {
		name     string
		outliers []Outlier
		verdict  CostVerdict
		want     Signal
	}{
		{name: "when ParseSignal with no outlier and a cheap change then returns quiet", outliers: []Outlier{}, verdict: Cheap{}, want: Quiet{}},
		{name: "when ParseSignal with an outlier and a cheap change then returns outlying with the outlier", outliers: []Outlier{{Change: "add-greeting", Measure: "changed-lines", Value: 100, Limit: Limit{Log: 3.4}}}, verdict: Cheap{}, want: Outlying{Outlier: Outlier{Change: "add-greeting", Measure: "changed-lines", Value: 100, Limit: Limit{Log: 3.4}}, More: []Outlier{}, Costly: Cheap{}}},
		{name: "when ParseSignal with two outliers and a cheap change then returns outlying with the first and the more", outliers: []Outlier{{Change: "add-greeting", Measure: "changed-lines", Value: 100, Limit: Limit{Log: 3.4}}, {Change: "add-greeting", Measure: "rounds", Value: 3, Limit: Limit{Log: 1}}}, verdict: Cheap{}, want: Outlying{Outlier: Outlier{Change: "add-greeting", Measure: "changed-lines", Value: 100, Limit: Limit{Log: 3.4}}, More: []Outlier{{Change: "add-greeting", Measure: "rounds", Value: 3, Limit: Limit{Log: 1}}}, Costly: Cheap{}}},
		{name: "when ParseSignal with no outlier and a costly change then returns costly only", outliers: []Outlier{}, verdict: Costly{Change: "add-greeting", Check: "costly", Output: "too costly\n"}, want: CostlyOnly{Costly: Costly{Change: "add-greeting", Check: "costly", Output: "too costly\n"}}},
		{name: "when ParseSignal with an outlier and a costly change then returns outlying with both", outliers: []Outlier{{Change: "add-greeting", Measure: "rounds", Value: 3, Limit: Limit{Log: 1}}}, verdict: Costly{Change: "add-greeting", Check: "costly", Output: "too costly\n"}, want: Outlying{Outlier: Outlier{Change: "add-greeting", Measure: "rounds", Value: 3, Limit: Limit{Log: 1}}, More: []Outlier{}, Costly: Costly{Change: "add-greeting", Check: "costly", Output: "too costly\n"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseSignal(tt.outliers, tt.verdict)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
