//go:build small

package change

import (
	"encoding/json"
	"reflect"
	"testing"
	"testing/quick"
	"time"
)

func TestParseEffect(t *testing.T) {
	tests := []struct {
		name    string
		lines   []Tally
		reviews []int
		current Measures
		want    ReviewEffect
	}{
		{name: "when ParseEffect with no earlier record then returns no effect", lines: []Tally{}, reviews: []int{}, current: Measures{ChangedLines: 1}, want: NoEffect{}},
		{name: "when ParseEffect with earlier changes and no workflow review then returns no effect", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{}, current: Measures{ChangedLines: 1}, want: NoEffect{}},
		{name: "when ParseEffect with 8 changes after the workflow review then returns no effect", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{11}, current: Measures{ChangedLines: 1}, want: NoEffect{}},
		{name: "when ParseEffect with 9 changes before the workflow review then returns no effect", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{9}, current: Measures{ChangedLines: 1}, want: NoEffect{}},
		{name: "when ParseEffect with a workflow review as the latest record then returns no effect", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100}, reviews: []int{11}, current: Measures{ChangedLines: 1}, want: NoEffect{}},
		{name: "when ParseEffect with 9 changes after the workflow review of 1 line then returns changed lines improved", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{11}, current: Measures{ChangedLines: 1}, want: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}, {Measure: "must-findings", Verdict: Unchanged{}}, {Measure: "failed-runs", Verdict: Unchanged{}}, {Measure: "stuck", Verdict: Unchanged{}}, {Measure: "questions", Verdict: Unchanged{}}, {Measure: "changed-lines", Before: Typical{Log: 2.010675305701377}, After: Typical{Log: 0.6931471805599453}, Verdict: Improved{}}, {Measure: "lead-time", Verdict: Unchanged{}}, {Measure: "must-threads", Verdict: Unchanged{}}, {Measure: "shift-right-threads", Verdict: Unchanged{}}}}},
		{name: "when ParseEffect with 9 changes after the workflow review of 30 lines then returns changed lines worse", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 30, 30, 30, 30, 30, 30, 30, 30, 30}, reviews: []int{11}, current: Measures{ChangedLines: 30}, want: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}, {Measure: "must-findings", Verdict: Unchanged{}}, {Measure: "failed-runs", Verdict: Unchanged{}}, {Measure: "stuck", Verdict: Unchanged{}}, {Measure: "questions", Verdict: Unchanged{}}, {Measure: "changed-lines", Before: Typical{Log: 2.010675305701377}, After: Typical{Log: 3.4339872044851463}, Verdict: Worse{}}, {Measure: "lead-time", Verdict: Unchanged{}}, {Measure: "must-threads", Verdict: Unchanged{}}, {Measure: "shift-right-threads", Verdict: Unchanged{}}}}},
		{name: "when ParseEffect with a difference within three standard errors of sample variances then returns changed lines unchanged", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{11}, current: Measures{ChangedLines: 17}, want: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}, {Measure: "must-findings", Verdict: Unchanged{}}, {Measure: "failed-runs", Verdict: Unchanged{}}, {Measure: "stuck", Verdict: Unchanged{}}, {Measure: "questions", Verdict: Unchanged{}}, {Measure: "changed-lines", Before: Typical{Log: 2.010675305701377}, After: Typical{Log: 0.9128696382935673}, Verdict: Unchanged{}}, {Measure: "lead-time", Verdict: Unchanged{}}, {Measure: "must-threads", Verdict: Unchanged{}}, {Measure: "shift-right-threads", Verdict: Unchanged{}}}}},
		{name: "when ParseEffect with two workflow reviews then returns the effect of the latest", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 100, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{11, 22}, current: Measures{ChangedLines: 1}, want: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}, {Measure: "must-findings", Verdict: Unchanged{}}, {Measure: "failed-runs", Verdict: Unchanged{}}, {Measure: "stuck", Verdict: Unchanged{}}, {Measure: "questions", Verdict: Unchanged{}}, {Measure: "changed-lines", Before: Typical{Log: 1.59361306079639}, After: Typical{Log: 0.6931471805599453}, Verdict: Improved{}}, {Measure: "lead-time", Verdict: Unchanged{}}, {Measure: "must-threads", Verdict: Unchanged{}}, {Measure: "shift-right-threads", Verdict: Unchanged{}}}}},
		{name: "when ParseEffect with more than 20 changes on each side then returns the effect of the latest 20 on each", lines: []Tally{1000, 1000, 1000, 1000, 1000, 1000, 1000, 1000, 1000, 1000, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 100, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{31}, current: Measures{ChangedLines: 1}, want: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}, {Measure: "must-findings", Verdict: Unchanged{}}, {Measure: "failed-runs", Verdict: Unchanged{}}, {Measure: "stuck", Verdict: Unchanged{}}, {Measure: "questions", Verdict: Unchanged{}}, {Measure: "changed-lines", Before: Typical{Log: 2.4651056117379113}, After: Typical{Log: 0.6931471805599453}, Verdict: Improved{}}, {Measure: "lead-time", Verdict: Unchanged{}}, {Measure: "must-threads", Verdict: Unchanged{}}, {Measure: "shift-right-threads", Verdict: Unchanged{}}}}},
		{name: "when ParseEffect with a lower mean and no spread on both sides then returns changed lines improved", lines: []Tally{30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{11}, current: Measures{ChangedLines: 1}, want: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}, {Measure: "must-findings", Verdict: Unchanged{}}, {Measure: "failed-runs", Verdict: Unchanged{}}, {Measure: "stuck", Verdict: Unchanged{}}, {Measure: "questions", Verdict: Unchanged{}}, {Measure: "changed-lines", Before: Typical{Log: 3.4339872044851463}, After: Typical{Log: 0.6931471805599453}, Verdict: Improved{}}, {Measure: "lead-time", Verdict: Unchanged{}}, {Measure: "must-threads", Verdict: Unchanged{}}, {Measure: "shift-right-threads", Verdict: Unchanged{}}}}},
		{name: "when ParseEffect with a higher mean and no spread on both sides then returns changed lines worse", lines: []Tally{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2}, reviews: []int{11}, current: Measures{ChangedLines: 2}, want: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}, {Measure: "must-findings", Verdict: Unchanged{}}, {Measure: "failed-runs", Verdict: Unchanged{}}, {Measure: "stuck", Verdict: Unchanged{}}, {Measure: "questions", Verdict: Unchanged{}}, {Measure: "changed-lines", Before: Typical{Log: 0.6931471805599453}, After: Typical{Log: 1.0986122886681096}, Verdict: Worse{}}, {Measure: "lead-time", Verdict: Unchanged{}}, {Measure: "must-threads", Verdict: Unchanged{}}, {Measure: "shift-right-threads", Verdict: Unchanged{}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			earlier := []Statistic{}
			for i, lines := range tt.lines {
				for _, review := range tt.reviews {
					if review == i {
						earlier = append(earlier, WorkflowReview{})
					}
				}
				earlier = append(earlier, MergedChange{Measures: Measures{ChangedLines: lines}})
			}
			for _, review := range tt.reviews {
				if review == len(tt.lines) {
					earlier = append(earlier, WorkflowReview{})
				}
			}

			got := ParseEffect(earlier, tt.current)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseEffectOfTokensPerChangedLine(t *testing.T) {
	tests := []struct {
		name    string
		earlier []Statistic
		current Measures
		want    ReviewEffect
	}{
		{name: "when ParseEffect with 10 changes with tokens on each side then returns tokens per changed line compared after the other measures", earlier: []Statistic{
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 1000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 2000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 3000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 4000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 5000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 6000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 7000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 8000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 9000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 10000}}},
			WorkflowReview{},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 10}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 20}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 30}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 40}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 50}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 60}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 70}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 80}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 90}}},
		}, current: Measures{ChangedLines: 1, Tokens: &Tokens{Output: 100}}, want: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}, {Measure: "must-findings", Verdict: Unchanged{}}, {Measure: "failed-runs", Verdict: Unchanged{}}, {Measure: "stuck", Verdict: Unchanged{}}, {Measure: "questions", Verdict: Unchanged{}}, {Measure: "changed-lines", Before: Typical{Log: 0.6931471805599453}, After: Typical{Log: 0.6931471805599453}, Verdict: Unchanged{}}, {Measure: "lead-time", Verdict: Unchanged{}}, {Measure: "must-threads", Verdict: Unchanged{}}, {Measure: "shift-right-threads", Verdict: Unchanged{}}, {Measure: "tokens-per-changed-line", Before: Typical{Log: 8.41848935566659}, After: Typical{Log: 3.841578553368075}, Verdict: Improved{}}}}},
		{name: "when ParseEffect with the direction of a human and no workflow review then returns no effect", earlier: []Statistic{
			MergedChange{Measures: Measures{ChangedLines: 1}},
			HumanDirection{Direction: Answer{Answer: "a"}},
		}, current: Measures{ChangedLines: 1}, want: NoEffect{}},
		{name: "when ParseEffect with 9 changes with tokens after the workflow review then returns the effect without tokens per changed line", earlier: []Statistic{
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 1000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 2000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 3000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 4000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 5000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 6000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 7000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 8000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 9000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 10000}}},
			WorkflowReview{},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 10}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 20}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 30}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 40}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 50}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 60}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 70}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 80}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 90}}},
		}, current: Measures{ChangedLines: 1}, want: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}, {Measure: "must-findings", Verdict: Unchanged{}}, {Measure: "failed-runs", Verdict: Unchanged{}}, {Measure: "stuck", Verdict: Unchanged{}}, {Measure: "questions", Verdict: Unchanged{}}, {Measure: "changed-lines", Before: Typical{Log: 0.6931471805599453}, After: Typical{Log: 0.6931471805599453}, Verdict: Unchanged{}}, {Measure: "lead-time", Verdict: Unchanged{}}, {Measure: "must-threads", Verdict: Unchanged{}}, {Measure: "shift-right-threads", Verdict: Unchanged{}}}}},
		{name: "when ParseEffect with 9 changes with tokens before the workflow review then returns the effect without tokens per changed line", earlier: []Statistic{
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 1000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 2000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 3000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 4000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 5000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 6000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 7000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 8000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 9000}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{}}},
			WorkflowReview{},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 10}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 20}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 30}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 40}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 50}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 60}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 70}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 80}}},
			MergedChange{Measures: Measures{ChangedLines: 1, Tokens: &Tokens{Input: 90}}},
		}, current: Measures{ChangedLines: 1, Tokens: &Tokens{Output: 100}}, want: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}, {Measure: "must-findings", Verdict: Unchanged{}}, {Measure: "failed-runs", Verdict: Unchanged{}}, {Measure: "stuck", Verdict: Unchanged{}}, {Measure: "questions", Verdict: Unchanged{}}, {Measure: "changed-lines", Before: Typical{Log: 0.6931471805599453}, After: Typical{Log: 0.6931471805599453}, Verdict: Unchanged{}}, {Measure: "lead-time", Verdict: Unchanged{}}, {Measure: "must-threads", Verdict: Unchanged{}}, {Measure: "shift-right-threads", Verdict: Unchanged{}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseEffect(tt.earlier, tt.current)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseEffectProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseEffect with no workflow review then returns no effect", property: func(changes []Measures, current Measures) bool {
			earlier := make([]Statistic, 0, len(changes))
			for _, measures := range changes {
				earlier = append(earlier, MergedChange{Measures: measures})
			}
			return ParseEffect(earlier, current) == ReviewEffect(NoEffect{})
		}},
		{name: "when ParseEffect with fewer than 10 changes after the workflow review then returns no effect", property: func(before [20]Measures, after []Measures, current Measures) bool {
			earlier := make([]Statistic, 0, len(before)+len(after))
			for _, measures := range before {
				earlier = append(earlier, MergedChange{Measures: measures})
			}
			earlier = append(earlier, WorkflowReview{})
			for _, measures := range after[:min(len(after), 8)] {
				earlier = append(earlier, MergedChange{Measures: measures})
			}
			return ParseEffect(earlier, current) == ReviewEffect(NoEffect{})
		}},
		{name: "when ParseEffect with the same changes on both sides then returns every measure unchanged at the same mean in the order of the measures", property: func(rounds, musts, failed, stuck, questions, lines, minutes, mustThreads, shiftedRight [10]uint16) bool {
			changes := make([]Measures, 0, len(lines))
			for i := range lines {
				changes = append(changes, Measures{Rounds: Tally(rounds[i]), MustFindings: Tally(musts[i]), FailedRuns: Tally(failed[i]), Stuck: Tally(stuck[i]), Questions: Tally(questions[i]), ChangedLines: Tally(lines[i]), LeadTime: LeadTime(time.Duration(minutes[i]) * time.Minute), MustThreads: Tally(mustThreads[i]), ShiftRightThreads: Tally(shiftedRight[i])})
			}
			earlier := make([]Statistic, 0, 2*len(changes))
			for _, measures := range changes {
				earlier = append(earlier, MergedChange{Measures: measures})
			}
			earlier = append(earlier, WorkflowReview{})
			for _, measures := range changes[:len(changes)-1] {
				earlier = append(earlier, MergedChange{Measures: measures})
			}
			names := []string{}
			for _, compared := range ParseEffect(earlier, changes[len(changes)-1]).Comparisons() {
				if compared.Before != compared.After || compared.Verdict != Trend(Unchanged{}) {
					return false
				}
				names = append(names, compared.Measure)
			}
			return reflect.DeepEqual(names, []string{"rounds", "must-findings", "failed-runs", "stuck", "questions", "changed-lines", "lead-time", "must-threads", "shift-right-threads"})
		}},
		{name: "when ParseEffect with the sides swapped then returns the means swapped with the verdict flipped", property: func(lines [2][10]uint16, minutes [2][10]uint16) bool {
			flipped := map[Trend]Trend{Improved{}: Worse{}, Unchanged{}: Unchanged{}, Worse{}: Improved{}}
			effects := [][]Comparison{}
			for _, order := range [][]int{{0, 1}, {1, 0}} {
				earlier := []Statistic{}
				for i := range lines[order[0]] {
					earlier = append(earlier, MergedChange{Measures: Measures{ChangedLines: Tally(lines[order[0]][i]), LeadTime: LeadTime(time.Duration(minutes[order[0]][i]) * time.Minute)}})
				}
				earlier = append(earlier, WorkflowReview{})
				after := []Measures{}
				for i := range lines[order[1]] {
					after = append(after, Measures{ChangedLines: Tally(lines[order[1]][i]), LeadTime: LeadTime(time.Duration(minutes[order[1]][i]) * time.Minute)})
				}
				for _, measures := range after[:len(after)-1] {
					earlier = append(earlier, MergedChange{Measures: measures})
				}
				effects = append(effects, ParseEffect(earlier, after[len(after)-1]).Comparisons())
			}
			for i := range effects[0] {
				if effects[0][i].Before != effects[1][i].After || effects[0][i].After != effects[1][i].Before || flipped[effects[0][i].Verdict] != effects[1][i].Verdict {
					return false
				}
			}
			return len(effects[0]) == len(effects[1]) && len(effects[0]) > 0
		}},
		{name: "when ParseEffect with a lead time then returns it compared in whole minutes", property: func(minutes uint16, seconds uint8) bool {
			earlier := []Statistic{}
			for range 10 {
				earlier = append(earlier, MergedChange{Measures: Measures{LeadTime: LeadTime(time.Duration(minutes) * time.Minute)}})
			}
			earlier = append(earlier, WorkflowReview{})
			for range 9 {
				earlier = append(earlier, MergedChange{Measures: Measures{LeadTime: LeadTime(time.Duration(minutes)*time.Minute + time.Duration(seconds%60)*time.Second)}})
			}
			compared := ParseEffect(earlier, Measures{LeadTime: LeadTime(time.Duration(minutes) * time.Minute)}).Comparisons()
			for _, measure := range compared {
				if measure.Measure == "lead-time" {
					return measure.Before == measure.After && measure.Verdict == Trend(Unchanged{})
				}
			}
			return false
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

func TestComparisons(t *testing.T) {
	tests := []struct {
		name   string
		effect ReviewEffect
		want   []Comparison
	}{
		{name: "when Comparisons with no effect then returns none", effect: NoEffect{}, want: nil},
		{name: "when Comparisons with an effect then returns its comparisons", effect: Effect{Compared: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}}}, want: []Comparison{{Measure: "rounds", Verdict: Unchanged{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.effect.Comparisons()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestComparisonMarshalJSON(t *testing.T) {
	tests := []struct {
		name       string
		comparison Comparison
		want       string
	}{
		{name: "when MarshalJSON with an improved comparison then returns the means in the unit of the measure", comparison: Comparison{Measure: "changed-lines", Before: Typical{Log: 2.0106753057013766}, After: Typical{Log: 0.6931471805599453}, Verdict: Improved{}}, want: `{"measure":"changed-lines","before":6.468359070235536,"after":1,"verdict":"improved"}`},
		{name: "when MarshalJSON with an unchanged comparison of zeros then returns 0", comparison: Comparison{Measure: "rounds", Verdict: Unchanged{}}, want: `{"measure":"rounds","before":0,"after":0,"verdict":"unchanged"}`},
		{name: "when MarshalJSON with a worse comparison then returns worse", comparison: Comparison{Measure: "stuck", Before: Typical{}, After: Typical{Log: 0.6931471805599453}, Verdict: Worse{}}, want: `{"measure":"stuck","before":0,"after":1,"verdict":"worse"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.comparison)

			if string(got) != tt.want || err != nil {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}
