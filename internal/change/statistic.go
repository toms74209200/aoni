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
	Listed   []MustThread      `json:"listed-must-threads,omitempty"`
	Approval *RecordedApproval `json:"approval,omitempty"`
}

type WorkflowReview struct{}

type HumanDirection struct {
	Direction Answer `json:"direction"`
}

func (MergedChange) statistic()   {}
func (WorkflowReview) statistic() {}
func (HumanDirection) statistic() {}

func (WorkflowReview) MarshalJSON() ([]byte, error) {
	return []byte(`{"review":"workflow"}`), nil
}

func changesOf(records []Statistic) []Measures {
	changes := make([]Measures, 0, len(records))
	for _, record := range records {
		switch r := record.(type) {
		case MergedChange:
			changes = append(changes, r.Measures)
		case WorkflowReview, HumanDirection:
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
	if direction, given := fields["direction"]; given {
		answer, err := ParseAnswer(direction)
		if err != nil {
			return nil, fmt.Errorf("the direction of the statistic %s is broken: %w", content, err)
		}
		return HumanDirection{Direction: answer}, nil
	}
	var merged MergedChange
	lacking := func(key string) error {
		return fmt.Errorf("the statistic %s lacks %q", content, key)
	}
	measuredLater := func(string) error {
		return nil
	}
	for _, field := range []struct {
		key    string
		target any
		absent func(string) error
	}{
		{key: "change", target: &merged.Change, absent: lacking},
		{key: "creation", target: &merged.Creation, absent: lacking},
		{key: "rounds", target: &merged.Rounds, absent: lacking},
		{key: "must-findings", target: &merged.MustFindings, absent: lacking},
		{key: "failed-runs", target: &merged.FailedRuns, absent: lacking},
		{key: "stuck", target: &merged.Stuck, absent: lacking},
		{key: "questions", target: &merged.Questions, absent: lacking},
		{key: "changed-lines", target: &merged.ChangedLines, absent: lacking},
		{key: "lead-time", target: &merged.LeadTime, absent: lacking},
		{key: "must-threads", target: &merged.MustThreads, absent: measuredLater},
		{key: "shift-right-threads", target: &merged.ShiftRightThreads, absent: measuredLater},
		{key: "listed-must-threads", target: &merged.Listed, absent: measuredLater},
		{key: "tokens", target: &merged.Tokens, absent: measuredLater},
		{key: "approval", target: &merged.Approval, absent: measuredLater},
	} {
		value, given := fields[field.key]
		if !given {
			if err := field.absent(field.key); err != nil {
				return nil, err
			}
			continue
		}
		if string(value) == "null" {
			return nil, lacking(field.key)
		}
		if err := json.Unmarshal(value, field.target); err != nil {
			return nil, fmt.Errorf("the %q of the statistic %s is broken: %w", field.key, content, err)
		}
	}
	return merged, nil
}
