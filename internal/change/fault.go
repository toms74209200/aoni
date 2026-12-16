package change

//sumtype:decl
type Fault interface {
	fault()
}

type Conflicted struct {
	Base     string
	Failures []Failure
}

func (ChecksFailed) fault() {}
func (Conflicted) fault()   {}
