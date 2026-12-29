package change

import "fmt"

//sumtype:decl
type PolicyOutline interface {
	policyOutline()
}

type UntoldPolicy string

const (
	PolicyAbsent UntoldPolicy = "absent"
	PolicyUnread UntoldPolicy = "unread"
)

func (NoPolicy) policyOutline()     {}
func (PolicyID) policyOutline()     {}
func (UntoldPolicy) policyOutline() {}

func ParsePolicyOutline(named Breaking, read func() PolicyReading) PolicyOutline {
	switch n := named.(type) {
	case NamedPolicy:
		switch r := read().(type) {
		case PoliciesRead:
			for _, policy := range r.Policies {
				if policy.ID == PolicyID(n.Name) {
					return policy.ID
				}
			}
			return PolicyAbsent
		case PoliciesUnread:
			return PolicyUnread
		}
	case NoPolicy:
	}
	return NoPolicy{}
}

func parseUntoldPolicy(why string) (UntoldPolicy, error) {
	switch untold := UntoldPolicy(why); untold {
	case PolicyAbsent, PolicyUnread:
		return untold, nil
	}
	return "", fmt.Errorf("a policy is untold as it is %q, neither absent nor unread", why)
}
