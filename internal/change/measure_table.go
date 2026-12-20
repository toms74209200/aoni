package change

import "time"

type measure struct {
	name string
	of   func(Measures) Tally
}

var measureTable = [...]measure{
	{name: "rounds", of: func(m Measures) Tally { return m.Rounds }},
	{name: "must-findings", of: func(m Measures) Tally { return m.MustFindings }},
	{name: "failed-runs", of: func(m Measures) Tally { return m.FailedRuns }},
	{name: "stuck", of: func(m Measures) Tally { return m.Stuck }},
	{name: "questions", of: func(m Measures) Tally { return m.Questions }},
	{name: "changed-lines", of: func(m Measures) Tally { return m.ChangedLines }},
	{name: "lead-time", of: func(m Measures) Tally { return Tally(m.LeadTime / LeadTime(time.Minute)) }},
	{name: "must-threads", of: func(m Measures) Tally { return m.MustThreads }},
	{name: "shift-right-threads", of: func(m Measures) Tally { return m.ShiftRightThreads }},
}
