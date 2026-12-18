package change

//sumtype:decl
type Gauge interface {
	gauge()
}

type Value float64

type NoValue struct{}

func (Value) gauge()   {}
func (NoValue) gauge() {}
