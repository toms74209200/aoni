package change

import "math"

type sample struct {
	mean     float64
	variance float64
	count    int
}

func sampleOf(history []Tally) sample {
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
	return sample{mean: mean, variance: squares / float64(len(logs)-1), count: len(logs)}
}
