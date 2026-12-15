package change

//sumtype:decl
type Agreeing interface {
	agreeing()
}

type FirstScope struct{}

type Rescoped struct {
	Direction NextDirection
}

func (FirstScope) agreeing() {}
func (Rescoped) agreeing()   {}
