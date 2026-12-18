package change

import "fmt"

//sumtype:decl
type Naming interface {
	naming()
}

type Unnamed struct{}

type Named struct {
	policies []said
}

func (Unnamed) naming() {}
func (Named) naming()   {}

func (p Policies) Judge(named Named) Violations {
	review := map[PolicyID]bool{}
	marked := []PolicyID{}
	for _, policy := range p {
		review[policy.ID] = policy.Review
		if policy.Review {
			marked = append(marked, policy.ID)
		}
	}
	var violations Violations
	for _, name := range named.policies {
		id := PolicyID(name.word)
		isMarked, exists := review[id]
		switch {
		case !exists:
			violations = append(violations, violation{order: name.order, err: fmt.Errorf("%s %q does not exist as .shampoo/policies/%s.toml; name one of the policies marked for review %q", name.path, name.word, name.word, marked)})
		case !isMarked:
			violations = append(violations, violation{order: name.order, err: fmt.Errorf("%s %q is not marked for review in .shampoo/policies/%s.toml; name one of the policies marked for review %q", name.path, name.word, name.word, marked)})
		}
	}
	return violations
}
