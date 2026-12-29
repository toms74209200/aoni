//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
	"time"
)

func TestParseFound(t *testing.T) {
	tests := []struct {
		name     string
		standing State
		decision Decision
		created  Known
		want     func(Instant) []Sighting
	}{
		{name: "when ParseFound with a Scoping not left since the change started then returns it entered at the creation of the branch", standing: Scoping{Agreeing: FirstScope{}}, decision: Settled{State: Scoping{Agreeing: FirstScope{}}}, created: Known{At: 1700000000}, want: func(seen Instant) []Sighting {
			return []Sighting{Found{State: Scoping{Agreeing: FirstScope{}}, Seen: seen, Entered: new(Instant(1700000000000))}}
		}},
		{name: "when ParseFound with a Scoping the change came back to from a question then returns it with no time of entry", standing: Scoping{Next: 1, Agreeing: FirstScope{}}, decision: Settled{State: Scoping{Next: 1, Agreeing: FirstScope{}}}, created: Known{At: 1700000000}, want: func(seen Instant) []Sighting {
			return []Sighting{Found{State: Scoping{Next: 1, Agreeing: FirstScope{}}, Seen: seen}}
		}},
		{name: "when ParseFound with a Scoping a human sent the change back to then returns it with no time of entry", standing: Scoping{Agreeing: Rescoped{Direction: 0}}, decision: Settled{State: Scoping{Agreeing: Rescoped{Direction: 0}}}, created: Known{At: 1700000000}, want: func(seen Instant) []Sighting {
			return []Sighting{Found{State: Scoping{Agreeing: Rescoped{Direction: 0}}, Seen: seen}}
		}},
		{name: "when ParseFound with a state other than Scoping then returns it with no time of entry", standing: Editing{}, decision: Settled{State: Editing{}}, created: Known{At: 1700000000}, want: func(seen Instant) []Sighting {
			return []Sighting{Found{State: Editing{}, Seen: seen}}
		}},
		{name: "when ParseFound with an approved change GitHub sent back then returns the state it was sent back to", standing: PR{Action: OpenPR{}}, decision: Settled{State: Failing{Fault: Conflicted{Base: "master"}}}, want: func(seen Instant) []Sighting {
			return []Sighting{Found{State: Failing{Fault: Conflicted{Base: "master"}}, Seen: seen}}
		}},
		{name: "when ParseFound with a pull request found merged then returns Merged with no time of entry", standing: PR{Action: OpenPR{}}, decision: Settled{State: Merged{}}, want: func(seen Instant) []Sighting {
			return []Sighting{Found{State: Merged{}, Seen: seen}}
		}},
		{name: "when ParseFound with a pull request to merge now then returns the PR it is still in", standing: PR{Action: OpenPR{}}, decision: MergeNow{Number: 7}, want: func(seen Instant) []Sighting {
			return []Sighting{Found{State: PR{Action: OpenPR{}}, Seen: seen}}
		}},
		{name: "when ParseFound with a pull request to wait for then returns PR", standing: PR{Action: OpenPR{}}, decision: Waiting{For: MergeUnknown{}}, want: func(seen Instant) []Sighting {
			return []Sighting{Found{State: PR{Action: OpenPR{}}, Seen: seen}}
		}},
		{name: "when ParseFound with a PR not told from Editing then returns nothing", standing: PR{Action: OpenPR{}}, decision: Untold{PR: PR{Action: OpenPR{}}}, want: func(Instant) []Sighting { return nil }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(seen Instant) bool {
				return reflect.DeepEqual(ParseFound(tt.standing, tt.decision, tt.created, time.UnixMilli(int64(seen))), tt.want(seen))
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseMoves(t *testing.T) {
	tests := []struct {
		name    string
		before  State
		after   State
		readErr error
		at      time.Time
		want    []Sighting
		wantErr string
	}{
		{name: "when ParseMoves with a state that is another one afterwards then returns the move", before: Editing{}, after: AgentReview{Review: 1}, at: time.UnixMilli(1700000000123), want: []Sighting{Moved{State: AgentReview{Review: 1}, At: 1700000000123}}, wantErr: "<nil>"},
		{name: "when ParseMoves with a state that holds something new afterwards then returns no move", before: Editing{Round: 1}, after: Editing{Round: 2}, at: time.UnixMilli(1700000000123), wantErr: "<nil>"},
		{name: "when ParseMoves with a state that cannot be read afterwards then returns the error", before: Editing{}, readErr: errors.New("permission denied"), at: time.UnixMilli(1700000000123), wantErr: "permission denied"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMoves(tt.before, func() (State, error) { return tt.after, tt.readErr }, tt.at)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestSightingEntries(t *testing.T) {
	tests := []struct {
		name     string
		sighting Sighting
		last     *string
		want     []StateEntry
	}{
		{name: "when Entries with a state found and no record then returns its entry", sighting: Found{State: Editing{}, Seen: 2}, want: []StateEntry{{State: "Editing", Seen: 2}}},
		{name: "when Entries with a state found and a time of entry then returns its entry with both times", sighting: Found{State: Scoping{}, Seen: 2, Entered: new(Instant(1))}, want: []StateEntry{{State: "Scoping", Seen: 2, Entered: new(Instant(1))}}},
		{name: "when Entries with a state found and a last record of another state then returns its entry", sighting: Found{State: Editing{}, Seen: 2}, last: new("PR"), want: []StateEntry{{State: "Editing", Seen: 2}}},
		{name: "when Entries with a state found and a last record of it then returns nothing", sighting: Found{State: Editing{}, Seen: 2}, last: new("Editing")},
		{name: "when Entries with an approved change sent back and a last record of Editing then returns nothing", sighting: Found{State: Failing{}, Seen: 2}, last: new("Editing")},
		{name: "when Entries with a last record of a word that is no state then returns the entry", sighting: Found{State: Editing{}, Seen: 2}, last: new("editing"), want: []StateEntry{{State: "Editing", Seen: 2}}},
		{name: "when Entries with a move then returns its entry entered when it was seen", sighting: Moved{State: Stuck{}, At: 3}, last: new("Editing"), want: []StateEntry{{State: "Stuck", Seen: 3, Entered: new(Instant(3))}}},
		{name: "when Entries with a move and a last record of the state it goes to then returns its entry", sighting: Moved{State: Stuck{}, At: 3}, last: new("Stuck"), want: []StateEntry{{State: "Stuck", Seen: 3, Entered: new(Instant(3))}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.sighting.Entries(tt.last)

			if !reflect.DeepEqual(got, tt.want) || err != nil {
				t.Errorf("got %+v, %v, want %+v, <nil>", got, err, tt.want)
			}
		})
	}
}
