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
		decision Decision
		created  Known
		want     func(Instant) []Found
	}{
		{name: "when ParseFound with a Scoping not left since the change started then returns it entered at the creation of the branch", decision: Settled{State: Scoping{Agreeing: FirstScope{}}}, created: Known{At: 1700000000}, want: func(seen Instant) []Found {
			return []Found{{State: "Scoping", Seen: seen, Entered: EnteredAt(1700000000000)}}
		}},
		{name: "when ParseFound with a Scoping the change came back to from a question then returns it with no time of entry", decision: Settled{State: Scoping{Next: 1, Agreeing: FirstScope{}}}, created: Known{At: 1700000000}, want: func(seen Instant) []Found {
			return []Found{{State: "Scoping", Seen: seen, Entered: OnlySeen{}}}
		}},
		{name: "when ParseFound with a Scoping a human sent the change back to then returns it with no time of entry", decision: Settled{State: Scoping{Agreeing: Rescoped{Direction: 0}}}, created: Known{At: 1700000000}, want: func(seen Instant) []Found {
			return []Found{{State: "Scoping", Seen: seen, Entered: OnlySeen{}}}
		}},
		{name: "when ParseFound with a state other than Scoping then returns it with no time of entry", decision: Settled{State: Editing{}}, created: Known{At: 1700000000}, want: func(seen Instant) []Found {
			return []Found{{State: "Editing", Seen: seen, Entered: OnlySeen{}}}
		}},
		{name: "when ParseFound with an approved change GitHub sent back then returns the state it was sent back to", decision: Settled{State: Failing{Fault: Conflicted{Base: "master"}}}, want: func(seen Instant) []Found {
			return []Found{{State: "Editing", Seen: seen, Entered: OnlySeen{}}}
		}},
		{name: "when ParseFound with a pull request found merged then returns Merged with no time of entry", decision: Settled{State: Merged{}}, want: func(seen Instant) []Found {
			return []Found{{State: "Merged", Seen: seen, Entered: OnlySeen{}}}
		}},
		{name: "when ParseFound with a pull request aoni next found merged then returns Merged with no time of entry", decision: FoundMerged{Number: 7}, want: func(seen Instant) []Found {
			return []Found{{State: "Merged", Seen: seen, Entered: OnlySeen{}}}
		}},
		{name: "when ParseFound with a pull request to merge now then returns the PR it is still in", decision: MergeNow{Number: 7}, want: func(seen Instant) []Found {
			return []Found{{State: "PR", Seen: seen, Entered: OnlySeen{}}}
		}},
		{name: "when ParseFound with a pull request to wait for then returns PR", decision: Waiting{For: MergeUnknown{}}, want: func(seen Instant) []Found {
			return []Found{{State: "PR", Seen: seen, Entered: OnlySeen{}}}
		}},
		{name: "when ParseFound with a PR not told from Editing then returns nothing", decision: Untold{PR: PR{Action: OpenPR{}}}, want: func(Instant) []Found { return nil }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(ms uint32) bool {
				seen := Instant(ms)
				got, err := ParseFound(tt.decision, tt.created, time.UnixMilli(int64(seen)))
				return reflect.DeepEqual(got, tt.want(seen)) && err == nil
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseFoundRefused(t *testing.T) {
	tests := []struct {
		name     string
		decision Decision
		created  Known
		seen     time.Time
		wantErr  string
	}{
		{name: "when ParseFound with a branch created in the year 10000 then returns an error", decision: Settled{State: Scoping{Agreeing: FirstScope{}}}, created: Known{At: 253402300800}, seen: time.UnixMilli(1700000000123), wantErr: "no time of the year 10000 is recorded: a record writes a year in four digits"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := ParseFound(tt.decision, tt.created, tt.seen); got != nil || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %+v, %v, want nothing and %s", got, err, tt.wantErr)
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
		want    []StateEntry
		wantErr string
	}{
		{name: "when ParseMoves with a state that is another one afterwards then returns the move", before: Editing{}, after: AgentReview{Review: 1}, at: time.UnixMilli(1700000000123), want: []StateEntry{{State: "AgentReview", Seen: 1700000000123, Entered: EnteredAt(1700000000123)}}, wantErr: "<nil>"},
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
