package change

import (
	"encoding/json"
	"fmt"
)

type StatisticIndex int

//sumtype:decl
type Statistic interface {
	statistic()
}

type MergedChange struct {
	Change   string `json:"change"`
	Creation string `json:"creation"`
	Measures
}

type WorkflowReview struct{}

func (MergedChange) statistic()   {}
func (WorkflowReview) statistic() {}

func (WorkflowReview) MarshalJSON() ([]byte, error) {
	return []byte(`{"review":"workflow"}`), nil
}

func changesOf(records []Statistic) []Measures {
	changes := make([]Measures, 0, len(records))
	for _, record := range records {
		switch r := record.(type) {
		case MergedChange:
			changes = append(changes, r.Measures)
		case WorkflowReview:
		}
	}
	return changes
}

func ParseStatistic(content []byte) (Statistic, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(content, &fields); err != nil {
		return nil, fmt.Errorf("the statistic is not one JSON object of measures: %w", err)
	}
	if fields == nil {
		return nil, fmt.Errorf("the statistic is not one JSON object of measures: %s", content)
	}
	if review, given := fields["review"]; given {
		var name string
		if err := json.Unmarshal(review, &name); err != nil {
			return nil, fmt.Errorf("the review of the statistic %s is not a string: %w", content, err)
		}
		if name != "workflow" {
			return nil, fmt.Errorf("the statistic records the review %q, which is not of the workflow", name)
		}
		return WorkflowReview{}, nil
	}
	var merged MergedChange
	for _, field := range []struct {
		key    string
		target any
	}{
		{key: "change", target: &merged.Change},
		{key: "creation", target: &merged.Creation},
		{key: "rounds", target: &merged.Rounds},
		{key: "must-findings", target: &merged.MustFindings},
		{key: "failed-runs", target: &merged.FailedRuns},
		{key: "stuck", target: &merged.Stuck},
		{key: "questions", target: &merged.Questions},
		{key: "changed-lines", target: &merged.ChangedLines},
		{key: "lead-time", target: &merged.LeadTime},
	} {
		value, given := fields[field.key]
		if !given || string(value) == "null" {
			return nil, fmt.Errorf("the statistic %s lacks %q", content, field.key)
		}
		if err := json.Unmarshal(value, field.target); err != nil {
			return nil, fmt.Errorf("the %q of the statistic %s is broken: %w", field.key, content, err)
		}
	}
	return merged, nil
}
