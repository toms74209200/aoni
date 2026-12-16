package change

import (
	"encoding/json"
	"fmt"
)

//sumtype:decl
type ApprovalRead interface {
	approvalRead()
}

//sumtype:decl
type Approver interface {
	approver()
}

type Unapproved struct{}

type Approval struct {
	Tree Tree
	By   Approver
}

type ApprovedByHuman struct{}

type ApprovedByRule struct{}

type ApprovedByUnknown struct{}

func (Unapproved) approvalRead() {}
func (Approval) approvalRead()   {}

func (ApprovedByHuman) approver()   {}
func (ApprovedByRule) approver()    {}
func (ApprovedByUnknown) approver() {}

func (ApprovedByHuman) String() string {
	return "human"
}

func (ApprovedByRule) String() string {
	return "rule"
}

func (a Approval) MarshalJSON() ([]byte, error) {
	switch by := a.By.(type) {
	case ApprovedByHuman:
		return json.Marshal(struct {
			Tree Tree   `json:"tree"`
			By   string `json:"by"`
		}{Tree: a.Tree, By: by.String()})
	case ApprovedByRule:
		return json.Marshal(struct {
			Tree Tree   `json:"tree"`
			By   string `json:"by"`
		}{Tree: a.Tree, By: by.String()})
	case ApprovedByUnknown:
	}
	return json.Marshal(struct {
		Tree Tree `json:"tree"`
	}{Tree: a.Tree})
}

func ParseApproval(input []byte) (Approval, error) {
	fields, err := parseFields("approval", input)
	if err != nil {
		return Approval{}, err
	}
	approval := Approval{By: ApprovedByUnknown{}}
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
