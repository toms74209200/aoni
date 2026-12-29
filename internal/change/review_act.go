package change

//sumtype:decl
type ReviewAct interface {
	reviewAct()
}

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

type DisputedFinding struct {
	ID FindingID
}

type ReviewTrace struct {
	At     Instant
	Review ReviewIndex
	Act    ReviewAct
}

func (MarkedPolicies) policiesOfReview() {}
func (UntoldPolicies) policiesOfReview() {}

func (ReviewOutline) reviewAct()   {}
func (Resolution) reviewAct()      {}
func (DisputedFinding) reviewAct() {}

func ParseReviewOutline(review Review, reading PolicyReading) ReviewOutline {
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
			outline.Findings = append(outline.Findings, MustOutline{ID: id, Policy: PolicyID(f.Policy), Repeats: f.Repeats})
		case Task:
			outline.Findings = append(outline.Findings, LesserOutline{ID: id, Severity: LesserTask})
		case Imo:
			outline.Findings = append(outline.Findings, LesserOutline{ID: id, Severity: LesserImo})
		case Nit:
			outline.Findings = append(outline.Findings, LesserOutline{ID: id, Severity: LesserNit})
		}
	}
	return outline
}
