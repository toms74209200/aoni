//go:build small

package change

import (
	"reflect"
	"testing"
	"testing/quick"
)

func TestTokenReadingUsagesState(t *testing.T) {
	tests := []struct {
		name      string
		use       Use
		recorded  []StateEntry
		sightings []Sighting
		want      StateOfUse
	}{
		{name: "when Usages with no record of a state then returns no state", use: Use{At: new(Instant(5))}, sightings: []Sighting{Found{State: Editing{}, Seen: 9}}, want: InUntoldState{}},
		{name: "when Usages with a use before the first state was entered then returns no state", use: Use{At: new(Instant(0))}, recorded: []StateEntry{{State: "Scoping", Seen: 3, Entered: new(Instant(1))}, {State: "Editing", Seen: 7, Entered: new(Instant(7))}}, want: InUntoldState{}},
		{name: "when Usages with a use before a command saw a state of no known entry then returns no state", use: Use{At: new(Instant(2))}, recorded: []StateEntry{{State: "Editing", Seen: 3}, {State: "AgentReview", Seen: 7, Entered: new(Instant(7))}}, want: InUntoldState{}},
		{name: "when Usages with a use after the entry into a state and before a command saw it then returns that state", use: Use{At: new(Instant(1))}, recorded: []StateEntry{{State: "Scoping", Seen: 3, Entered: new(Instant(1))}, {State: "Editing", Seen: 7, Entered: new(Instant(7))}}, want: InState{Name: "Scoping"}},
		{name: "when Usages with a use just before the known entry into the next state then returns the state before it", use: Use{At: new(Instant(6))}, recorded: []StateEntry{{State: "Editing", Seen: 3}, {State: "AgentReview", Seen: 7, Entered: new(Instant(7))}}, want: InState{Name: "Editing"}},
		{name: "when Usages with a use at the known entry into the next state then returns the next state", use: Use{At: new(Instant(7))}, recorded: []StateEntry{{State: "Editing", Seen: 3}, {State: "AgentReview", Seen: 7, Entered: new(Instant(7))}}, sightings: []Sighting{Found{State: AgentReview{}, Seen: 9}}, want: InState{Name: "AgentReview"}},
		{name: "when Usages with a use before the next state was seen at no known entry then returns no state", use: Use{At: new(Instant(5))}, recorded: []StateEntry{{State: "PR", Seen: 3, Entered: new(Instant(3))}, {State: "Editing", Seen: 7}}, sightings: []Sighting{Found{State: Editing{}, Seen: 7}}, want: InUntoldState{}},
		{name: "when Usages with a use between two records of one state then returns that state", use: Use{At: new(Instant(5))}, recorded: []StateEntry{{State: "Editing", Seen: 3}, {State: "Editing", Seen: 7}}, want: InState{Name: "Editing"}},
		{name: "when Usages with a use after the last record and a stop that found its state then returns that state", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "Scoping", Seen: 3}, {State: "Editing", Seen: 7, Entered: new(Instant(7))}}, sightings: []Sighting{Found{State: Editing{}, Seen: 9}}, want: InState{Name: "Editing"}},
		{name: "when Usages with a use after the last record and a stop that found an approved change sent back to its state then returns that state", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "Editing", Seen: 7}}, sightings: []Sighting{Found{State: Failing{}, Seen: 9}}, want: InState{Name: "Editing"}},
		{name: "when Usages with a use after the last record and a stop that could not tell the state then returns no state", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "PR", Seen: 7, Entered: new(Instant(7))}}, want: InUntoldState{}},
		{name: "when Usages with a use after the last record and a stop that found a state left unrecorded then returns no state", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "PR", Seen: 7, Entered: new(Instant(7))}}, sightings: []Sighting{Found{State: Merged{}, Seen: 9}}, want: InUntoldState{}},
		{name: "when Usages with a stop that found a state left unrecorded and moved to that of the last record then returns no state", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "AgentReview", Seen: 7}}, sightings: []Sighting{Found{State: Editing{}, Seen: 9}, Moved{State: AgentReview{}, At: 10}}, want: InUntoldState{}},
		{name: "when Usages with a use before the stop moved the change on then returns the state the stop found", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "Editing", Seen: 7}, {State: "AgentReview", Seen: 10, Entered: new(Instant(10))}}, sightings: []Sighting{Found{State: Editing{}, Seen: 9}, Moved{State: AgentReview{}, At: 10}}, want: InState{Name: "Editing"}},
		{name: "when Usages with a use after the clock was set back then returns the last state entered by its time", use: Use{At: new(Instant(5))}, recorded: []StateEntry{{State: "Editing", Seen: 1}, {State: "Stuck", Seen: 9, Entered: new(Instant(9))}, {State: "Scoping", Seen: 4, Entered: new(Instant(4))}}, sightings: []Sighting{Found{State: Scoping{}, Seen: 6}}, want: InState{Name: "Scoping"}},
		{name: "when Usages with a use of no known time then returns no state", use: Use{}, recorded: []StateEntry{{State: "Editing", Seen: 0}}, sightings: []Sighting{Found{State: Editing{}, Seen: 9}}, want: InUntoldState{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TokenReading{Uses: []Use{tt.use}, Sightings: tt.sightings}.Usages(tt.recorded)

			if !reflect.DeepEqual(got, []TokenUsage{{Attribution: Attribution{State: tt.want}}}) || err != nil {
				t.Errorf("got %+v, %v, want one of %+v, <nil>", got, err, tt.want)
			}
		})
	}
}

