package change

//sumtype:decl
type Dropping interface {
	dropping()
}

type Dropped struct{}

type DropFailed struct {
	Err error
}

func (Dropped) dropping()    {}
func (DropFailed) dropping() {}
