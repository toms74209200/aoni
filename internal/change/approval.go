package change

import "fmt"

//sumtype:decl
type ApprovalRead interface {
	approvalRead()
}

type Unapproved struct{}

type Approval struct {
	Tree Tree `json:"tree"`
}

func (Unapproved) approvalRead() {}
func (Approval) approvalRead()   {}

func ParseApproval(input []byte) (Approval, error) {
	var id string
	if err := parseStrings("approval", input, map[string]*string{"tree": &id}); err != nil {
		return Approval{}, err
	}
	tree, err := ParseTree(id)
	if err != nil {
		return Approval{}, fmt.Errorf("the \"tree\" of the approval: %w", err)
	}
	return Approval{Tree: tree}, nil
}
