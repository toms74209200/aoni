package change

//sumtype:decl
type Signal interface {
	signal()
}

type Quiet struct{}

type Raised struct {
	Outliers []Outlier
	Costly   CostVerdict
}

func (Quiet) signal()  {}
func (Raised) signal() {}

func ParseSignal(outliers []Outlier, verdict CostVerdict) Signal {
	switch verdict.(type) {
	case Costly:
	case Cheap:
		if len(outliers) == 0 {
			return Quiet{}
		}
	}
	return Raised{Outliers: outliers, Costly: verdict}
}
