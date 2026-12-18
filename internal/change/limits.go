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

type Limits [len(measureTable)]Fence

//sumtype:decl
type Fence interface {
	fence()
}

type Limit struct {
	Log float64
}

type Unfenced struct{}

type Outlier struct {
	Change  string `json:"change"`
	Measure string `json:"measure"`
	Value   Value  `json:"value"`
	Limit   Limit  `json:"limit"`
}

func (TooFew) baseline() {}
func (Limits) baseline() {}

func (Limit) fence()    {}
func (Unfenced) fence() {}

func (l Limit) MarshalJSON() ([]byte, error) {
	return strconv.AppendFloat(nil, math.Expm1(l.Log), 'g', -1, 64), nil
}

func ParseLimits(records []Statistic) Baseline {
	earlier := changesOf(records)
	if len(earlier) < fewestSamples {
		return TooFew{}
	}
	latest := earlier[len(earlier)-min(len(earlier), controlWindow):]
	var limits Limits
	for i, measure := range measureTable {
		history := make([]Gauge, 0, len(latest))
		for _, measures := range latest {
			history = append(history, measure.of(measures))
		}
		switch logs := sampleOf(history).(type) {
		case sample:
			limits[i] = Limit{Log: logs.mean + controlSigmas*math.Sqrt(logs.variance)}
		case scant:
			limits[i] = Unfenced{}
		}
	}
	return limits
}

func (TooFew) Outliers(string, Measures) []Outlier {
	return []Outlier{}
}

func (l Limits) Outliers(branch string, measures Measures) []Outlier {
	outliers := []Outlier{}
	for i, measure := range measureTable {
		switch limit := l[i].(type) {
		case Limit:
			switch value := measure.of(measures).(type) {
			case Value:
				if math.Log1p(float64(value)) > limit.Log {
					outliers = append(outliers, Outlier{Change: branch, Measure: measure.name, Value: value, Limit: limit})
				}
			case NoValue:
			}
		case Unfenced:
		}
	}
	return outliers
}
