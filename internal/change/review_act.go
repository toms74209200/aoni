package change

import "fmt"

//sumtype:decl
type PoliciesOfReview interface {
	policiesOfReview()
}

type MarkedPolicies []PolicyID

type UntoldPolicies struct{}

type ReviewOutline struct {
	Policies PoliciesOfReview
	Findings []FindingOutline
}

type RecordedReview struct {
	At      Instant
	Review  ReviewIndex
	Outline ReviewOutline
}

type SettledFinding struct {
	At         Instant
	Review     ReviewIndex
	Resolution Resolution
}

type DisputedFinding struct {
	At     Instant
	Review ReviewIndex
	ID     FindingID
}

func (MarkedPolicies) policiesOfReview() {}
func (UntoldPolicies) policiesOfReview() {}

func ParseReviewOutline(review Review, reading PolicyReading) (ReviewOutline, error) {
	outline := ReviewOutline{Policies: UntoldPolicies{}, Findings: make([]FindingOutline, 0, len(review.Findings))}
	switch r := reading.(type) {
	case PoliciesRead:
		marked := MarkedPolicies{}
		for _, policy := range r.Policies {
			if policy.Review {
				marked = append(marked, policy.ID)
			}
		}
		outline.Policies = marked
	case PoliciesUnread:
	}
	for index, finding := range review.Findings {
		id := FindingID(index + 1)
		switch f := finding.(type) {
		case Must:
			policy, err := parsePolicyID(string(f.Policy))
			if err != nil {
				return ReviewOutline{}, fmt.Errorf("the finding %d is of the policy %q, which is none: %w", id, f.Policy, err)
			}
			outline.Findings = append(outline.Findings, MustOutline{ID: id, Policy: policy, Repeats: f.Repeats})
		case Task:
			outline.Findings = append(outline.Findings, LesserOutline{ID: id, Severity: LesserTask})
		case Imo:
			outline.Findings = append(outline.Findings, LesserOutline{ID: id, Severity: LesserImo})
		case Nit:
			outline.Findings = append(outline.Findings, LesserOutline{ID: id, Severity: LesserNit})
		}
	}
	return outline, nil
}
