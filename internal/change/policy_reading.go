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

func ParsePolicyReading(root func() (string, error), read func(string) ([]PolicyFile, error)) PolicyReading {
	dir, err := root()
	if err != nil {
		return PoliciesUnread{Err: fmt.Errorf("cannot find the root of the repository: %w", err)}
	}
	files, err := read(dir)
	if err != nil {
		return PoliciesUnread{Err: fmt.Errorf("cannot read the policies: %w", err)}
	}
	policies, err := ParsePolicies(files)
	if err != nil {
		return PoliciesUnread{Err: err}
	}
	return PoliciesRead{Policies: policies}
}
