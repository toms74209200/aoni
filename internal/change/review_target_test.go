//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestParseReviewTarget(t *testing.T) {
	tests := []struct {
		name    string
		earlier []Statistic
		review  WorkflowReview
		want    ReviewTarget
	}{
		{name: "when ParseReviewTarget with a review naming no change then returns the latest change before it", earlier: []Statistic{MergedChange{Change: "merged-1"}, MergedChange{Change: "merged-2"}, HumanDirection{}, WorkflowReview{Of: UnnamedChange{}}}, review: WorkflowReview{Of: UnnamedChange{}}, want: Targeted{Change: MergedChange{Change: "merged-2"}, Earlier: []Statistic{MergedChange{Change: "merged-1"}}}},
		{name: "when ParseReviewTarget with a review naming a change before a later one then returns the change it names", earlier: []Statistic{MergedChange{Change: "merged-1"}, MergedChange{Change: "merged-2"}}, review: WorkflowReview{Of: NamedChange{Change: "merged-1"}}, want: Targeted{Change: MergedChange{Change: "merged-1"}, Earlier: []Statistic{}}},
		{name: "when ParseReviewTarget with a review naming a change recorded twice then returns the latest of them", earlier: []Statistic{MergedChange{Change: "merged-1", Creation: "1"}, MergedChange{Change: "merged-1", Creation: "2"}}, review: WorkflowReview{Of: NamedChange{Change: "merged-1"}}, want: Targeted{Change: MergedChange{Change: "merged-1", Creation: "2"}, Earlier: []Statistic{MergedChange{Change: "merged-1", Creation: "1"}}}},
		{name: "when ParseReviewTarget with a review naming a change recorded nowhere before it then returns it untargeted", earlier: []Statistic{MergedChange{Change: "merged-1"}}, review: WorkflowReview{Of: NamedChange{Change: "add-greeting"}}, want: Untargeted{}},
		{name: "when ParseReviewTarget with a review naming no change before any change then returns it untargeted", earlier: []Statistic{HumanDirection{}, WorkflowReview{Of: UnnamedChange{}}}, review: WorkflowReview{Of: UnnamedChange{}}, want: Untargeted{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseReviewTarget(tt.earlier, tt.review)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
