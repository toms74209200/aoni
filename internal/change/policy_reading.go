package change

import "fmt"

//sumtype:decl
type PolicyReading interface {
	policyReading()
}

type PoliciesRead struct {
	Policies Policies
}

type PoliciesUnread struct {
	Err error
}

func (PoliciesRead) policyReading()   {}
func (PoliciesUnread) policyReading() {}

func ParsePolicyReading(read func() ([]PolicyFile, error)) PolicyReading {
	files, err := read()
	if err != nil {
		return PoliciesUnread{Err: fmt.Errorf("cannot read the policies: %w", err)}
	}
	policies, err := ParsePolicies(files)
	if err != nil {
		return PoliciesUnread{Err: err}
	}
	return PoliciesRead{Policies: policies}
}
