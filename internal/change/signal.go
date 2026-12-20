package change

//sumtype:decl
type Signal interface {
	signal()
}

type Quiet struct{}

type Outlying struct {
	Outlier Outlier
	More    []Outlier
	Costly  CostVerdict
}

type CostlyOnly struct {
	Costly Costly
}

func (Quiet) signal()      {}
func (Outlying) signal()   {}
func (CostlyOnly) signal() {}

func ParseSignal(outliers []Outlier, verdict CostVerdict) Signal {
	if len(outliers) > 0 {
		return Outlying{Outlier: outliers[0], More: outliers[1:], Costly: verdict}
	}
	switch v := verdict.(type) {
	case Costly:
		return CostlyOnly{Costly: v}
	case Cheap:
	}
	return Quiet{}
}
