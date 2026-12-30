package change

import (
	"errors"
	"fmt"
)

//sumtype:decl
type Exchange interface {
	exchange()
}

type NobodyShares struct{}

type Exchanged struct{}

type ExchangeFailed struct {
	Err error
}

func (NobodyShares) exchange()   {}
func (Exchanged) exchange()      {}
func (ExchangeFailed) exchange() {}

func ParseExchange(remotes []RemoteSharing, with func(remote string, since Instant) error) Exchange {
	var exchange Exchange = NobodyShares{}
	var failed error
	for _, remote := range remotes {
		switch sharing := remote.Sharing.(type) {
		case Unshared:
		case SharingUnread:
			failed = errors.Join(failed, fmt.Errorf("the remote %q: %w", remote.Remote, sharing.Err))
		case SharedSince:
			exchange = Exchanged{}
			if err := with(remote.Remote, Instant(sharing)); err != nil {
				failed = errors.Join(failed, fmt.Errorf("the remote %q: %w", remote.Remote, err))
			}
		}
	}
	if failed != nil {
		return ExchangeFailed{Err: failed}
	}
	return exchange
}
