package change

import "time"

type measure struct {
	name string
	of   func(Measures) Gauge
}

var measureTable = [...]measure{
	{name: "rounds", of: func(m Measures) Gauge { return Value(m.Rounds) }},
	{name: "must-findings", of: func(m Measures) Gauge { return Value(m.MustFindings) }},
	{name: "failed-runs", of: func(m Measures) Gauge { return Value(m.FailedRuns) }},
	{name: "stuck", of: func(m Measures) Gauge { return Value(m.Stuck) }},
	{name: "questions", of: func(m Measures) Gauge { return Value(m.Questions) }},
	{name: "changed-lines", of: func(m Measures) Gauge { return Value(m.ChangedLines) }},
	{name: "lead-time", of: func(m Measures) Gauge { return Value(m.LeadTime / LeadTime(time.Minute)) }},
	{name: "must-threads", of: func(m Measures) Gauge { return Value(m.MustThreads) }},
	{name: "shift-right-threads", of: func(m Measures) Gauge { return Value(m.ShiftRightThreads) }},
	{name: "tokens-per-changed-line", of: func(m Measures) Gauge {
		if m.Tokens == nil {
			return NoValue{}
		}
		spent := m.Tokens.Input + m.Tokens.CacheCreation + m.Tokens.CacheRead + m.Tokens.Output
		if spent == 0 || m.ChangedLines == 0 {
			return NoValue{}
		}
		return Value(float64(spent) / float64(m.ChangedLines))
	}},
}
