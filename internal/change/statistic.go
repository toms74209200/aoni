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

func ParseStatistic(content []byte) (Statistic, error) {
	var fields struct {
		Review string `json:"review"`
		MergedChange
	}
	if err := json.Unmarshal(content, &fields); err != nil {
		return nil, fmt.Errorf("the statistic is not one JSON object of measures: %w", err)
	}
	switch fields.Review {
	case "":
		return fields.MergedChange, nil
	case "workflow":
		return WorkflowReview{}, nil
	}
	return nil, fmt.Errorf("the statistic records the review %q, which is not of the workflow", fields.Review)
}
