package change

import "fmt"

//sumtype:decl
type ReviewNotice interface {
	reviewNotice()
	fmt.Stringer
}

type NoReviewNotice struct{}

type UnmarkedNotice struct{}

func (NoReviewNotice) reviewNotice() {}
func (UnmarkedNotice) reviewNotice() {}

func (NoReviewNotice) String() string {
	return ""
}

func (UnmarkedNotice) String() string {
	return "no policy under .shampoo/policies/ is marked for review, so AgentReview has no policy to review the change against; a policy is marked for review with review = true in its file under .shampoo/policies/\n"
}

func (p Policies) ReviewNotice() ReviewNotice {
	for _, policy := range p {
		if policy.Review {
			return NoReviewNotice{}
		}
	}
	return UnmarkedNotice{}
}
