package change

import (
	"math"
	"strconv"
	"time"
)

const (
	controlWindow = 20
	fewestSamples = 10
	controlSigmas = 3
)

//sumtype:decl
type Baseline interface {
	Outliers(branch string, measures Measures) []Outlier
	baseline()
}

type TooFew struct{}

type Limits struct {
	Rounds       Limit
	MustFindings Limit
	FailedRuns   Limit
	Stuck        Limit
	Questions    Limit
	ChangedLines Limit
	LeadTime     Limit
}

type Limit struct {
	Log float64
}

type Outlier struct {
	Change  string `json:"change"`
	Measure string `json:"measure"`
	Value   Tally  `json:"value"`
	Limit   Limit  `json:"limit"`
}

func (TooFew) baseline() {}
func (Limits) baseline() {}

func (l Limit) MarshalJSON() ([]byte, error) {
	return strconv.AppendFloat(nil, math.Expm1(l.Log), 'g', -1, 64), nil
}

func ParseLimits(earlier []Measures) Baseline {
	if len(earlier) < fewestSamples {
		return TooFew{}
	}
	latest := earlier[len(earlier)-min(len(earlier), controlWindow):]
	column := func(of func(Measures) Tally) Limit {
		history := make([]Tally, 0, len(latest))
		for _, measures := range latest {
			history = append(history, of(measures))
		}
		return limitOf(history)
	}
	return Limits{
		Rounds:       column(func(m Measures) Tally { return m.Rounds }),
		MustFindings: column(func(m Measures) Tally { return m.MustFindings }),
		FailedRuns:   column(func(m Measures) Tally { return m.FailedRuns }),
		Stuck:        column(func(m Measures) Tally { return m.Stuck }),
		Questions:    column(func(m Measures) Tally { return m.Questions }),
		ChangedLines: column(func(m Measures) Tally { return m.ChangedLines }),
		LeadTime:     column(func(m Measures) Tally { return Tally(m.LeadTime / LeadTime(time.Minute)) }),
	}
}

func limitOf(history []Tally) Limit {
	logs := make([]float64, 0, len(history))
	for _, value := range history {
		logs = append(logs, math.Log1p(float64(value)))
	}
	shifted := 0.0
	for _, logged := range logs {
		shifted += logged - logs[0]
	}
	mean := logs[0] + shifted/float64(len(logs))
	squares := 0.0
	for _, logged := range logs {
		squares += (logged - mean) * (logged - mean)
	}
	return Limit{Log: mean + float64(controlSigmas*math.Sqrt(squares/float64(len(logs)-1)))}
}

func (TooFew) Outliers(string, Measures) []Outlier {
	return []Outlier{}
}

func (l Limits) Outliers(branch string, measures Measures) []Outlier {
	outliers := []Outlier{}
	for _, measured := range []struct {
		name  string
		value Tally
		limit Limit
	}{
		{name: "rounds", value: measures.Rounds, limit: l.Rounds},
		{name: "must-findings", value: measures.MustFindings, limit: l.MustFindings},
		{name: "failed-runs", value: measures.FailedRuns, limit: l.FailedRuns},
		{name: "stuck", value: measures.Stuck, limit: l.Stuck},
		{name: "questions", value: measures.Questions, limit: l.Questions},
		{name: "changed-lines", value: measures.ChangedLines, limit: l.ChangedLines},
		{name: "lead-time", value: Tally(measures.LeadTime / LeadTime(time.Minute)), limit: l.LeadTime},
	} {
		if math.Log1p(float64(measured.value)) > measured.limit.Log {
			outliers = append(outliers, Outlier{Change: branch, Measure: measured.name, Value: measured.value, Limit: measured.limit})
		}
	}
	return outliers
}
