package change

//sumtype:decl
type Conflict interface {
	conflict()
}

type NoConflict struct{}

type ConflictWith struct {
	Base string `json:"base"`
}

func (NoConflict) conflict()   {}
func (ConflictWith) conflict() {}
