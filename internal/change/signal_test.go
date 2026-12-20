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
		{name: "when ParseSignal with an outlier and a cheap change then returns raised with the outlier", outliers: []Outlier{{Change: "add-greeting", Measure: "changed-lines", Value: 100, Limit: Limit{Log: 3.4}}}, verdict: Cheap{}, want: Raised{Outliers: []Outlier{{Change: "add-greeting", Measure: "changed-lines", Value: 100, Limit: Limit{Log: 3.4}}}, Costly: Cheap{}}},
		{name: "when ParseSignal with no outlier and a costly change then returns raised with the costly", outliers: []Outlier{}, verdict: Costly{Change: "add-greeting", Check: "costly", Output: "too costly\n"}, want: Raised{Outliers: []Outlier{}, Costly: Costly{Change: "add-greeting", Check: "costly", Output: "too costly\n"}}},
		{name: "when ParseSignal with an outlier and a costly change then returns raised with both", outliers: []Outlier{{Change: "add-greeting", Measure: "rounds", Value: 3, Limit: Limit{Log: 1}}}, verdict: Costly{Change: "add-greeting", Check: "costly", Output: "too costly\n"}, want: Raised{Outliers: []Outlier{{Change: "add-greeting", Measure: "rounds", Value: 3, Limit: Limit{Log: 1}}}, Costly: Costly{Change: "add-greeting", Check: "costly", Output: "too costly\n"}}},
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
