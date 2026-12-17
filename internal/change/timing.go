package change

import (
	"encoding/json"
	"fmt"
	"time"
)

type Elapsed struct {
	Check Check
	Took  time.Duration
}

//sumtype:decl
type Timing interface {
	timing()
}

type Untimed struct{}

type Timed struct {
	Runs []TimedRun
}

type TimedRun struct {
	Check string
	Size  TestSize
	Took  time.Duration
}

type Overruns map[string]bool

type TimingIndex int

func (Untimed) timing() {}
func (Timed) timing()   {}

func ParseTiming(elapsed []Elapsed) Timing {
	runs := []TimedRun{}
	for _, e := range elapsed {
		switch s := e.Check.Size.(type) {
		case Unsized:
		case Sized:
			runs = append(runs, TimedRun{Check: e.Check.Name, Size: s.Size, Took: e.Took})
		}
	}
	if len(runs) == 0 {
		return Untimed{}
	}
	return Timed{Runs: runs}
}

func (t Timed) Overruns(sizes TestSizes) Overruns {
	overruns := Overruns{}
	for _, run := range t.Runs {
		var limit time.Duration
		switch run.Size.(type) {
		case Small:
			limit = sizes.Small
		case Medium:
			limit = sizes.Medium
		case Large:
			limit = sizes.Large
		}
		overruns[run.Check] = run.Took > limit
	}
	return overruns
}

func ParseOverruns(count Count, record func(TimingIndex) LedgerRead) ([]Overruns, error) {
	recorded, err := entries("timed runs", count)
	if err != nil {
		return nil, err
	}
	runs := make([]Overruns, 0, recorded)
	for index := range TimingIndex(recorded) {
		var content []byte
		switch r := record(index).(type) {
		case Present:
			content = r.Content
		case Absent:
			return nil, fmt.Errorf("the ledger is broken: it counts %d timed runs but holds no timed run %d", recorded, index)
		case Unreadable:
			return nil, fmt.Errorf("cannot read the timed run %d in the ledger: %w", index, r.Err)
		default:
			return nil, fmt.Errorf("the timed run %d in the ledger was not read: %v", index, r)
		}
		var overruns Overruns
		if err := json.Unmarshal(content, &overruns); err != nil || overruns == nil {
			return nil, fmt.Errorf("the ledger is broken: the timed run %d is not one JSON object of checks and whether they ran over their time: %s", index, content)
		}
		runs = append(runs, overruns)
	}
	return runs, nil
}
