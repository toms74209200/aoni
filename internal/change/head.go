package change

import "strings"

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

func ParseHead(current, remoteHead string) Head {
	branch := strings.TrimSuffix(current, "\n")
	switch branch {
	case "":
		return Detached{}
	case strings.TrimSuffix(remoteHead, "\n"):
		return DefaultBranch{Name: branch}
	}
	return ChangeBranch{}
}
