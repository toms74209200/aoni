package change

import (
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"reflect"
	"slices"
)

type EventID string

type Event struct {
	ID     EventID
	Change ChangeName
	What   Happening
}

type ToldEvent struct {
	ID     EventID
	Change ChangeName
	Kind   Kind
	Body   jsontext.Value
}

type ToldChange struct {
	Branch string  `json:"branch"`
	ID     EventID `json:"id"`
}

type Record struct {
	ID     EventID
	Change ToldChange
	What   Happening
}

type Course struct {
	states   []StateEntry
	attempts []AttemptID
	found    []PullRequestNumber
	made     []PullRequestNumber
	version  Version
}

//sumtype:decl
type Telling interface {
	telling()
}

type AlreadyTold struct{}

type News struct {
	Course Course
}

type History struct {
	Records []Record
	Courses map[ChangeName]Course
}

//sumtype:decl
type Whose interface {
	whose()
}

type EveryChange struct{}

type CourseOf ChangeName

func (AlreadyTold) telling() {}
func (News) telling()        {}

func (EveryChange) whose() {}
func (CourseOf) whose()    {}

func (r Record) MarshalJSON() ([]byte, error) {
	told, err := Tell(r.What)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		ID     EventID        `json:"id"`
		Kind   Kind           `json:"type"`
		Change ToldChange     `json:"change"`
		Body   jsontext.Value `json:",embed"`
	}{ID: r.ID, Kind: told.Kind, Change: r.Change, Body: told.Body})
}

func (c Course) Then(what Happening) Telling {
	switch h := what.(type) {
	case StateEntry:
		if len(c.states) > 0 {
			last := c.states[len(c.states)-1]
			if h.State == last.State && (h.Entered == EntryTime(OnlySeen{}) || h.Entered == last.Entered) {
				return AlreadyTold{}
			}
		}
		c.states = append(slices.Clip(c.states), h)
	case WorkflowRun:
		if slices.Contains(c.attempts, h.AttemptID) {
			return AlreadyTold{}
		}
		c.attempts = append(slices.Clip(c.attempts), h.AttemptID)
	case ChangeMerge:
		switch h.Merging.(type) {
		case MergeFound:
			if slices.Contains(c.found, h.Number) || slices.Contains(c.made, h.Number) {
				return AlreadyTold{}
			}
			c.found = append(slices.Clip(c.found), h.Number)
		case MergeMade:
			if slices.Contains(c.made, h.Number) {
				return AlreadyTold{}
			}
			c.made = append(slices.Clip(c.made), h.Number)
		}
	case ProcessVersion:
		if reflect.DeepEqual(h.Version, c.version) {
			return AlreadyTold{}
		}
		c.version = h.Version
	case CheckRun, TokenUsage, RecordedReview, SettledFinding, DisputedFinding, ThreadTrace:
	}
	return News{Course: c}
}

func ParseHistory(recorded []Event) History {
	history := History{Records: make([]Record, 0, len(recorded)), Courses: map[ChangeName]Course{}}
	names := map[ChangeName]ToldChange{}
	received := make(map[EventID]bool, len(recorded))
	for _, event := range recorded {
		if received[event.ID] {
			continue
		}
		received[event.ID] = true
		switch telling := history.Courses[event.Change].Then(event.What).(type) {
		case AlreadyTold:
		case News:
			name, begun := names[event.Change]
			if !begun {
				name = ToldChange{Branch: event.Change.Branch, ID: event.ID}
				names[event.Change] = name
			}
			history.Courses[event.Change] = telling.Course
			history.Records = append(history.Records, Record{ID: event.ID, Change: name, What: event.What})
		}
	}
	slices.SortStableFunc(history.Records, func(a, b Record) int {
		return int(a.What.Happened() - b.What.Happened())
	})
	return history
}

func ParseEvent(told ToldEvent) (Event, error) {
	what, err := ParseHappening(told.Kind, told.Body)
	if err != nil {
		return Event{}, fmt.Errorf("the event %q: %w", told.ID, err)
	}
	return Event{ID: told.ID, Change: told.Change, What: what}, nil
}
