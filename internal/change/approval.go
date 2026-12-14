package change

//sumtype:decl
type Approved interface {
	approved()
}

type Unapproved struct{}

type Approval struct {
	Tree string `json:"tree"`
}

func (Unapproved) approved() {}
func (Approval) approved()   {}

func ParseApproval(input []byte) (Approval, error) {
	var approval Approval
	if err := parseStrings("approval", input, map[string]*string{"tree": &approval.Tree}); err != nil {
		return Approval{}, err
	}
	return approval, nil
}
