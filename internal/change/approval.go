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

type ApprovedByRule struct {
	Rules []string
}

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
		}{Tree: a.Tree, By: fmt.Sprint(by)})
	case ApprovedByRule:
		return json.Marshal(struct {
			Tree  Tree     `json:"tree"`
			By    string   `json:"by"`
			Rules []string `json:"rules,omitempty"`
		}{Tree: a.Tree, By: fmt.Sprint(by), Rules: by.Rules})
	case ApprovedByUnknown:
		return json.Marshal(struct {
			Tree Tree `json:"tree"`
		}{Tree: a.Tree})
	}
	return nil, fmt.Errorf("the approval has no approver: %v", a.By)
}

func ParseApproval(input []byte) (Approval, error) {
	fields, err := parseFields("approval", input)
	if err != nil {
		return Approval{}, err
	}
	approval := Approval{By: ApprovedByUnknown{}}
	var rules []string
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
		"rules": func(path string, value json.RawMessage) error {
			names, err := parseList(path, value, func(at string, item json.RawMessage) (string, error) {
				var name string
				err := text(&name)(at, item)
				return name, err
			})
			if err != nil {
				return err
			}
			if len(names) == 0 {
				return fmt.Errorf("%s names no rule", path)
			}
			rules = names
			return nil
		},
	}, "by", "rules"); err != nil {
		return Approval{}, err
	}
	if rules == nil {
		return approval, nil
	}
	switch approval.By.(type) {
	case ApprovedByRule:
		return Approval{Tree: approval.Tree, By: ApprovedByRule{Rules: rules}}, nil
	case ApprovedByHuman, ApprovedByUnknown:
	}
	return Approval{}, fmt.Errorf("the approval names the rules %q but is not by %q", rules, ApprovedByRule{})
}
