package change

import (
	"maps"
	"slices"
)

type TimeCharge struct {
	Burnt []TimeReport
	Stop  TimeStop
}

type TimeReport struct {
	Check    string
	Overruns int
	Counted  int
	Limit    TimeCount
}

//sumtype:decl
type TimeStop interface {
	timeStop()
}

type InTime struct{}

type OutOfTime struct {
	First TimeReport
	Rest  []TimeReport
}

func (InTime) timeStop()    {}
func (OutOfTime) timeStop() {}

func ParseTimeCharge(earlier []Overruns, current Overruns, keeping Timekeeping) TimeCharge {
	charge, spent := TimeCharge{Burnt: []TimeReport{}, Stop: InTime{}}, []TimeReport{}
	for _, check := range slices.Sorted(maps.Keys(current)) {
		history := []bool{}
		for _, run := range earlier {
			if over, ran := run[check]; ran {
				history = append(history, over)
			}
		}
		history = append(history, current[check])
		tallies := []struct {
			limit   TimeCount
			reached *[]TimeReport
		}{{limit: keeping.Stop, reached: &spent}, {limit: keeping.Budget, reached: &charge.Burnt}}
		for _, tally := range tallies {
			counted := history[len(history)-min(len(history), tally.limit.Runs):]
			report := TimeReport{Check: check, Counted: len(counted), Limit: tally.limit}
			for _, over := range counted {
				if over {
					report.Overruns++
				}
			}
			if report.Overruns >= report.Limit.Violations {
				*tally.reached = append(*tally.reached, report)
			}
		}
	}
	if len(spent) > 0 {
		charge.Stop = OutOfTime{First: spent[0], Rest: spent[1:]}
	}
	return charge
}
