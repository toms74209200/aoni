package change

//sumtype:decl
type Declaration interface {
	declaration()
}

type Declared struct{}

type Undeclared struct{}

type Unknowable struct {
	Err error
}

func (Declared) declaration()   {}
func (Undeclared) declaration() {}
func (Unknowable) declaration() {}
