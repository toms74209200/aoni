package change

//sumtype:decl
type Count interface {
	count()
}

type Counted struct {
	Entries int
}

type Uncountable struct {
	Err error
}

func (Counted) count()     {}
func (Uncountable) count() {}
