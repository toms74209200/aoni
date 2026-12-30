package change

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

//sumtype:decl
type Delivering interface {
	delivering()
}

type Delivered struct{}

type DeliveryFailed struct {
	Err error
}

func (NothingNew) delivering()     {}
func (Delivered) delivering()      {}
func (DeliveryFailed) delivering() {}

func ParseDelivering(remote string, since Instant, at time.Time, writer string, list func() ([]byte, error), read func(Whose) ([]Event, error), hold func() Holding, commit func(stream string) ([]byte, error), send func(refspec string) GitRun, note func(updates string) error) Delivering {
	lastSending := func() (LastSending, error) {
		listed, err := list()
		if err != nil {
			return nil, fmt.Errorf("cannot read from git what was sent last: %w", err)
		}
		return ParseLastSending(remote, string(listed))
	}
	sent, err := lastSending()
	if err != nil {
		return DeliveryFailed{Err: err}
	}
	latest, err := read(LatestEvent{})
	if err != nil {
		return DeliveryFailed{Err: fmt.Errorf("cannot read the telemetry: %w", err)}
	}
	switch last := sent.(type) {
	case NothingSent:
	case SentLast:
		for _, event := range latest {
			if slices.ContainsFunc(last.Holds, func(d Delivery) bool { return d.Since <= since && d.Through == event.ID }) {
				return NothingNew{}
			}
		}
	}
	switch holding := hold().(type) {
	case Unheld:
		return DeliveryFailed(holding)
	case Held:
		delivering, err := func() (Delivering, error) {
			sent, err := lastSending()
			if err != nil {
				return nil, err
			}
			recorded, err := read(EveryChange{})
			if err != nil {
				return nil, fmt.Errorf("cannot read the telemetry: %w", err)
			}
			sending, err := ParseSending(sent, since, recorded)
			if err != nil {
				return nil, err
			}
			switch s := sending.(type) {
			case NothingNew:
				return s, nil
			case Batch:
				dispatch, err := ParseDispatch(remote, sent, s, at, writer)
				if err != nil {
					return nil, err
				}
				built, err := commit(dispatch.Stream)
				if err != nil {
					return nil, fmt.Errorf("git made no commit of the telemetry: %w", err)
				}
				made, err := ParseCommitID(strings.TrimSpace(string(built)))
				if err != nil {
					return nil, fmt.Errorf("git told no commit of the telemetry: %w", err)
				}
				for _, ref := range dispatch.Refs {
					switch pushing := ParsePushing(send(string(made) + ":refs/aoni/telemetry/" + ref)).(type) {
					case PushFailed:
						return nil, pushing.Err
					case RefMoved:
					case PushTaken:
						if err := note(dispatch.Taken(ref, made)); err != nil {
							return nil, fmt.Errorf("the remote took the telemetry, but this clone cannot note it: %w", err)
						}
						return Delivered{}, nil
					}
				}
			}
			return nil, errors.New("somebody wrote each ref of telemetry it was sent to")
		}()
		if err := errors.Join(err, holding.Release()); err != nil {
			return DeliveryFailed{Err: err}
		}
		return delivering
	}
	return DeliveryFailed{Err: errors.New("the lock of the sending is neither held nor refused")}
}
