package change

//sumtype:decl
type HandOver interface {
	handOver()
}

type BudgetLeft struct{}

type HandedOver struct {
	Reviews []FailedReview
}

type FailedReview struct {
	Outliers []Outlier    `json:"outliers"`
	Effect   []Comparison `json:"effect"`
}

func (BudgetLeft) handOver() {}
func (HandedOver) handOver() {}

func ParseHandOver(history []Statistic, settled func() (SettingsFile, error)) (HandOver, error) {
	failed := []FailedReview{}
	for at, record := range history {
		switch record.(type) {
		case HumanDirection:
			failed = []FailedReview{}
		case WorkflowReview:
			outliers := []Outlier{}
		signaled:
			for before := at - 1; before >= 0; before-- {
				switch r := history[before].(type) {
				case MergedChange:
					outliers = ParseLimits(history[:before]).Outliers(r.Change, r.Measures)
					break signaled
				case WorkflowReview, HumanDirection:
				}
			}
			effect := []Comparison{}
			after := 0
		judging:
			for later := at + 1; later < len(history); later++ {
				switch r := history[later].(type) {
				case MergedChange:
					after++
					if after == fewestSamples {
						effect = ParseEffect(history[:later], r.Measures).Comparisons()
						break judging
					}
				case WorkflowReview:
					break judging
				case HumanDirection:
				}
			}
			judged, improved := false, false
			for _, outlier := range outliers {
				for _, compared := range effect {
					if compared.Measure != outlier.Measure {
						continue
					}
					judged = true
					switch compared.Verdict.(type) {
					case Improved:
						improved = true
					case Unchanged, Worse:
					}
				}
			}
			switch {
			case improved:
				failed = []FailedReview{}
			case judged:
				failed = append(failed, FailedReview{Outliers: outliers, Effect: effect})
			}
		case MergedChange:
		}
	}
	if len(failed) == 0 {
		return BudgetLeft{}, nil
	}
	settings, err := settled()
	if err != nil {
		return nil, err
	}
	budget, err := ParseBudget(settings, WorkflowReviewAttempts, 3)
	if err != nil {
		return nil, err
	}
	if len(failed) <= int(budget) {
		return BudgetLeft{}, nil
	}
	return HandedOver{Reviews: failed}, nil
}
