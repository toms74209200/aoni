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

type RecordedApproval struct {
	By Approver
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

func (r RecordedApproval) MarshalJSON() ([]byte, error) {
	switch by := r.By.(type) {
	case ApprovedByHuman:
		return json.Marshal(struct {
			By string `json:"by"`
		}{By: fmt.Sprint(by)})
	case ApprovedByRule:
		return json.Marshal(struct {
			By    string   `json:"by"`
			Rules []string `json:"rules,omitempty"`
		}{By: fmt.Sprint(by), Rules: by.Rules})
	case ApprovedByUnknown:
		return []byte(`{}`), nil
	}
	return nil, fmt.Errorf("the approval has no approver: %v", r.By)
}

func (r *RecordedApproval) UnmarshalJSON(content []byte) error {
	fields, err := parseFields("approval", content)
	if err != nil {
		return err
	}
	by, err := parseApprover(fields)
	if err != nil {
		return err
	}
	delete(fields, "by")
	delete(fields, "rules")
	if err := parseObject("the approval", "", "an approval", fields, map[string]field{}); err != nil {
		return err
	}
	*r = RecordedApproval{By: by}
	return nil
}

func ParseApproval(input []byte) (Approval, error) {
	fields, err := parseFields("approval", input)
	if err != nil {
		return Approval{}, err
	}
	by, err := parseApprover(fields)
	if err != nil {
		return Approval{}, err
	}
	approval := Approval{By: by}
	delete(fields, "by")
	delete(fields, "rules")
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
	}); err != nil {
		return Approval{}, err
	}
	return approval, nil
}

func parseApprover(fields map[string]json.RawMessage) (Approver, error) {
	by, err := parseApproverName(fields)
	if err != nil {
		return nil, err
	}
	value, listed := fields["rules"]
	if !listed {
		return by, nil
	}
	rules, err := parseList("rules", value, func(at string, item json.RawMessage) (string, error) {
		var name string
		err := text(&name)(at, item)
		return name, err
	})
	if err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return nil, fmt.Errorf("rules names no rule")
	}
	switch by.(type) {
	case ApprovedByRule:
		return ApprovedByRule{Rules: rules}, nil
	case ApprovedByHuman, ApprovedByUnknown:
	}
	return nil, fmt.Errorf("the approval names the rules %q but is not by %q", rules, ApprovedByRule{})
}

func parseApproverName(fields map[string]json.RawMessage) (Approver, error) {
	value, named := fields["by"]
	if !named {
		return ApprovedByUnknown{}, nil
	}
	var name string
	if err := text(&name)("by", value); err != nil {
		return nil, err
	}
	by, known := map[string]Approver{ApprovedByHuman{}.String(): ApprovedByHuman{}, ApprovedByRule{}.String(): ApprovedByRule{}}[name]
	if !known {
		return nil, fmt.Errorf("by %q is neither %q nor %q", name, ApprovedByHuman{}, ApprovedByRule{})
	}
	return by, nil
}
