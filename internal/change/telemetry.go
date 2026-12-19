package change

import "fmt"

//sumtype:decl
type Telemetry interface {
	telemetry()
}

type Unmeasured struct {
	Next    StatisticIndex
	Earlier []Statistic
}

type Measured struct {
	Next     StatisticIndex
	Measures Measures
	Listed   []MustThread
	Earlier  []Statistic
	History  []Statistic
}

type Reviewed struct {
	History []Statistic
}

func (Unmeasured) telemetry() {}
func (Measured) telemetry()   {}
func (Reviewed) telemetry()   {}

func ParseTelemetry(recorded Count, read func(StatisticIndex) LedgerRead, branch string, created Known) (Telemetry, error) {
	count, err := entries("statistics", recorded)
	if err != nil {
		return nil, err
	}
	telemetry := Telemetry(Unmeasured{Earlier: []Statistic{}})
	history := []Statistic{}
	for index := range StatisticIndex(count) {
		content, err := present(fmt.Sprintf("statistic %d", index), read(index))
		if err != nil {
			return nil, err
		}
		parsed, err := ParseStatistic(content)
		if err != nil {
			return nil, fmt.Errorf("the ledger is broken: the statistic %d: %w", index, err)
		}
		history = append(history, parsed)
		switch t := telemetry.(type) {
		case Unmeasured:
			switch s := parsed.(type) {
			case MergedChange:
				if s.Change == branch && s.Creation == created.Entry {
					telemetry = Measured{Next: index + 1, Measures: s.Measures, Listed: s.Listed, Earlier: t.Earlier}
					continue
				}
			case WorkflowReview, HumanDirection:
			}
			t.Earlier = append(t.Earlier, parsed)
			t.Next = index + 1
			telemetry = t
		case Measured:
			switch parsed.(type) {
			case WorkflowReview:
				telemetry = Reviewed{}
				continue
			case MergedChange, HumanDirection:
			}
			t.Next = index + 1
			telemetry = t
		case Reviewed:
		}
	}
	switch t := telemetry.(type) {
	case Measured:
		t.History = history
		return t, nil
	case Reviewed:
		t.History = history
		return t, nil
	case Unmeasured:
	}
	return telemetry, nil
}
