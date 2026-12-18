//go:build small

package change

import (
	"reflect"
	"slices"
	"testing"
	"testing/quick"
)

func TestPoliciesReviewNotice(t *testing.T) {
	type unmarked struct {
		ID   PolicyID
		Text string
	}
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ReviewNotice with no policies then returns the notice of no policy marked", property: func() bool {
			return reflect.DeepEqual(Policies{}.ReviewNotice(), UnmarkedNotice{})
		}},
		{name: "when ReviewNotice with no policy marked then returns the notice of no policy marked", property: func(given []unmarked) bool {
			policies := Policies{}
			for _, policy := range given {
				policies = append(policies, Policy{ID: policy.ID, Text: policy.Text, Example: NoExample{}})
			}
			return reflect.DeepEqual(policies.ReviewNotice(), UnmarkedNotice{})
		}},
		{name: "when ReviewNotice with one policy marked among unmarked ones then returns no notice", property: func(given []unmarked, marked unmarked, at uint) bool {
			policies := Policies{}
			for _, policy := range given {
				policies = append(policies, Policy{ID: policy.ID, Text: policy.Text, Example: NoExample{}})
			}
			policies = slices.Insert(policies, int(at%uint(len(policies)+1)), Policy{ID: marked.ID, Text: marked.Text, Example: NoExample{}, Review: true})
			return reflect.DeepEqual(policies.ReviewNotice(), NoReviewNotice{})
		}},
		{name: "when ReviewNotice with several policies all marked then returns no notice", property: func(first, second unmarked, rest []unmarked) bool {
			policies := Policies{}
			for _, policy := range append([]unmarked{first, second}, rest...) {
				policies = append(policies, Policy{ID: policy.ID, Text: policy.Text, Example: NoExample{}, Review: true})
			}
			return reflect.DeepEqual(policies.ReviewNotice(), NoReviewNotice{})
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
