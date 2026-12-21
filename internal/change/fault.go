package change

//sumtype:decl
type Fault interface {
	fault()
}

type Conflicted struct {
	Base     string
	Failures []Failure
	Reviews  []RequestedChange
}

type Rejected struct {
	Failures []Failure
	Changes  ChangesRequested
}

func (ChecksFailed) fault() {}
func (Conflicted) fault()   {}
func (Rejected) fault()     {}
