package change

import (
	"errors"
	"fmt"
)

//sumtype:decl
type Taking interface {
	taking()
}

type AllTaken struct{}

type SomeUntaken struct {
	Refs []string
}

type TakingFailed struct {
	Err error
}

func (AllTaken) taking()     {}
func (SomeUntaken) taking()  {}
func (TakingFailed) taking() {}

func ParseTaking(remote string, hold func() Holding, fetch func(refspec string) error, list func() ([]byte, error), take func(refspecs string) GitRun) Taking {
	mirror := func() (Mirror, error) {
		listed, err := list()
		if err != nil {
			return Mirror{}, fmt.Errorf("cannot read from git what was received: %w", err)
		}
		return ParseMirror(remote, string(listed))
	}
	switch holding := hold().(type) {
	case Unheld:
		return TakingFailed(holding)
	case Held:
		untaken, err := func() ([]string, error) {
			if err := fetch("+refs/aoni/telemetry/*:refs/aoni/remotes/" + remote + "/*"); err != nil {
				return nil, err
			}
			before, err := mirror()
			if err != nil {
				return nil, err
			}
			switch took := take(before.Refspecs()).(type) {
			case GitSucceeded:
			case GitExited:
				if took.Code != 1 {
					_, err := took.Output()
					return nil, fmt.Errorf("git could not take what it fetched: %w", err)
				}
			case GitUnfinished:
				return nil, fmt.Errorf("git could not take what it fetched: %w", took.Err)
			}
			after, err := mirror()
			if err != nil {
				return nil, err
			}
			return after.Untaken(), nil
		}()
		if err := errors.Join(err, holding.Release()); err != nil {
			return TakingFailed{Err: err}
		}
		if len(untaken) > 0 {
			return SomeUntaken{Refs: untaken}
		}
		return AllTaken{}
	}
	return TakingFailed{Err: errors.New("the lock of the receiving is neither held nor refused")}
}
