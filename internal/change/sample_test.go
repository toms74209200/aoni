//go:build small

package change

import (
	"math"
	"testing"
	"testing/quick"
)

func TestSampleOf(t *testing.T) {
	tests := []struct {
		name    string
		history []Gauge
		want    sampling
	}{
		{name: "when sampleOf with 1 to 10 then returns the mean and the sample variance of their logs", history: []Gauge{Value(1), Value(2), Value(3), Value(4), Value(5), Value(6), Value(7), Value(8), Value(9), Value(10)}, want: sample{mean: 1.7502307845873886, variance: 0.3074519503640167, count: 10}},
		{name: "when sampleOf with five zeros and five ones then returns the variance over one less than the count", history: []Gauge{Value(0), Value(0), Value(0), Value(0), Value(0), Value(1), Value(1), Value(1), Value(1), Value(1)}, want: sample{mean: math.Log1p(1) / 2, variance: math.Log1p(1) * math.Log1p(1) / 4 * 10 / 9, count: 10}},
		{name: "when sampleOf with zeros only then returns no mean with no spread", history: []Gauge{Value(0), Value(0), Value(0), Value(0), Value(0), Value(0), Value(0), Value(0), Value(0), Value(0)}, want: sample{mean: 0, variance: 0, count: 10}},
		{name: "when sampleOf with a fraction then returns the log of the fraction", history: []Gauge{Value(0.5), Value(0.5), Value(0.5), Value(0.5), Value(0.5), Value(0.5), Value(0.5), Value(0.5), Value(0.5), Value(0.5)}, want: sample{mean: math.Log1p(0.5), variance: 0, count: 10}},
		{name: "when sampleOf with 9 values then returns scant", history: []Gauge{Value(1), Value(2), Value(3), Value(4), Value(5), Value(6), Value(7), Value(8), Value(9)}, want: scant{}},
		{name: "when sampleOf with 10 values and no value then returns the sample of the 10 values", history: []Gauge{Value(1), Value(2), Value(3), Value(4), Value(5), NoValue{}, Value(6), Value(7), Value(8), Value(9), Value(10)}, want: sample{mean: 1.7502307845873886, variance: 0.3074519503640167, count: 10}},
		{name: "when sampleOf with 9 values and no value then returns scant", history: []Gauge{Value(1), Value(2), Value(3), Value(4), NoValue{}, Value(5), Value(6), Value(7), Value(8), Value(9)}, want: scant{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sampleOf(tt.history)

			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestSampleOfProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when sampleOf with at least 10 alike values then returns the log of the value with no spread", property: func(value uint16, more uint8) bool {
			history := []Gauge{}
			for range 10 + int(more) {
				history = append(history, Value(value))
			}
			return sampleOf(history) == sampling(sample{mean: math.Log1p(float64(value)), variance: 0, count: len(history)})
		}},
		{name: "when sampleOf with at least 10 values then returns a mean between the least and the most of their logs", property: func(first [10]uint16, rest []uint16) bool {
			history := []Gauge{}
			least, most := math.Log1p(float64(first[0])), math.Log1p(float64(first[0]))
			for _, value := range append(first[:], rest...) {
				history = append(history, Value(value))
				least, most = min(least, math.Log1p(float64(value))), max(most, math.Log1p(float64(value)))
			}
			got, sampled := sampleOf(history).(sample)
			return sampled && got.mean >= least && got.mean <= most && got.count == len(history)
		}},
		{name: "when sampleOf with fewer than 10 values among any no values then returns scant", property: func(values []uint16, none uint8) bool {
			history := []Gauge{}
			for _, value := range values[:min(len(values), 9)] {
				history = append(history, Value(value))
			}
			for range none {
				history = append(history, NoValue{})
			}
			return sampleOf(history) == sampling(scant{})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
