package change

import "time"

type StateName string

type StateEntry struct {
	State   StateName
	Seen    Instant
	Entered EntryTime
}

//sumtype:decl
type EntryTime interface {
	entryTime()
}

type EnteredAt Instant

type OnlySeen struct{}

type Found StateEntry

//sumtype:decl
type Seen interface {
	Happenings(in Course) []Happening
	seen()
}

func (EnteredAt) entryTime() {}
func (OnlySeen) entryTime()  {}

func (Found) seen()          {}
func (AttemptsSeen) seen()   {}
func (ChangeMerge) seen()    {}
func (TokenReading) seen()   {}
func (ProcessVersion) seen() {}

func (f Found) Happenings(Course) []Happening {
	return []Happening{StateEntry(f)}
}

func ParseStateName(state State) (StateName, error) {
	name, err := state.MarshalText()
	if err != nil {
		return "", err
	}
	return StateName(name), nil
}

func ParseFound(decision Decision, created Known, seen time.Time) ([]Found, error) {
	state := State(PR{})
	switch d := decision.(type) {
	case Settled:
		state = d.State
	case FoundMerged:
		state = Merged{By: d.By}
	case MergeNow, Waiting:
	case Untold:
		return nil, nil
	}
	name, err := ParseStateName(state)
	if err != nil {
		return nil, err
	}
	found := Found{State: name, Seen: Instant(seen.UnixMilli()), Entered: OnlySeen{}}
	if scoping, in := state.(Scoping); in && scoping.Next == 0 && scoping.Agreeing == (FirstScope{}) {
		begun, err := ParseInstant(time.Unix(created.At, 0))
		if err != nil {
			return nil, err
		}
		found.Entered = EnteredAt(begun)
	}
	return []Found{found}, nil
}

func ParseMoves(before State, reread func() (State, error), at time.Time) ([]StateEntry, error) {
	after, err := reread()
	if err != nil {
		return nil, err
	}
	left, err := ParseStateName(before)
	if err != nil {
		return nil, err
	}
	entered, err := ParseStateName(after)
	if err != nil || entered == left {
		return nil, err
	}
	moved := Instant(at.UnixMilli())
	return []StateEntry{{State: entered, Seen: moved, Entered: EnteredAt(moved)}}, nil
}