func TestTokenReadingUsages(t *testing.T) {
	tests := []struct {
		name string
		uses []Use
		want []TokenUsage
	}{
		{name: "when Usages with no use then returns none", uses: nil, want: []TokenUsage{}},
		{name: "when Usages with uses of one model and one user then returns their sum", uses: []Use{
			{Model: NamedModel{Name: "a"}, UsedBy: "agent", Tokens: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, Parts: Parts{CacheCreation5m: new(Tally(0)), CacheCreation1h: new(Tally(2)), Thinking: new(Tally(3))}},
			{Model: NamedModel{Name: "a"}, UsedBy: "agent", Tokens: Tokens{Input: 10, CacheCreation: 20, CacheRead: 30, Output: 40}, Parts: Parts{CacheCreation5m: new(Tally(5)), CacheCreation1h: new(Tally(15)), Thinking: new(Tally(12))}},
		}, want: []TokenUsage{{Attribution: Attribution{State: InUntoldState{}, Model: NamedModel{Name: "a"}, UsedBy: "agent"}, Tokens: Tokens{Input: 11, CacheCreation: 22, CacheRead: 33, Output: 44}, Parts: Parts{CacheCreation5m: new(Tally(5)), CacheCreation1h: new(Tally(17)), Thinking: new(Tally(15))}}}},
		{name: "when Usages with a part one use does not tell then returns the parts every use tells", uses: []Use{
			{Parts: Parts{CacheCreation5m: new(Tally(1)), CacheCreation1h: new(Tally(2))}},
			{Parts: Parts{CacheCreation5m: new(Tally(1)), Thinking: new(Tally(3))}},
			{Parts: Parts{CacheCreation5m: new(Tally(1)), CacheCreation1h: new(Tally(2)), Thinking: new(Tally(3))}},
		}, want: []TokenUsage{{Attribution: Attribution{State: InUntoldState{}}, Parts: Parts{CacheCreation5m: new(Tally(3))}}}},
		{name: "when Usages with uses of other models and users between then returns one for each in the order of their first use", uses: []Use{
			{Model: NamedModel{Name: "b"}, UsedBy: "agent", Tokens: Tokens{Input: 1}},
			{Model: UnnamedModel{}, UsedBy: "agent", Tokens: Tokens{Input: 2}},
			{Model: NamedModel{Name: "b"}, UsedBy: "subagent", Tokens: Tokens{Input: 3}},
			{Model: NamedModel{Name: "a"}, UsedBy: "agent", Tokens: Tokens{Input: 4}},
			{Model: NamedModel{Name: "b"}, UsedBy: "agent", Tokens: Tokens{Input: 5}},
		}, want: []TokenUsage{
			{Attribution: Attribution{State: InUntoldState{}, Model: NamedModel{Name: "b"}, UsedBy: "agent"}, Tokens: Tokens{Input: 6}},
			{Attribution: Attribution{State: InUntoldState{}, Model: UnnamedModel{}, UsedBy: "agent"}, Tokens: Tokens{Input: 2}},
			{Attribution: Attribution{State: InUntoldState{}, Model: NamedModel{Name: "b"}, UsedBy: "subagent"}, Tokens: Tokens{Input: 3}},
			{Attribution: Attribution{State: InUntoldState{}, Model: NamedModel{Name: "a"}, UsedBy: "agent"}, Tokens: Tokens{Input: 4}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TokenReading{Uses: tt.uses}.Usages(nil)

			if !reflect.DeepEqual(got, tt.want) || err != nil {
				t.Errorf("got %+v, %v, want %+v, <nil>", got, err, tt.want)
			}
		})
	}
}

func TestTokenReadingUsagesProperty(t *testing.T) {
	type use struct {
		At     *Instant
		Model  NamedModel
		UsedBy UsedBy
		Tokens Tokens
	}
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Usages with any records of states then returns every token once and each attribution once", property: func(recorded []StateEntry, seen Instant, used []use) bool {
			uses := []Use{}
			var spent, told Tokens
			for _, u := range used {
				uses = append(uses, Use{At: u.At, Model: u.Model, UsedBy: u.UsedBy, Tokens: u.Tokens}, Use{At: u.At, Model: UnnamedModel{}, UsedBy: u.UsedBy, Tokens: u.Tokens})
				spent.Input += u.Tokens.Input + u.Tokens.Input
				spent.CacheCreation += u.Tokens.CacheCreation + u.Tokens.CacheCreation
				spent.CacheRead += u.Tokens.CacheRead + u.Tokens.CacheRead
				spent.Output += u.Tokens.Output + u.Tokens.Output
			}
			usages, err := TokenReading{Uses: uses, Sightings: []Sighting{Found{State: AgentReview{}, Seen: seen}}}.Usages(recorded)
			attributions := map[Attribution]bool{}
			for _, usage := range usages {
				attributions[usage.Attribution] = true
				told.Input += usage.Tokens.Input
				told.CacheCreation += usage.Tokens.CacheCreation
				told.CacheRead += usage.Tokens.CacheRead
				told.Output += usage.Tokens.Output
			}
			return err == nil && told == spent && len(attributions) == len(usages)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
