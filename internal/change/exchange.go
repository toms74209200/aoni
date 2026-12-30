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

type Exchanged struct {
	Remotes []string
}

type ExchangeFailed struct {
	Err error
}

func (NobodyShares) exchange()   {}
func (Exchanged) exchange()      {}
func (ExchangeFailed) exchange() {}

func ParseExchange(remotes []RemoteSharing, with func(remote string, since Instant) error) Exchange {
	exchanged := Exchanged{}
	var failed error
	for _, remote := range remotes {
		switch sharing := remote.Sharing.(type) {
		case Unshared:
		case SharingUnread:
			failed = errors.Join(failed, fmt.Errorf("the remote %q: %w", remote.Remote, sharing.Err))
		case SharedSince:
			exchanged.Remotes = append(exchanged.Remotes, remote.Remote)
			if err := with(remote.Remote, Instant(sharing)); err != nil {
				failed = errors.Join(failed, fmt.Errorf("the remote %q: %w", remote.Remote, err))
			}
		}
	}
	if failed != nil {
		return ExchangeFailed{Err: failed}
	}
	if len(exchanged.Remotes) == 0 {
		return NobodyShares{}
	}
	return exchanged
}
