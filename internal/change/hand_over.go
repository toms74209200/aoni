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
		switch r := record.(type) {
		case HumanDirection:
			failed = []FailedReview{}
		case WorkflowReview:
			switch j := ParseReviewJudgment(history[:at], r, history[at+1:]).(type) {
			case ReviewImproved:
				failed = []FailedReview{}
			case ReviewFailed:
				failed = append(failed, j.Review)
			case NotJudged:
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
