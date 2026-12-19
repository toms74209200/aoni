package change

import (
	"fmt"
	"slices"
)

//sumtype:decl
type Telemetry interface {
	telemetry()
}

type Unmeasured struct{}

type Measured struct {
	Measures Measures
	Listed   []MustThread
	Earlier  []Statistic
}

type Reviewed struct{}

func (Unmeasured) telemetry() {}
func (Measured) telemetry()   {}
func (Reviewed) telemetry()   {}

func ParseTelemetry(recorded Count, read func(StatisticIndex) LedgerRead, branch string, created Known) (Telemetry, []Statistic, error) {
	count, err := entries("statistics", recorded)
	if err != nil {
		return nil, nil, err
	}
	telemetry := Telemetry(Unmeasured{})
	history := []Statistic{}
	for index := range StatisticIndex(count) {
		content, err := present(fmt.Sprintf("statistic %d", index), read(index))
		if err != nil {
			return nil, nil, err
		}
		parsed, err := ParseStatistic(content)
		if err != nil {
			return nil, nil, fmt.Errorf("the ledger is broken: the statistic %d: %w", index, err)
		}
		switch telemetry.(type) {
		case Unmeasured:
			switch s := parsed.(type) {
			case MergedChange:
				if s.Change == branch && s.Creation == created.Entry {
					telemetry = Measured{Measures: s.Measures, Listed: s.Listed, Earlier: slices.Clip(history)}
				}
			case WorkflowReview, HumanDirection:
			}
		case Measured:
			switch parsed.(type) {
			case WorkflowReview:
				telemetry = Reviewed{}
			case MergedChange, HumanDirection:
			}
		case Reviewed:
		}
		history = append(history, parsed)
	}
	return telemetry, history, nil
}
