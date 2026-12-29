package change

import "slices"

//sumtype:decl
type StateOfUse interface {
	stateOfUse()
}

type InState struct {
	Name string
}

type InUntoldState struct{}

type Attribution struct {
	State  StateOfUse
	Model  Model
	UsedBy UsedBy
}

type TokenUsage struct {
	Attribution
	Tokens Tokens
	Parts  Parts
}

type TokenReading struct {
	Seen      Instant
	Uses      []Use
	Sightings []Sighting
}

func (InState) stateOfUse()       {}
func (InUntoldState) stateOfUse() {}

func (r TokenReading) Usages(entries []StateEntry) ([]TokenUsage, error) {
	followed := slices.Clip(entries)
	for _, sighting := range r.Sightings {
		switch s := sighting.(type) {
		case Found:
			name, err := s.State.MarshalText()
			if err != nil {
				return nil, err
			}
			followed = append(followed, StateEntry{State: string(name)})
		case Moved:
		}
	}
	type stay struct {
		from  Instant
		state StateOfUse
	}
	stays := make([]stay, 0, len(entries))
	for index, entry := range entries {
		started := stay{from: entry.Seen, state: InUntoldState{}}
		if entry.Entered != nil {
			started.from = *entry.Entered
		}
		if index+1 < len(followed) && (followed[index+1].State == entry.State || followed[index+1].Entered != nil) {
			started.state = InState{Name: entry.State}
		}
		stays = append(stays, started)
	}
	usages := []TokenUsage{}
	places := map[Attribution]int{}
	for _, use := range r.Uses {
		of := Attribution{State: InUntoldState{}, Model: use.Model, UsedBy: use.UsedBy}
		for _, stay := range stays {
			if use.At != nil && *use.At >= stay.from {
				of.State = stay.state
			}
		}
		place, again := places[of]
		if !again {
			places[of] = len(usages)
			usages = append(usages, TokenUsage{Attribution: of, Tokens: use.Tokens, Parts: use.Parts})
			continue
		}
		usage := &usages[place]
		usage.Tokens.Input += use.Tokens.Input
		usage.Tokens.CacheCreation += use.Tokens.CacheCreation
		usage.Tokens.CacheRead += use.Tokens.CacheRead
		usage.Tokens.Output += use.Tokens.Output
		for _, part := range []struct {
			sum  **Tally
			more *Tally
		}{{&usage.Parts.CacheCreation5m, use.Parts.CacheCreation5m}, {&usage.Parts.CacheCreation1h, use.Parts.CacheCreation1h}, {&usage.Parts.Thinking, use.Parts.Thinking}} {
			if *part.sum == nil || part.more == nil {
				*part.sum = nil
				continue
			}
			*part.sum = new(**part.sum + *part.more)
		}
	}
	return usages, nil
}
