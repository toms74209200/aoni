//go:build small

package change

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseSending(t *testing.T) {
	tests := []struct {
		name     string
		sent     LastSending
		since    Instant
		recorded []Event
		want     Sending
	}{
		{name: "when ParseSending with nothing recorded then returns nothing new", sent: NothingSent{}, want: NothingNew{}},
		{name: "when ParseSending with nothing sent then returns the records from the day on with their places among all", sent: NothingSent{}, since: 2, recorded: []Event{
			{ID: "A", Change: ChangeName{Branch: "b"}, What: StateEntry{State: "Editing", Seen: 3, Entered: OnlySeen{}}},
			{ID: "B", Change: ChangeName{Branch: "b"}, What: StateEntry{State: "Asking", Seen: 1, Entered: OnlySeen{}}},
			{ID: "C", Change: ChangeName{Branch: "b"}, What: StateEntry{State: "Editing", Seen: 2, Entered: OnlySeen{}}},
			{ID: "D", Change: ChangeName{Branch: "b"}, What: StateEntry{State: "Asking", Seen: 1, Entered: OnlySeen{}}},
		}, want: Batch{Lines: []byte(`{"at":"1970-01-01T00:00:00.003Z","seq":1,"record":{"id":"A","type":"state-entry","change":{"branch":"b","id":"A"},"seen-at":"1970-01-01T00:00:00.003Z","state":"Editing"}}
{"at":"1970-01-01T00:00:00.002Z","seq":3,"record":{"id":"C","type":"state-entry","change":{"branch":"b","id":"A"},"seen-at":"1970-01-01T00:00:00.002Z","state":"Editing"}}
`), Holds: []Delivery{{Since: 2, Through: "D"}}}},
		{name: "when ParseSending with records from before the day alone then returns nothing new", sent: NothingSent{}, since: 2, recorded: []Event{{ID: "A", What: StateEntry{State: "Editing", Seen: 1, Entered: OnlySeen{}}}}, want: NothingNew{}},
		{name: "when ParseSending with a log lost since the last sending then returns all that is there now", sent: SentLast{Holds: []Delivery{{Since: 0, Through: "Z"}}}, since: 1, recorded: []Event{{ID: "A", What: StateEntry{State: "Editing", Seen: 1, Entered: OnlySeen{}}}}, want: Batch{Lines: []byte(`{"at":"1970-01-01T00:00:00.001Z","seq":1,"record":{"id":"A","type":"state-entry","change":{"branch":"","id":"A"},"seen-at":"1970-01-01T00:00:00.001Z","state":"Editing"}}
`), Holds: []Delivery{{Since: 1, Through: "A"}}}},
		{name: "when ParseSending with a new record from the same day on then returns it alone with one account of what the remote holds then", sent: SentLast{Holds: []Delivery{{Since: 0, Through: "A"}}}, since: 0, recorded: []Event{
			{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}, {ID: "B", What: StateEntry{State: "Editing", Seen: 1, Entered: OnlySeen{}}},
		}, want: Batch{Lines: []byte(`{"at":"1970-01-01T00:00:00.001Z","seq":2,"record":{"id":"B","type":"state-entry","change":{"branch":"","id":"A"},"seen-at":"1970-01-01T00:00:00.001Z","state":"Editing"}}
`), Holds: []Delivery{{Since: 0, Through: "B"}}}},
		{name: "when ParseSending with a later day than before then returns the new records keeping what the remote holds from the earlier day", sent: SentLast{Holds: []Delivery{{Since: 0, Through: "A"}}}, since: 1, recorded: []Event{
			{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}, {ID: "B", What: StateEntry{State: "Editing", Seen: 1, Entered: OnlySeen{}}},
		}, want: Batch{Lines: []byte(`{"at":"1970-01-01T00:00:00.001Z","seq":2,"record":{"id":"B","type":"state-entry","change":{"branch":"","id":"A"},"seen-at":"1970-01-01T00:00:00.001Z","state":"Editing"}}
`), Holds: []Delivery{{Since: 1, Through: "B"}, {Since: 0, Through: "A"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSending(tt.sent, tt.since, tt.recorded)
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}

func TestParseSendingLaws(t *testing.T) {
	type line struct {
		At     Instant
		Seq    int
		Record struct {
			ID EventID
		}
	}
	tests := []struct {
		name string
		days []Instant
	}{
		{name: "when ParseSending with a log that grew and a day that changed since then returns each record from the day on the remote does not hold in its place", days: []Instant{0, 1, 2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(steps []struct {
				Started []uint8
				Since   uint8
			}) bool {
				recorded, held := []Event{}, map[line]bool{}
				var sent LastSending = NothingSent{}
				for step, taken := range steps {
					for index, started := range taken.Started {
						recorded = append(recorded, Event{ID: EventID(fmt.Sprint(step, index)), What: CheckRun{Started: tt.days[int(started)%len(tt.days)], End: ShellExited{}}})
					}
					since := tt.days[int(taken.Since)%len(tt.days)]
					sending, err := ParseSending(sent, since, recorded)
					if err != nil {
						return false
					}
					switch s := sending.(type) {
					case NothingNew:
					case Batch:
						sent = SentLast{Holds: s.Holds}
						for told := range bytes.Lines(s.Lines) {
							var l line
							if err := json.Unmarshal(told, &l); err != nil || held[l] || l.At < since {
								return false
							}
							held[l] = true
						}
					}
					left := maps.Clone(held)
					for index, event := range recorded {
						l := line{At: event.What.Happened(), Seq: index}
						l.Seq++
						l.Record.ID = event.ID
						if l.At >= since && !held[l] {
							return false
						}
						delete(left, l)
					}
					for range left {
						return false
					}
				}
				return true
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
