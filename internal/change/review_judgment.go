package change

import "slices"

//sumtype:decl
type ReviewJudgment interface {
	reviewJudgment()
}

type NotJudged struct{}

type ReviewFailed struct {
	Review FailedReview
}

type ReviewImproved struct{}

func (NotJudged) reviewJudgment()      {}
func (ReviewFailed) reviewJudgment()   {}
func (ReviewImproved) reviewJudgment() {}

func ParseReviewJudgment(earlier []Statistic, review WorkflowReview, later []Statistic) ReviewJudgment {
	outliers := []Outlier{}
signaled:
	for before := len(earlier) - 1; before >= 0; before-- {
		switch r := earlier[before].(type) {
		case MergedChange:
			switch c := review.Of.(type) {
			case NamedChange:
				if r.Change != c.Change {
					continue
				}
			case UnnamedChange:
			}
			outliers = ParseLimits(earlier[:before]).Outliers(r.Change, r.Measures)
			break signaled
		case WorkflowReview, HumanDirection:
		}
	}
	effect := []Comparison{}
	after := 0
judging:
	for since := range later {
		switch r := later[since].(type) {
		case MergedChange:
			after++
			if after == fewestSamples {
				effect = ParseEffect(slices.Concat(earlier, []Statistic{review}, later[:since]), r.Measures).Comparisons()
				break judging
			}
		case WorkflowReview:
			break judging
		case HumanDirection:
		}
	}
	var judgment ReviewJudgment = NotJudged{}
	for _, outlier := range outliers {
		for _, compared := range effect {
			if compared.Measure != outlier.Measure {
				continue
			}
			switch compared.Verdict.(type) {
			case Improved:
				return ReviewImproved{}
			case Unchanged, Worse:
				judgment = ReviewFailed{Review: FailedReview{Outliers: outliers, Effect: effect}}
			}
		}
	}
	return judgment
}
