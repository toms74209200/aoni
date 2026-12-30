//go:build small

package change_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"testing/quick"

	"github.com/toms74209200/aoni/internal/change"
)

func TestRecordingOnceLaws(t *testing.T) {
	tests := []struct {
		name string
		law  any
	}{
		{name: "when RecordingOnce with attempts seen in any pieces and again then returns having recorded each once", law: func(pieces [][]uint8) bool {
			var store []change.Event
			read := func(string, change.Whose) ([]change.Event, error) { return store, nil }
			record := func(_ string, of change.ChangeName, first change.Happening, rest ...change.Happening) error {
				for _, what := range append([]change.Happening{first}, rest...) {
					store = append(store, change.Event{ID: change.EventID(strconv.Itoa(len(store))), Change: of, What: what})
				}
				return nil
			}
			recordOnce := change.RecordingOnce(read, record)
			want := map[change.AttemptID]bool{}
			for _, runs := range slices.Concat(pieces, pieces) {
				seen := change.AttemptsSeen{}
				for _, run := range runs {
					seen.Attempts = append(seen.Attempts, change.CompleteAttempt{AttemptID: change.AttemptID{Run: change.RunID(run)}})
					want[change.AttemptID{Run: change.RunID(run)}] = true
				}
				if _, err := recordOnce("", change.ChangeName{}, seen); err != nil {
					return false
				}
			}
			return len(store) == len(want) && len(change.ParseHistory(store).Records) == len(want)
		}},
		{name: "when RecordingOnce with a state found again and again then returns having recorded its first sighting", law: func(before []uint8, state uint8, times uint8) bool {
			var store []change.Event
			read := func(string, change.Whose) ([]change.Event, error) { return store, nil }
			record := func(_ string, of change.ChangeName, first change.Happening, rest ...change.Happening) error {
				for _, what := range append([]change.Happening{first}, rest...) {
					store = append(store, change.Event{ID: change.EventID(strconv.Itoa(len(store))), Change: of, What: what})
				}
				return nil
			}
			recordOnce := change.RecordingOnce(read, record)
			var err error
			sightings := 0
			for index, found := range append(before, state) {
				if index == 0 || before[index-1]%3 != found%3 {
					sightings++
				}
				_, recordErr := recordOnce("", change.ChangeName{}, change.Found{State: change.StateName(strconv.Itoa(int(found % 3))), Seen: change.Instant(index), Entered: change.OnlySeen{}})
				err = errors.Join(err, recordErr)
			}
			for at := range times {
				_, recordErr := recordOnce("", change.ChangeName{}, change.Found{State: change.StateName(strconv.Itoa(int(state % 3))), Seen: change.Instant(at), Entered: change.OnlySeen{}})
				err = errors.Join(err, recordErr)
			}
			return err == nil && len(store) == sightings
		}},
		{name: "when RecordingOnce with two processes that read before either recorded then returns having recorded what composes to that of one", law: func(before, found []uint8) bool {
			var store []change.Event
			for _, run := range before {
				store = append(store, change.Event{ID: change.EventID(strconv.Itoa(len(store))), What: change.WorkflowRun{CompleteAttempt: change.CompleteAttempt{AttemptID: change.AttemptID{Run: change.RunID(run)}}}}, change.Event{ID: change.EventID("s" + strconv.Itoa(len(store))), What: change.StateEntry{State: change.StateName(strconv.Itoa(int(run))), Entered: change.OnlySeen{}}})
			}
			course := change.ParseHistory(store).Courses[change.ChangeName{}]
			alone, both := slices.Clone(store), slices.Clone(store)
			for _, process := range []string{"p", "q"} {
				for index, run := range found {
					for kind, seen := range []change.Seen{
						change.AttemptsSeen{Attempts: []change.CompleteAttempt{{AttemptID: change.AttemptID{Run: change.RunID(run)}}}},
						change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Number: change.PullRequestNumber(run), Merging: change.MergeFound{}}},
						change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Number: change.PullRequestNumber(run), Merging: change.MergeMade{Approvals: change.NoReviewers{}}}},
						change.ProcessVersion{Seen: change.Instant(run), Version: change.Version{Settings: change.Undigested{}, Rules: change.Unlistable{}, Checks: change.FileDigests{}, Policies: change.FileDigests{"naming": change.Undigested{}}}},
					} {
						for _, what := range seen.Happenings(course) {
							event := change.Event{ID: change.EventID(fmt.Sprint(process, index, kind)), What: what}
							both = append(both, event)
							if process == "p" {
								alone = append(alone, event)
							}
						}
					}
				}
				for _, what := range (change.Found{State: "Merged", Entered: change.OnlySeen{}}).Happenings(course) {
					event := change.Event{ID: change.EventID(process), What: what}
					both = append(both, event)
					if process == "p" {
						alone = append(alone, event)
					}
				}
			}
			return reflect.DeepEqual(change.ParseHistory(both).Records, change.ParseHistory(alone).Records)
		}},
		{name: "when RecordingOnce with uses cut into stops at any place then returns having recorded tokens that add up to the same", law: func(uses []change.Tokens, cut uint8) bool {
			total := func(stops ...[]change.Tokens) change.Tokens {
				var store []change.Event
				recordOnce := change.RecordingOnce(func(string, change.Whose) ([]change.Event, error) { return store, nil }, func(_ string, of change.ChangeName, first change.Happening, rest ...change.Happening) error {
					for _, what := range append([]change.Happening{first}, rest...) {
						store = append(store, change.Event{ID: change.EventID(strconv.Itoa(len(store))), Change: of, What: what})
					}
					return nil
				})
				for _, stop := range stops {
					reading := change.TokenReading{}
					for _, tokens := range stop {
						reading.Uses = append(reading.Uses, change.Use{Model: change.UnnamedModel{}, UsedBy: change.UsedByAgent, Tokens: tokens})
					}
					if _, err := recordOnce("", change.ChangeName{}, reading); err != nil {
						return change.Tokens{Input: -1}
					}
				}
				sum := change.Tokens{}
				for _, record := range change.ParseHistory(slices.Concat(store, store)).Records {
					tokens := record.What.(change.TokenUsage).Tokens
					sum = change.Tokens{Input: sum.Input + tokens.Input, CacheCreation: sum.CacheCreation + tokens.CacheCreation, CacheRead: sum.CacheRead + tokens.CacheRead, Output: sum.Output + tokens.Output}
				}
				return sum
			}
			at := int(cut) % (len(uses) + 1)
			return total(uses) == total(uses[:at], uses[at:])
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.law, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestRecordingOnce(t *testing.T) {
	tests := []struct {
		name        string
		dir         string
		of          change.ChangeName
		seen        change.Seen
		recorded    []change.Event
		readErr     error
		recordErr   error
		want        []change.Happening
		wantTelling change.Telling
		wantErr     string
	}{
		{name: "when RecordingOnce with a state not seen before then returns having recorded its entry", dir: ".git", of: change.ChangeName{Branch: "b", ID: "c0"}, seen: change.Found{State: "Editing", Seen: 2, Entered: change.OnlySeen{}}, recorded: []change.Event{{ID: "A1", Change: change.ChangeName{Branch: "b", ID: "c0"}, What: change.StateEntry{State: "Scoping", Entered: change.OnlySeen{}}}}, want: []change.Happening{change.StateEntry{State: "Editing", Seen: 2, Entered: change.OnlySeen{}}}, wantTelling: change.News{}, wantErr: "<nil>"},
		{name: "when RecordingOnce with a state seen before then returns having recorded nothing", dir: ".git", of: change.ChangeName{Branch: "b", ID: "c0"}, seen: change.Found{State: "Editing", Seen: 2, Entered: change.OnlySeen{}}, recorded: []change.Event{{ID: "A1", Change: change.ChangeName{Branch: "b", ID: "c0"}, What: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}}}, recordErr: errors.New("disk full"), wantTelling: change.AlreadyTold{}, wantErr: "<nil>"},
		{name: "when RecordingOnce with tokens used before a move whose state another process saw first then returns having recorded them in no state", dir: ".git", of: change.ChangeName{ID: "c0"}, seen: change.TokenReading{Seen: 20, Uses: []change.Use{{At: new(change.Instant(9)), Model: change.UnnamedModel{}, UsedBy: change.UsedByAgent}}}, recorded: []change.Event{
			{ID: "A1", Change: change.ChangeName{ID: "c0"}, What: change.StateEntry{State: "AgentReview", Seen: 1, Entered: change.EnteredAt(1)}},
			{ID: "B2", Change: change.ChangeName{ID: "c0"}, What: change.StateEntry{State: "Editing", Seen: 10, Entered: change.OnlySeen{}}},
			{ID: "C3", Change: change.ChangeName{ID: "c0"}, What: change.StateEntry{State: "Editing", Seen: 11, Entered: change.EnteredAt(11)}},
		}, want: []change.Happening{change.TokenUsage{Seen: 20, Attribution: change.Attribution{State: change.InUntoldState{}, Model: change.UnnamedModel{}, UsedBy: change.UsedByAgent}}}, wantTelling: change.News{}, wantErr: "<nil>"},
		{name: "when RecordingOnce with tokens used between a sighting of a state and the move back into it then returns having recorded them in that state", dir: ".git", of: change.ChangeName{ID: "c0"}, seen: change.TokenReading{Seen: 20, Uses: []change.Use{{At: new(change.Instant(9)), Model: change.UnnamedModel{}, UsedBy: change.UsedByAgent}}}, recorded: []change.Event{
			{ID: "A1", Change: change.ChangeName{ID: "c0"}, What: change.StateEntry{State: "Editing", Seen: 5, Entered: change.OnlySeen{}}},
			{ID: "B2", Change: change.ChangeName{ID: "c0"}, What: change.StateEntry{State: "Editing", Seen: 10, Entered: change.EnteredAt(10)}},
		}, want: []change.Happening{change.TokenUsage{Seen: 20, Attribution: change.Attribution{State: change.InState{Name: "Editing"}, Model: change.UnnamedModel{}, UsedBy: change.UsedByAgent}}}, wantTelling: change.News{}, wantErr: "<nil>"},
		{name: "when RecordingOnce with events that cannot be read then returns the error having recorded nothing", dir: ".git", of: change.ChangeName{Branch: "b", ID: "c0"}, seen: change.Found{State: "Editing", Seen: 2, Entered: change.OnlySeen{}}, readErr: errors.New("disk failure"), wantErr: "disk failure"},
		{name: "when RecordingOnce with an entry that cannot be recorded then returns the error", dir: ".git", of: change.ChangeName{Branch: "b", ID: "c0"}, seen: change.Found{State: "Editing", Seen: 2, Entered: change.OnlySeen{}}, recordErr: errors.New("disk full"), want: []change.Happening{change.StateEntry{State: "Editing", Seen: 2, Entered: change.OnlySeen{}}}, wantErr: "disk full"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []change.Happening
			telling, err := change.RecordingOnce(func(dir string, whose change.Whose) ([]change.Event, error) {
				if dir != tt.dir || whose != change.Whose(change.CourseOf(tt.of)) {
					return nil, fmt.Errorf("read %s, %v", dir, whose)
				}
				return tt.recorded, tt.readErr
			}, func(dir string, of change.ChangeName, first change.Happening, rest ...change.Happening) error {
				if dir != tt.dir || of != tt.of {
					return fmt.Errorf("recorded in %s, %v", dir, of)
				}
				got = append(append(got, first), rest...)
				return tt.recordErr
			})(tt.dir, tt.of, tt.seen)

			if !reflect.DeepEqual(got, tt.want) || reflect.TypeOf(telling) != reflect.TypeOf(tt.wantTelling) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %+v, %T, %v, want %+v, %T, %s", got, telling, err, tt.want, tt.wantTelling, tt.wantErr)
			}
		})
	}
}
