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
}

type Reviewed struct{}

func (Unmeasured) telemetry() {}
func (Measured) telemetry()   {}
func (Reviewed) telemetry()   {}

func ParseTelemetry(recorded Count, read func(StatisticIndex) LedgerRead, branch string, created Known) (Telemetry, error) {
	count, err := entries("statistics", recorded)
	if err != nil {
		return nil, err
	}
	telemetry := Telemetry(Unmeasured{Earlier: []Statistic{}})
	for index := range StatisticIndex(count) {
		var content []byte
		switch r := read(index).(type) {
		case Present:
			content = r.Content
		case Absent:
			return nil, fmt.Errorf("the ledger is broken: it counts %d statistics but holds no statistic %d", count, index)
		case Unreadable:
			return nil, fmt.Errorf("cannot read the statistic %d in the ledger: %w", index, r.Err)
		default:
			return nil, fmt.Errorf("the statistic %d in the ledger was not read: %v", index, r)
		}
		parsed, err := ParseStatistic(content)
		if err != nil {
			return nil, fmt.Errorf("the ledger is broken: the statistic %d: %w", index, err)
		}
		switch t := telemetry.(type) {
		case Unmeasured:
			switch s := parsed.(type) {
			case MergedChange:
				if s.Change == branch && s.Creation == created.Entry {
					telemetry = Measured{Next: index + 1, Measures: s.Measures, Listed: s.Listed, Earlier: t.Earlier}
					continue
				}
			case WorkflowReview:
			}
			t.Earlier = append(t.Earlier, parsed)
			t.Next = index + 1
			telemetry = t
		case Measured:
			switch parsed.(type) {
			case WorkflowReview:
				telemetry = Reviewed{}
				continue
			case MergedChange:
			}
			t.Next = index + 1
			telemetry = t
		case Reviewed:
		}
	}
	return telemetry, nil
}
