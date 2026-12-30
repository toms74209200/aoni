//go:build small

package change

import (
	"errors"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseReviewOutline(t *testing.T) {
	tests := []struct {
		name    string
		review  Review
		reading PolicyReading
		want    ReviewOutline
		wantErr bool
	}{
		{name: "when ParseReviewOutline with no finding and no policy marked for review then returns none of either", review: Review{}, reading: PoliciesRead{Policies: Policies{{ID: "layout"}}}, want: ReviewOutline{Policies: MarkedPolicies{}, Findings: []FindingOutline{}}},
		{name: "when ParseReviewOutline with policies marked for review among others then returns the marked ones in their order", review: Review{}, reading: PoliciesRead{Policies: Policies{{ID: "functions", Review: true}, {ID: "layout"}, {ID: "tests", Review: true}}}, want: ReviewOutline{Policies: MarkedPolicies{"functions", "tests"}, Findings: []FindingOutline{}}},
		{name: "when ParseReviewOutline with policies that could not be read then returns the findings without policies", review: Review{Findings: []Finding{Nit{Fix: "f"}}}, reading: PoliciesUnread{Err: errors.New("permission denied")}, want: ReviewOutline{Policies: UntoldPolicies{}, Findings: []FindingOutline{LesserOutline{ID: 1, Severity: "nit"}}}},
		{name: "when ParseReviewOutline with must findings then returns the policy of each with what it repeats", review: Review{Findings: []Finding{
			Must{Policy: "tests", Repeats: RepeatsNothing{}}, Must{Policy: "layout", Repeats: RepeatsUndisputed(3)}, Must{Policy: "tests", Repeats: RepeatsDisputed(1)},
		}}, reading: PoliciesRead{}, want: ReviewOutline{Policies: MarkedPolicies{}, Findings: []FindingOutline{
			MustOutline{ID: 1, Policy: "tests", Repeats: RepeatsNothing{}}, MustOutline{ID: 2, Policy: "layout", Repeats: RepeatsUndisputed(3)}, MustOutline{ID: 3, Policy: "tests", Repeats: RepeatsDisputed(1)},
		}}},
		{name: "when ParseReviewOutline with a must finding of a name no policy has then returns an error", review: Review{Findings: []Finding{Must{Policy: "Unit tests", Repeats: RepeatsNothing{}}}}, reading: PoliciesRead{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReviewOutline(tt.review, tt.reading)

			if !reflect.DeepEqual(got, tt.want) || (err != nil) != tt.wantErr {
				t.Errorf("got %+v, %v, want %+v, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseReviewOutlineText(t *testing.T) {
	tests := []struct {
		name   string
		policy Word
		want   []FindingOutline
	}{
		{name: "when ParseReviewOutline with any texts and places then returns the ids, the severities and the policy alone", policy: "tests", want: []FindingOutline{
			MustOutline{ID: 1, Policy: "tests", Repeats: RepeatsNothing{}}, LesserOutline{ID: 2, Severity: "task"}, LesserOutline{ID: 3, Severity: "imo"}, LesserOutline{ID: 4, Severity: "nit"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(evidence, fix, title, alternative, tradeoff Word, cases []Word, file string, line int) bool {
				place := []Place{FileLine{File: file, Line: line, Side: NewSide{}}}
				must := Must{Policy: tt.policy, At: place, Evidence: evidence, Fix: fix, CausedBy: place, Repeats: RepeatsNothing{}}
				got, err := ParseReviewOutline(Review{Findings: []Finding{must, Task{Title: title, Cases: cases}, Imo{Alternative: alternative, Tradeoff: tradeoff}, Nit{Fix: fix}}}, PoliciesRead{})
				return err == nil && reflect.DeepEqual(got.Findings, tt.want)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
