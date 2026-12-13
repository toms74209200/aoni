package change

//sumtype:decl
type Head interface {
	head()
}

type ChangeBranch struct{}

type DefaultBranch struct {
	Name string
}

type Detached struct{}

func (ChangeBranch) head()  {}
func (DefaultBranch) head() {}
func (Detached) head()      {}

type Branches struct {
	Current    string
	RemoteHead string
}

func ParseHead(branches Branches) Head {
	switch branches.Current {
	case "":
		return Detached{}
	case branches.RemoteHead:
		return DefaultBranch{Name: branches.Current}
	}
	return ChangeBranch{}
}
