package cli

import (
	"github.com/toms74209200/aoni/internal/change"
)

type ruleTransition struct {
	transition change.Transition
	at         func(change.Checked) change.RuleCounting
	exceeded   []change.Exceeded
	command    string
}
