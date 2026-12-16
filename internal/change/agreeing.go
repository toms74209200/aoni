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

//sumtype:decl
type Scope interface {
	scope()
}

type Unscoped struct {
	Agreeing Agreeing
}

type Scoped struct {
	Decisions Decisions
}

func (Unscoped) scope() {}
func (Scoped) scope()   {}
