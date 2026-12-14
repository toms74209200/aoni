package change

//sumtype:decl
type Holding interface {
	holding()
}

type Held struct {
	Release func() error
}

type Unheld struct {
	Err error
}

func (Held) holding()   {}
func (Unheld) holding() {}
