package change

import "slices"

//sumtype:decl
type Head interface {
	head()
}

type ChangeBranch struct {
	Name string
}

type DefaultBranch struct {
	Name string
}

type Detached struct{}

func (ChangeBranch) head()  {}
func (DefaultBranch) head() {}
func (Detached) head()      {}

type Branches struct {
	Current     string
	RemoteHeads RemoteHeads
}

func ParseHead(branches Branches) Head {
	switch {
	case branches.Current == "":
		return Detached{}
	case slices.ContainsFunc(branches.RemoteHeads, func(head RemoteHead) bool { return head.Branch == branches.Current }):
		return DefaultBranch{Name: branches.Current}
	}
	return ChangeBranch{Name: branches.Current}
}
