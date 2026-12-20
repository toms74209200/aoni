package change

import (
	"math"
	"strconv"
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

type Limits [len(measureTable)]Limit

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

func ParseLimits(records []Statistic) Baseline {
	earlier := changesOf(records)
	if len(earlier) < fewestSamples {
		return TooFew{}
	}
	latest := earlier[len(earlier)-min(len(earlier), controlWindow):]
	column := func(of func(Measures) Tally) Limit {
		history := make([]Tally, 0, len(latest))
		for _, measures := range latest {
			history = append(history, of(measures))
		}
		logs := sampleOf(history)
		return Limit{Log: logs.mean + controlSigmas*math.Sqrt(logs.variance)}
	}
	var limits Limits
	for i, measure := range measureTable {
		limits[i] = column(measure.of)
	}
	return limits
}

func (TooFew) Outliers(string, Measures) []Outlier {
	return []Outlier{}
}

func (l Limits) Outliers(branch string, measures Measures) []Outlier {
	outliers := []Outlier{}
	for i, measure := range measureTable {
		value := measure.of(measures)
		if math.Log1p(float64(value)) > l[i].Log {
			outliers = append(outliers, Outlier{Change: branch, Measure: measure.name, Value: value, Limit: l[i]})
		}
	}
	return outliers
}
