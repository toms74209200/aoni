//go:build small

package change

import (
	"reflect"
	"testing"
	"testing/quick"
)

func TestTokenReadingHappeningsState(t *testing.T) {
	tests := []struct {
		name     string
		use      Use
		recorded []StateEntry
		found    []Found
		want     StateOfUse
	}{
		{name: "when Happenings with no record of a state then returns no state", use: Use{At: new(Instant(5))}, found: []Found{{State: "Editing", Seen: 9, Entered: OnlySeen{}}}, want: InUntoldState{}},
		{name: "when Happenings with a use before the first state was entered then returns no state", use: Use{At: new(Instant(0))}, recorded: []StateEntry{{State: "Scoping", Seen: 3, Entered: EnteredAt(1)}, {State: "Editing", Seen: 7, Entered: EnteredAt(7)}}, want: InUntoldState{}},
		{name: "when Happenings with a use before a command saw a state of no known entry then returns no state", use: Use{At: new(Instant(2))}, recorded: []StateEntry{{State: "Editing", Seen: 3, Entered: OnlySeen{}}, {State: "AgentReview", Seen: 7, Entered: EnteredAt(7)}}, want: InUntoldState{}},
		{name: "when Happenings with a use after the entry into a state and before a command saw it then returns that state", use: Use{At: new(Instant(1))}, recorded: []StateEntry{{State: "Scoping", Seen: 3, Entered: EnteredAt(1)}, {State: "Editing", Seen: 7, Entered: EnteredAt(7)}}, want: InState{Name: "Scoping"}},
		{name: "when Happenings with a use just before the known entry into the next state then returns the state before it", use: Use{At: new(Instant(6))}, recorded: []StateEntry{{State: "Editing", Seen: 3, Entered: OnlySeen{}}, {State: "AgentReview", Seen: 7, Entered: EnteredAt(7)}}, want: InState{Name: "Editing"}},
		{name: "when Happenings with a use at the known entry into the next state then returns the next state", use: Use{At: new(Instant(7))}, recorded: []StateEntry{{State: "Editing", Seen: 3, Entered: OnlySeen{}}, {State: "AgentReview", Seen: 7, Entered: EnteredAt(7)}}, found: []Found{{State: "AgentReview", Seen: 9, Entered: OnlySeen{}}}, want: InState{Name: "AgentReview"}},
		{name: "when Happenings with a use before the next state was seen at no known entry then returns no state", use: Use{At: new(Instant(5))}, recorded: []StateEntry{{State: "PR", Seen: 3, Entered: EnteredAt(3)}, {State: "Editing", Seen: 7, Entered: OnlySeen{}}}, found: []Found{{State: "Editing", Seen: 7, Entered: OnlySeen{}}}, want: InUntoldState{}},
		{name: "when Happenings with a use between two records of one state then returns that state", use: Use{At: new(Instant(5))}, recorded: []StateEntry{{State: "Editing", Seen: 3, Entered: OnlySeen{}}, {State: "Editing", Seen: 7, Entered: OnlySeen{}}}, want: InState{Name: "Editing"}},
		{name: "when Happenings with a use after the last record and a stop that found its state then returns that state", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "Scoping", Seen: 3, Entered: OnlySeen{}}, {State: "Editing", Seen: 7, Entered: EnteredAt(7)}}, found: []Found{{State: "Editing", Seen: 9, Entered: OnlySeen{}}}, want: InState{Name: "Editing"}},
		{name: "when Happenings with a use after the last record and a stop that found an approved change sent back to its state then returns that state", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "Editing", Seen: 7, Entered: OnlySeen{}}}, found: []Found{{State: "Editing", Seen: 9, Entered: OnlySeen{}}}, want: InState{Name: "Editing"}},
		{name: "when Happenings with a use after the last record and a stop that could not tell the state then returns no state", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "PR", Seen: 7, Entered: EnteredAt(7)}}, want: InUntoldState{}},
		{name: "when Happenings with a use after the last record and a stop that found a state left unrecorded then returns no state", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "PR", Seen: 7, Entered: EnteredAt(7)}}, found: []Found{{State: "Merged", Seen: 9, Entered: OnlySeen{}}}, want: InUntoldState{}},
		{name: "when Happenings with a stop that found a state left unrecorded and moved to that of the last record then returns no state", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "AgentReview", Seen: 7, Entered: OnlySeen{}}}, found: []Found{{State: "Editing", Seen: 9, Entered: OnlySeen{}}}, want: InUntoldState{}},
		{name: "when Happenings with a use before the stop moved the change on then returns the state the stop found", use: Use{At: new(Instant(8))}, recorded: []StateEntry{{State: "Editing", Seen: 7, Entered: OnlySeen{}}, {State: "AgentReview", Seen: 10, Entered: EnteredAt(10)}}, found: []Found{{State: "Editing", Seen: 9, Entered: OnlySeen{}}}, want: InState{Name: "Editing"}},
		{name: "when Happenings with a use after the clock was set back then returns the last state entered by its time", use: Use{At: new(Instant(5))}, recorded: []StateEntry{{State: "Editing", Seen: 1, Entered: OnlySeen{}}, {State: "Stuck", Seen: 9, Entered: EnteredAt(9)}, {State: "Scoping", Seen: 4, Entered: EnteredAt(4)}}, found: []Found{{State: "Scoping", Seen: 6, Entered: OnlySeen{}}}, want: InState{Name: "Scoping"}},
		{name: "when Happenings with a use of no known time then returns no state", use: Use{}, recorded: []StateEntry{{State: "Editing", Seen: 0, Entered: OnlySeen{}}}, found: []Found{{State: "Editing", Seen: 9, Entered: OnlySeen{}}}, want: InUntoldState{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TokenReading{Uses: []Use{tt.use}, Found: tt.found}.Happenings(Course{states: tt.recorded})

			if !reflect.DeepEqual(got, []Happening{TokenUsage{Attribution: Attribution{State: tt.want}}}) {
				t.Errorf("got %+v, want one of %+v", got, tt.want)
			}
		})
	}
}

