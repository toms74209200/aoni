//go:build small

package change

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"testing/quick"
	"time"
)

func TestLimitOf(t *testing.T) {
	tests := []struct {
		name    string
		history []Tally
		want    Limit
	}{
		{name: "when limitOf with 1 to 10 then returns the limit of 29.38", history: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, want: Limit{Log: 3.413681280777807}},
		{name: "when limitOf with 1 to 20 then returns the limit of 70.63", history: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}, want: Limit{Log: 4.271560974296456}},
		{name: "when limitOf with zeros only then returns the limit of zero", history: []Tally{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, want: Limit{Log: 0}},
		{name: "when limitOf with ones only then returns the limit of one with no spread", history: []Tally{1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, want: Limit{Log: math.Log1p(1)}},
		{name: "when limitOf with one value far above the rest then returns a limit three deviations above the mean of the logs", history: []Tally{3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 1000}, want: Limit{Log: 6.629090409520692}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := limitOf(tt.history)

			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLimitOfProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when limitOf with alike values then returns the log of the value with no spread", property: func(value uint16, more uint8) bool {
			history := []Tally{Tally(value), Tally(value)}
			for range more {
				history = append(history, Tally(value))
			}
			return limitOf(history) == Limit{Log: math.Log1p(float64(value))}
		}},
		{name: "when limitOf with at most 10 values then returns a limit none of them lies beyond", property: func(first uint16, second uint16, rest []uint16) bool {
			history := []Tally{Tally(first), Tally(second)}
			for _, value := range rest[:min(len(rest), 8)] {
				history = append(history, Tally(value))
			}
			limit := limitOf(history)
			for _, value := range history {
				if math.Log1p(float64(value)) > limit.Log {
					return false
				}
			}
			return true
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

func TestParseLimits(t *testing.T) {
	tests := []struct {
		name  string
		lines []Tally
		want  Baseline
	}{
		{name: "when ParseLimits with no earlier change then returns too few", lines: []Tally{}, want: TooFew{}},
		{name: "when ParseLimits with 9 earlier changes then returns too few", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9}, want: TooFew{}},
		{name: "when ParseLimits with 10 earlier changes then returns the limits drawn from them", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, want: Limits{ChangedLines: Limit{Log: 3.413681280777807}}},
		{name: "when ParseLimits with 30 earlier changes then returns the limits drawn from the latest 20", lines: []Tally{1000, 1000, 1000, 1000, 1000, 1000, 1000, 1000, 1000, 1000, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}, want: Limits{ChangedLines: Limit{Log: 4.271560974296456}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			earlier := []Measures{}
			for _, lines := range tt.lines {
				earlier = append(earlier, Measures{ChangedLines: lines})
			}

			got := ParseLimits(earlier)

			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseLimitsProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseLimits with at least 10 alike earlier changes then returns the limit of each measure at its value", property: func(rounds, musts, failed, stuck, questions, lines, minutes uint16, more uint8) bool {
			alike := Measures{Rounds: Tally(rounds), MustFindings: Tally(musts), FailedRuns: Tally(failed), Stuck: Tally(stuck), Questions: Tally(questions), ChangedLines: Tally(lines), LeadTime: LeadTime(time.Duration(minutes) * time.Minute)}
			earlier := make([]Measures, 0, 10+int(more))
			for range 10 + int(more) {
				earlier = append(earlier, alike)
			}
			return ParseLimits(earlier) == Limits{
				Rounds:       Limit{Log: math.Log1p(float64(rounds))},
				MustFindings: Limit{Log: math.Log1p(float64(musts))},
				FailedRuns:   Limit{Log: math.Log1p(float64(failed))},
				Stuck:        Limit{Log: math.Log1p(float64(stuck))},
				Questions:    Limit{Log: math.Log1p(float64(questions))},
				ChangedLines: Limit{Log: math.Log1p(float64(lines))},
				LeadTime:     Limit{Log: math.Log1p(float64(minutes))},
			}
		}},
		{name: "when ParseLimits with alike earlier changes then returns limits a change at their mean is within", property: func(alike Measures, branch string, more uint8) bool {
			alike.LeadTime = alike.LeadTime / LeadTime(time.Minute) * LeadTime(time.Minute)
			earlier := make([]Measures, 0, 10+int(more))
			for range 10 + int(more) {
				earlier = append(earlier, alike)
			}
			return reflect.DeepEqual(ParseLimits(earlier).Outliers(branch, alike), []Outlier{})
		}},
		{name: "when ParseLimits with alike earlier changes then returns limits a change above them on every measure is beyond in the order of the measures", property: func(rounds, musts, failed, stuck, questions, lines, minutes uint16, branch string) bool {
			alike := Measures{Rounds: Tally(rounds), MustFindings: Tally(musts), FailedRuns: Tally(failed), Stuck: Tally(stuck), Questions: Tally(questions), ChangedLines: Tally(lines), LeadTime: LeadTime(time.Duration(minutes) * time.Minute)}
			earlier := []Measures{alike, alike, alike, alike, alike, alike, alike, alike, alike, alike}
			limits := ParseLimits(earlier)
			above := Measures{Rounds: Tally(rounds) + 1, MustFindings: Tally(musts) + 1, FailedRuns: Tally(failed) + 1, Stuck: Tally(stuck) + 1, Questions: Tally(questions) + 1, ChangedLines: Tally(lines) + 1, LeadTime: LeadTime(time.Duration(minutes)*time.Minute + time.Minute)}
			return reflect.DeepEqual(limits.Outliers(branch, above), []Outlier{
				{Change: branch, Measure: "rounds", Value: Tally(rounds) + 1, Limit: Limit{Log: math.Log1p(float64(rounds))}},
				{Change: branch, Measure: "must-findings", Value: Tally(musts) + 1, Limit: Limit{Log: math.Log1p(float64(musts))}},
				{Change: branch, Measure: "failed-runs", Value: Tally(failed) + 1, Limit: Limit{Log: math.Log1p(float64(failed))}},
				{Change: branch, Measure: "stuck", Value: Tally(stuck) + 1, Limit: Limit{Log: math.Log1p(float64(stuck))}},
				{Change: branch, Measure: "questions", Value: Tally(questions) + 1, Limit: Limit{Log: math.Log1p(float64(questions))}},
				{Change: branch, Measure: "changed-lines", Value: Tally(lines) + 1, Limit: Limit{Log: math.Log1p(float64(lines))}},
				{Change: branch, Measure: "lead-time", Value: Tally(minutes) + 1, Limit: Limit{Log: math.Log1p(float64(minutes))}},
			})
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

func TestOutliers(t *testing.T) {
	tests := []struct {
		name     string
		baseline Baseline
		branch   string
		measures Measures
		want     []Outlier
	}{
		{name: "when Outliers with too few earlier changes then returns no outlier", baseline: TooFew{}, branch: "add-greeting", measures: Measures{Rounds: 100, ChangedLines: 100000, LeadTime: LeadTime(time.Hour)}, want: []Outlier{}},
		{name: "when Outliers with a change at the limits then returns no outlier", baseline: Limits{Rounds: Limit{Log: math.Log1p(1)}, ChangedLines: Limit{Log: math.Log1p(20)}, LeadTime: Limit{Log: math.Log1p(60)}}, branch: "add-greeting", measures: Measures{Rounds: 1, ChangedLines: 20, LeadTime: LeadTime(time.Hour)}, want: []Outlier{}},
		{name: "when Outliers with a change beyond the limit of the changed lines then returns that outlier", baseline: Limits{ChangedLines: Limit{Log: 3.413681280777807}}, branch: "add-greeting", measures: Measures{ChangedLines: 100}, want: []Outlier{{Change: "add-greeting", Measure: "changed-lines", Value: 100, Limit: Limit{Log: 3.413681280777807}}}},
		{name: "when Outliers with a lead time of a minute and a half beyond a limit of zero then returns it in whole minutes", baseline: Limits{}, branch: "add-greeting", measures: Measures{LeadTime: LeadTime(90 * time.Second)}, want: []Outlier{{Change: "add-greeting", Measure: "lead-time", Value: 1, Limit: Limit{}}}},
		{name: "when Outliers with a lead time under a minute beyond a limit of zero then returns no outlier", baseline: Limits{}, branch: "add-greeting", measures: Measures{LeadTime: LeadTime(59 * time.Second)}, want: []Outlier{}},
		{name: "when Outliers with a change beyond the limits of rounds and stuck then returns both in the order of the measures", baseline: Limits{Rounds: Limit{Log: math.Log1p(1)}}, branch: "add-greeting", measures: Measures{Rounds: 2, Stuck: 1}, want: []Outlier{{Change: "add-greeting", Measure: "rounds", Value: 2, Limit: Limit{Log: math.Log1p(1)}}, {Change: "add-greeting", Measure: "stuck", Value: 1, Limit: Limit{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.baseline.Outliers(tt.branch, tt.measures)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestLimitMarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		limit Limit
		want  string
	}{
		{name: "when MarshalJSON with a limit of zero then returns 0", limit: Limit{}, want: `0`},
		{name: "when MarshalJSON with the log of one then returns 1", limit: Limit{Log: math.Log1p(1)}, want: `1`},
		{name: "when MarshalJSON with a limit drawn from 1 to 10 then returns it in the unit of the measure", limit: Limit{Log: 3.413681280777807}, want: `29.37686444790025`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.limit)

			if string(got) != tt.want || err != nil {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}
