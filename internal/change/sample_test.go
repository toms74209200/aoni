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
		history []Tally
		want    sample
	}{
		{name: "when sampleOf with 1 to 10 then returns the mean and the sample variance of their logs", history: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, want: sample{mean: 1.7502307845873886, variance: 0.3074519503640167, count: 10}},
		{name: "when sampleOf with 0 and 1 then returns the variance over one less than the count", history: []Tally{0, 1}, want: sample{mean: math.Log1p(1) / 2, variance: math.Log1p(1) * math.Log1p(1) / 2, count: 2}},
		{name: "when sampleOf with zeros only then returns no mean with no spread", history: []Tally{0, 0, 0}, want: sample{mean: 0, variance: 0, count: 3}},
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
		{name: "when sampleOf with alike values then returns the log of the value with no spread", property: func(value uint16, more uint8) bool {
			history := []Tally{Tally(value), Tally(value)}
			for range more {
				history = append(history, Tally(value))
			}
			return sampleOf(history) == sample{mean: math.Log1p(float64(value)), variance: 0, count: len(history)}
		}},
		{name: "when sampleOf with values then returns a mean between the least and the most of their logs", property: func(first uint16, rest []uint16) bool {
			history := []Tally{Tally(first)}
			least, most := math.Log1p(float64(first)), math.Log1p(float64(first))
			for _, value := range rest {
				history = append(history, Tally(value))
				least, most = min(least, math.Log1p(float64(value))), max(most, math.Log1p(float64(value)))
			}
			got := sampleOf(history)
			return got.mean >= least && got.mean <= most && got.count == len(history)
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
