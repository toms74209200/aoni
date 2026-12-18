//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestPoliciesReviewNotice(t *testing.T) {
	tests := []struct {
		name     string
		policies Policies
		want     ReviewNotice
	}{
		{name: "when ReviewNotice with no policies then returns the notice of no policy marked", policies: Policies{}, want: UnmarkedNotice{}},
		{name: "when ReviewNotice with no policy marked then returns the notice of no policy marked", policies: Policies{{ID: "tests", Text: "t", Example: NoExample{}}, {ID: "naming", Text: "n", Example: NoExample{}}}, want: UnmarkedNotice{}},
		{name: "when ReviewNotice with one policy marked among unmarked ones then returns no notice", policies: Policies{{ID: "tests", Text: "t", Example: NoExample{}}, {ID: "naming", Text: "n", Example: NoExample{}, Review: true}}, want: NoReviewNotice{}},
		{name: "when ReviewNotice with every policy marked then returns no notice", policies: Policies{{ID: "tests", Text: "t", Example: NoExample{}, Review: true}}, want: NoReviewNotice{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.policies.ReviewNotice()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestReviewNoticeString(t *testing.T) {
	tests := []struct {
		name   string
		notice ReviewNotice
		want   string
	}{
		{name: "when String with the notice of no policy marked then returns a line naming AgentReview and how to mark a policy under .shampoo/policies/", notice: UnmarkedNotice{}, want: "no policy under .shampoo/policies/ is marked for review, so AgentReview has no policy to review the change against; a policy is marked for review with review = true in its file under .shampoo/policies/\n"},
		{name: "when String with no notice then returns nothing", notice: NoReviewNotice{}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.notice.String()

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
