package change

import (
	"encoding"
	"math"
	"strconv"
	"time"
)

//sumtype:decl
type ReviewEffect interface {
	Comparisons() []Comparison
	reviewEffect()
}

type NoEffect struct{}

type Effect struct {
	Compared []Comparison
}

type Comparison struct {
	Measure string  `json:"measure"`
	Before  Typical `json:"before"`
	After   Typical `json:"after"`
	Verdict Trend   `json:"verdict"`
}

type Typical struct {
	Log float64
}

//sumtype:decl
type Trend interface {
	encoding.TextMarshaler
	trend()
}

type Improved struct{}

type Unchanged struct{}

type Worse struct{}

func (NoEffect) reviewEffect() {}
func (Effect) reviewEffect()   {}

func (Improved) trend()  {}
func (Unchanged) trend() {}
func (Worse) trend()     {}

func (NoEffect) Comparisons() []Comparison {
	return nil
}

func (e Effect) Comparisons() []Comparison {
	return e.Compared
}

func (t Typical) MarshalJSON() ([]byte, error) {
	return strconv.AppendFloat(nil, math.Expm1(t.Log), 'g', -1, 64), nil
}

func (Improved) MarshalText() ([]byte, error) {
	return []byte("improved"), nil
}

func (Unchanged) MarshalText() ([]byte, error) {
	return []byte("unchanged"), nil
}

func (Worse) MarshalText() ([]byte, error) {
	return []byte("worse"), nil
}

func ParseEffect(earlier []Statistic, current Measures) ReviewEffect {
	for latest := len(earlier) - 1; latest >= 0; latest-- {
		switch earlier[latest].(type) {
		case WorkflowReview:
			before := changesOf(earlier[:latest])
			after := append(changesOf(earlier[latest+1:]), current)
			if min(len(before), len(after)) < fewestSamples {
				return NoEffect{}
			}
			side := func(changes []Measures, of func(Measures) Tally) sample {
				history := make([]Tally, 0, controlWindow)
				for _, measures := range changes[len(changes)-min(len(changes), controlWindow):] {
					history = append(history, of(measures))
				}
				return sampleOf(history)
			}
			judge := func(difference float64, bound float64) Trend {
				switch {
				case difference > bound:
					return Worse{}
				case difference < -bound:
					return Improved{}
				}
				return Unchanged{}
			}
			compared := []Comparison{}
			for _, measure := range []struct {
				name string
				of   func(Measures) Tally
			}{
				{name: "rounds", of: func(m Measures) Tally { return m.Rounds }},
				{name: "must-findings", of: func(m Measures) Tally { return m.MustFindings }},
				{name: "failed-runs", of: func(m Measures) Tally { return m.FailedRuns }},
				{name: "stuck", of: func(m Measures) Tally { return m.Stuck }},
				{name: "questions", of: func(m Measures) Tally { return m.Questions }},
				{name: "changed-lines", of: func(m Measures) Tally { return m.ChangedLines }},
				{name: "lead-time", of: func(m Measures) Tally { return Tally(m.LeadTime / LeadTime(time.Minute)) }},
			} {
				then, since := side(before, measure.of), side(after, measure.of)
				difference := since.mean - then.mean
				bound := controlSigmas * math.Sqrt(then.variance/float64(then.count)+since.variance/float64(since.count))
				compared = append(compared, Comparison{Measure: measure.name, Before: Typical{Log: then.mean}, After: Typical{Log: since.mean}, Verdict: judge(difference, bound)})
			}
			return Effect{Compared: compared}
		case MergedChange:
		}
	}
	return NoEffect{}
}
