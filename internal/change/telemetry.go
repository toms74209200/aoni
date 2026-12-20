package change

import (
	"bytes"
	"fmt"
	"slices"
)

//sumtype:decl
type Telemetry interface {
	telemetry()
}

type Unmeasured struct {
	Records Records
}

type Measured struct {
	Measures Measures
	Listed   []MustThread
	Earlier  []Statistic
	Records  Records
}

type Records []byte

type Reviewed struct{}

func (Unmeasured) telemetry() {}
func (Measured) telemetry()   {}
func (Reviewed) telemetry()   {}

func ParseTelemetry(recorded Count, read func(StatisticIndex) LedgerRead, branch string, created Known) (Telemetry, []Statistic, error) {
	count, err := entries("statistics", recorded)
	if err != nil {
		return nil, nil, err
	}
	telemetry := Telemetry(Unmeasured{Records: Records{}})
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
		switch t := telemetry.(type) {
		case Unmeasured:
			switch s := parsed.(type) {
			case MergedChange:
				records := append(append(t.Records, bytes.TrimSpace(content)...), '\n')
				telemetry = Unmeasured{Records: records}
				if s.Change == branch && s.Creation == created.Entry {
					telemetry = Measured{Measures: s.Measures, Listed: s.Listed, Earlier: slices.Clip(history), Records: slices.Clip(records)}
				}
			case WorkflowReview, HumanDirection:
			}
		case Measured:
			switch s := parsed.(type) {
			case WorkflowReview:
				switch r := ParseReviewTarget(history, s).(type) {
				case Targeted:
					if r.Change.Change == branch && r.Change.Creation == created.Entry {
						telemetry = Reviewed{}
					}
				case Untargeted:
				}
			case MergedChange, HumanDirection:
			}
		case Reviewed:
		}
		history = append(history, parsed)
	}
	return telemetry, history, nil
}
