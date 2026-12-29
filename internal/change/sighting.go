package change

import "time"

//sumtype:decl
type Sighting interface {
	sighting()
	Entries(last *string) ([]StateEntry, error)
}

type Found struct {
	State   State
	Seen    Instant
	Entered *Instant
}

type Moved struct {
	State State
	At    Instant
}

type StateEntry struct {
	State   string
	Seen    Instant
	Entered *Instant
}

func (Found) sighting() {}
func (Moved) sighting() {}

func (f Found) Entries(last *string) ([]StateEntry, error) {
	name, err := f.State.MarshalText()
	if err != nil {
		return nil, err
	}
	if last != nil && *last == string(name) {
		return nil, nil
	}
	return []StateEntry{{State: string(name), Seen: f.Seen, Entered: f.Entered}}, nil
}

func (m Moved) Entries(*string) ([]StateEntry, error) {
	name, err := m.State.MarshalText()
	if err != nil {
		return nil, err
	}
	return []StateEntry{{State: string(name), Seen: m.At, Entered: &m.At}}, nil
}

func ParseFound(standing State, decision Decision, created Known, seen time.Time) []Sighting {
	found := Found{State: standing, Seen: Instant(seen.UnixMilli())}
	switch d := decision.(type) {
	case Settled:
		found.State = d.State
	case MergeNow, Waiting:
	case Untold:
		return nil
	}
	if scoping, in := found.State.(Scoping); in && scoping.Next == 0 && scoping.Agreeing == (FirstScope{}) {
		found.Entered = new(Instant(time.Unix(created.At, 0).UnixMilli()))
	}
	return []Sighting{found}
}

func ParseMoves(before State, reread func() (State, error), at time.Time) ([]Sighting, error) {
	after, err := reread()
	if err != nil {
		return nil, err
	}
	names := [2]string{}
	for index, state := range [2]State{before, after} {
		name, err := state.MarshalText()
		if err != nil {
			return nil, err
		}
		names[index] = string(name)
	}
	if names[0] == names[1] {
		return nil, nil
	}
	return []Sighting{Moved{State: after, At: Instant(at.UnixMilli())}}, nil
}
