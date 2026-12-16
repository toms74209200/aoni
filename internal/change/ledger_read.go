package change

import "fmt"

//sumtype:decl
type LedgerRead interface {
	ledgerRead()
}

type Absent struct{}

type Present struct {
	Content []byte
}

type Unreadable struct {
	Err error
}

func (Absent) ledgerRead()     {}
func (Present) ledgerRead()    {}
func (Unreadable) ledgerRead() {}

func present(what string, read LedgerRead) ([]byte, error) {
	switch r := read.(type) {
	case Present:
		return r.Content, nil
	case Absent:
		return nil, fmt.Errorf("the ledger is broken: it holds no %s", what)
	case Unreadable:
		return nil, fmt.Errorf("cannot read the %s in the ledger: %w", what, r.Err)
	}
	return nil, fmt.Errorf("the %s in the ledger was not read: %v", what, read)
}