func TestTokenReadingHappenings(t *testing.T) {
	tests := []struct {
		name string
		uses []Use
		want []Happening
	}{
		{name: "when Happenings with no use then returns none", uses: nil, want: []Happening{}},
		{name: "when Happenings with uses of one model and one user then returns their sum", uses: []Use{
			{Model: NamedModel{Name: "a"}, UsedBy: "agent", Tokens: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, Parts: Parts{CacheCreation5m: new(Tally(0)), CacheCreation1h: new(Tally(2)), Thinking: new(Tally(3))}},
			{Model: NamedModel{Name: "a"}, UsedBy: "agent", Tokens: Tokens{Input: 10, CacheCreation: 20, CacheRead: 30, Output: 40}, Parts: Parts{CacheCreation5m: new(Tally(5)), CacheCreation1h: new(Tally(15)), Thinking: new(Tally(12))}},
		}, want: []Happening{TokenUsage{Attribution: Attribution{State: InUntoldState{}, Model: NamedModel{Name: "a"}, UsedBy: "agent"}, Tokens: Tokens{Input: 11, CacheCreation: 22, CacheRead: 33, Output: 44}, Parts: Parts{CacheCreation5m: new(Tally(5)), CacheCreation1h: new(Tally(17)), Thinking: new(Tally(15))}}}},
		{name: "when Happenings with a part one use does not tell then returns the parts every use tells", uses: []Use{
			{Parts: Parts{CacheCreation5m: new(Tally(1)), CacheCreation1h: new(Tally(2))}},
			{Parts: Parts{CacheCreation5m: new(Tally(1)), Thinking: new(Tally(3))}},
			{Parts: Parts{CacheCreation5m: new(Tally(1)), CacheCreation1h: new(Tally(2)), Thinking: new(Tally(3))}},
		}, want: []Happening{TokenUsage{Attribution: Attribution{State: InUntoldState{}}, Parts: Parts{CacheCreation5m: new(Tally(3))}}}},
		{name: "when Happenings with uses of other models and users between then returns one for each in the order of their first use", uses: []Use{
			{Model: NamedModel{Name: "b"}, UsedBy: "agent", Tokens: Tokens{Input: 1}},
			{Model: UnnamedModel{}, UsedBy: "agent", Tokens: Tokens{Input: 2}},
			{Model: NamedModel{Name: "b"}, UsedBy: "subagent", Tokens: Tokens{Input: 3}},
			{Model: NamedModel{Name: "a"}, UsedBy: "agent", Tokens: Tokens{Input: 4}},
			{Model: NamedModel{Name: "b"}, UsedBy: "agent", Tokens: Tokens{Input: 5}},
		}, want: []Happening{
			TokenUsage{Attribution: Attribution{State: InUntoldState{}, Model: NamedModel{Name: "b"}, UsedBy: "agent"}, Tokens: Tokens{Input: 6}},
			TokenUsage{Attribution: Attribution{State: InUntoldState{}, Model: UnnamedModel{}, UsedBy: "agent"}, Tokens: Tokens{Input: 2}},
			TokenUsage{Attribution: Attribution{State: InUntoldState{}, Model: NamedModel{Name: "b"}, UsedBy: "subagent"}, Tokens: Tokens{Input: 3}},
			TokenUsage{Attribution: Attribution{State: InUntoldState{}, Model: NamedModel{Name: "a"}, UsedBy: "agent"}, Tokens: Tokens{Input: 4}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TokenReading{Uses: tt.uses}.Happenings(Course{})

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestTokenReadingHappeningsProperty(t *testing.T) {
	type use struct {
		At     *Instant
		Model  NamedModel
		UsedBy UsedBy
		Tokens Tokens
	}
	type entry struct {
		State   StateName
		Seen    Instant
		Entered *EnteredAt
	}
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Happenings with any records of states then returns every token once and each attribution once", property: func(states []entry, seen Instant, used []use) bool {
			recorded := []StateEntry{}
			for _, e := range states {
				state := StateEntry{State: e.State, Seen: e.Seen, Entered: OnlySeen{}}
				if e.Entered != nil {
					state.Entered = *e.Entered
				}
				recorded = append(recorded, state)
			}
			uses := []Use{}
			var spent, told Tokens
			for _, u := range used {
				uses = append(uses, Use{At: u.At, Model: u.Model, UsedBy: u.UsedBy, Tokens: u.Tokens}, Use{At: u.At, Model: UnnamedModel{}, UsedBy: u.UsedBy, Tokens: u.Tokens})
				spent.Input += u.Tokens.Input + u.Tokens.Input
				spent.CacheCreation += u.Tokens.CacheCreation + u.Tokens.CacheCreation
				spent.CacheRead += u.Tokens.CacheRead + u.Tokens.CacheRead
				spent.Output += u.Tokens.Output + u.Tokens.Output
			}
			usages := TokenReading{Seen: seen, Uses: uses, Found: []Found{{State: "AgentReview", Seen: seen, Entered: OnlySeen{}}}}.Happenings(Course{states: recorded})
			attributions := map[Attribution]bool{}
			for _, news := range usages {
				usage := news.(TokenUsage)
				attributions[usage.Attribution] = true
				told.Input += usage.Tokens.Input
				told.CacheCreation += usage.Tokens.CacheCreation
				told.CacheRead += usage.Tokens.CacheRead
				told.Output += usage.Tokens.Output
			}
			return told == spent && len(attributions) == len(usages)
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
