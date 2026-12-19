//go:build small

package change

import (
	"fmt"
	"reflect"
	"strconv"
	"testing"
)

func TestParseReviewJudgment(t *testing.T) {
	tests := []struct {
		name       string
		lines      []Tally
		reviews    []int
		directions []int
		judged     int
		want       ReviewJudgment
		wantRaised []string
		wantEffect map[string]Trend
	}{
		{name: "when ParseReviewJudgment with a workflow review that did not improve its measure then returns it failed", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, judged: 0, want: ReviewFailed{}, wantRaised: []string{"10"}, wantEffect: map[string]Trend{"rounds": Unchanged{}, "must-findings": Unchanged{}, "failed-runs": Unchanged{}, "stuck": Unchanged{}, "questions": Unchanged{}, "changed-lines": Unchanged{}, "lead-time": Unchanged{}, "must-threads": Unchanged{}, "shift-right-threads": Unchanged{}}},
		{name: "when ParseReviewJudgment with a workflow review that made its measure worse then returns it failed", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30}, reviews: []int{11}, directions: []int{}, judged: 0, want: ReviewFailed{}, wantRaised: []string{"10"}, wantEffect: map[string]Trend{"rounds": Unchanged{}, "must-findings": Unchanged{}, "failed-runs": Unchanged{}, "stuck": Unchanged{}, "questions": Unchanged{}, "changed-lines": Worse{}, "lead-time": Unchanged{}, "must-threads": Unchanged{}, "shift-right-threads": Unchanged{}}},
		{name: "when ParseReviewJudgment with a workflow review that improved its measure then returns it improved", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{11}, directions: []int{}, judged: 0, want: ReviewImproved{}, wantRaised: nil, wantEffect: nil},
		{name: "when ParseReviewJudgment with a workflow review followed by 9 changes then returns it not judged", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9}, reviews: []int{11}, directions: []int{}, judged: 0, want: NotJudged{}, wantRaised: nil, wantEffect: nil},
		{name: "when ParseReviewJudgment with a workflow review followed by another before 10 changes then returns it not judged", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11, 17}, directions: []int{}, judged: 0, want: NotJudged{}, wantRaised: nil, wantEffect: nil},
		{name: "when ParseReviewJudgment with a workflow review of no outlier for fewer than 10 changes before it then returns it not judged", lines: []Tally{1, 2, 3, 4, 5, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{6}, directions: []int{}, judged: 0, want: NotJudged{}, wantRaised: nil, wantEffect: nil},
		{name: "when ParseReviewJudgment with a workflow review before any change then returns it not judged", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{0}, directions: []int{}, judged: 0, want: NotJudged{}, wantRaised: nil, wantEffect: nil},
		{name: "when ParseReviewJudgment with a direction between a workflow review and its changes then returns it failed", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{15}, judged: 0, want: ReviewFailed{}, wantRaised: []string{"10"}, wantEffect: map[string]Trend{"rounds": Unchanged{}, "must-findings": Unchanged{}, "failed-runs": Unchanged{}, "stuck": Unchanged{}, "questions": Unchanged{}, "changed-lines": Unchanged{}, "lead-time": Unchanged{}, "must-threads": Unchanged{}, "shift-right-threads": Unchanged{}}},
		{name: "when ParseReviewJudgment with a workflow review right after another then returns it failed with the change before both", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11, 11}, directions: []int{}, judged: 1, want: ReviewFailed{}, wantRaised: []string{"10"}, wantEffect: map[string]Trend{"rounds": Unchanged{}, "must-findings": Unchanged{}, "failed-runs": Unchanged{}, "stuck": Unchanged{}, "questions": Unchanged{}, "changed-lines": Unchanged{}, "lead-time": Unchanged{}, "must-threads": Unchanged{}, "shift-right-threads": Unchanged{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			history := []Statistic{}
			at := []int{}
			for i, lines := range tt.lines {
				for _, review := range tt.reviews {
					if review == i {
						at = append(at, len(history))
						history = append(history, WorkflowReview{})
					}
				}
				for _, direction := range tt.directions {
					if direction == i {
						history = append(history, HumanDirection{})
					}
				}
				history = append(history, MergedChange{Change: strconv.Itoa(i), Measures: Measures{ChangedLines: lines}})
			}

			got := ParseReviewJudgment(history, at[tt.judged])

			var raised []string
			var judged map[string]Trend
			switch g := got.(type) {
			case ReviewFailed:
				for _, outlier := range g.Review.Outliers {
					raised = append(raised, outlier.Change)
				}
				judged = map[string]Trend{}
				for _, compared := range g.Review.Effect {
					judged[compared.Measure] = compared.Verdict
				}
			case ReviewImproved, NotJudged:
			}
			if reflect.TypeOf(got) != reflect.TypeOf(tt.want) || !reflect.DeepEqual(raised, tt.wantRaised) || !reflect.DeepEqual(judged, tt.wantEffect) {
				t.Errorf("got %s, %v, %v, want %s, %v, %v", fmt.Sprintf("%T", got), raised, judged, fmt.Sprintf("%T", tt.want), tt.wantRaised, tt.wantEffect)
			}
		})
	}
}
