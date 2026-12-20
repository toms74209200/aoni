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
	switch t := ParseReviewTarget(earlier, review).(type) {
	case Targeted:
		outliers = ParseLimits(t.Earlier).Outliers(t.Change.Change, t.Change.Measures)
	case Untargeted:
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
