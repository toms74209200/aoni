package cli

import (
	"errors"
	"fmt"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func (o outside) kept(changeLedger ledger.Ledger, branch string, keeping change.Keeping, what string, then func() (int, error)) (int, error) {
	keepErr := o.keep(branch, changeLedger.Name, keeping)
	code, err := then()
	if keepErr != nil {
		return 2, errors.Join(err, fmt.Errorf("%s is recorded in the ledger, but git cannot point a ref of aoni's own at its tree, so git gc may drop that tree: %w", what, keepErr))
	}
	return code, err
}
