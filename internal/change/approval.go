package change

import (
	"encoding"
	"encoding/json"
	"fmt"
)

//sumtype:decl
type ApprovalRead interface {
	approvalRead()
}

//sumtype:decl
type Approver interface {
	fmt.Stringer
	encoding.TextMarshaler
	approver()
}

type Unapproved struct{}

type Approval struct {
	Tree Tree     `json:"tree"`
	By   Approver `json:"by"`
}

type ApprovedByHuman struct{}

type ApprovedByRule struct{}

func (Unapproved) approvalRead() {}
func (Approval) approvalRead()   {}

func (ApprovedByHuman) approver() {}
func (ApprovedByRule) approver()  {}

func (ApprovedByHuman) String() string {
	return "human"
}

func (ApprovedByRule) String() string {
	return "rule"
}

func (h ApprovedByHuman) MarshalText() ([]byte, error) {
	return []byte(h.String()), nil
}

func (r ApprovedByRule) MarshalText() ([]byte, error) {
	return []byte(r.String()), nil
}

func ParseApproval(input []byte) (Approval, error) {
	fields, err := parseFields("approval", input)
	if err != nil {
		return Approval{}, err
	}
	approval := Approval{By: ApprovedByHuman{}}
	if err := parseObject("the approval", "", "an approval", fields, map[string]field{
		"tree": func(path string, value json.RawMessage) error {
			var id string
			if err := text(&id)(path, value); err != nil {
				return err
			}
			tree, err := ParseTree(id)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			approval.Tree = tree
			return nil
		},
		"by": func(path string, value json.RawMessage) error {
			var name string
			if err := text(&name)(path, value); err != nil {
				return err
			}
			by, known := map[string]Approver{ApprovedByHuman{}.String(): ApprovedByHuman{}, ApprovedByRule{}.String(): ApprovedByRule{}}[name]
			if !known {
				return fmt.Errorf("%s %q is neither %q nor %q", path, name, ApprovedByHuman{}, ApprovedByRule{})
			}
			approval.By = by
			return nil
		},
	}, "by"); err != nil {
		return Approval{}, err
	}
	return approval, nil
}
