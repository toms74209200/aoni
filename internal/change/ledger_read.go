package change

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
