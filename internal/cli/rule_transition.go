package cli

import (
	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

type ruleTransition struct {
	runs     ledger.RuleRuns
	at       func(change.Checked) change.RuleCounting
	watching func(change.RuleRun) (change.FailureWatch, error)
	exceeded []change.Exceeded
	command  string
}
