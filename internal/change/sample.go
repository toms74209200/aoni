package change

import "math"

//sumtype:decl
type sampling interface {
	sampling()
}

type sample struct {
	mean     float64
	variance float64
	count    int
}

type scant struct{}

func (sample) sampling() {}
func (scant) sampling()  {}

func sampleOf(history []Gauge) sampling {
	logs := make([]float64, 0, len(history))
	for _, gauged := range history {
		switch r := gauged.(type) {
		case Value:
			logs = append(logs, math.Log1p(float64(r)))
		case NoValue:
		}
	}
	if len(logs) < fewestSamples {
		return scant{}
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
	return sample{mean: mean, variance: squares / float64(len(logs)-1), count: len(logs)}
}
