//go:build small

package change

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"testing/quick"
)

func TestCourseThen(t *testing.T) {
	tests := []struct {
		name   string
		course Course
		what   Happening
		want   Telling
	}{
		{name: "when Then with a state and no state before it then returns News with it in the course", what: StateEntry{State: "Editing", Seen: 2, Entered: OnlySeen{}}, want: News{Course: Course{states: []StateEntry{{State: "Editing", Seen: 2, Entered: OnlySeen{}}}}}},
		{name: "when Then with a state that another one followed then returns News with it last in the course", course: Course{states: []StateEntry{{State: "Editing", Entered: OnlySeen{}}, {State: "PR", Entered: OnlySeen{}}}}, what: StateEntry{State: "Editing", Seen: 2, Entered: OnlySeen{}}, want: News{Course: Course{states: []StateEntry{{State: "Editing", Entered: OnlySeen{}}, {State: "PR", Entered: OnlySeen{}}, {State: "Editing", Seen: 2, Entered: OnlySeen{}}}}}},
		{name: "when Then with the last state seen again then returns AlreadyTold", course: Course{states: []StateEntry{{State: "PR", Entered: OnlySeen{}}, {State: "Editing", Seen: 1, Entered: EnteredAt(1)}}}, what: StateEntry{State: "Editing", Seen: 2, Entered: OnlySeen{}}, want: AlreadyTold{}},
		{name: "when Then with the last state entered at the same time then returns AlreadyTold", course: Course{states: []StateEntry{{State: "Scoping", Seen: 2, Entered: EnteredAt(1)}}}, what: StateEntry{State: "Scoping", Seen: 3, Entered: EnteredAt(1)}, want: AlreadyTold{}},
		{name: "when Then with the last state entered at another time then returns News as the change had left it", course: Course{states: []StateEntry{{State: "Editing", Seen: 2, Entered: OnlySeen{}}}}, what: StateEntry{State: "Editing", Seen: 3, Entered: EnteredAt(3)}, want: News{Course: Course{states: []StateEntry{{State: "Editing", Seen: 2, Entered: OnlySeen{}}, {State: "Editing", Seen: 3, Entered: EnteredAt(3)}}}}},
		{name: "when Then with a move into the last state by a clock behind that of its sighting then returns News as the two are not compared", course: Course{states: []StateEntry{{State: "Editing", Seen: 11, Entered: OnlySeen{}}}}, what: StateEntry{State: "Editing", Seen: 10, Entered: EnteredAt(10)}, want: News{Course: Course{states: []StateEntry{{State: "Editing", Seen: 11, Entered: OnlySeen{}}, {State: "Editing", Seen: 10, Entered: EnteredAt(10)}}}}},
		{name: "when Then with a last state that is a word for none then returns News", course: Course{states: []StateEntry{{State: "editing", Entered: OnlySeen{}}}}, what: StateEntry{State: "Editing", Seen: 2, Entered: OnlySeen{}}, want: News{Course: Course{states: []StateEntry{{State: "editing", Entered: OnlySeen{}}, {State: "Editing", Seen: 2, Entered: OnlySeen{}}}}}},
		{name: "when Then with an attempt not seen before then returns News with it in the course", course: Course{states: []StateEntry{{State: "PR", Entered: OnlySeen{}}}, attempts: []AttemptID{{Run: 1, Started: 1}}}, what: WorkflowRun{Seen: 5, CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 2, Started: 1}}}, want: News{Course: Course{states: []StateEntry{{State: "PR", Entered: OnlySeen{}}}, attempts: []AttemptID{{Run: 1, Started: 1}, {Run: 2, Started: 1}}}}},
		{name: "when Then with a run started again then returns News with the attempt in the course", course: Course{attempts: []AttemptID{{Run: 2, Started: 1}}}, what: WorkflowRun{Seen: 5, CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 2, Started: 3}}}, want: News{Course: Course{attempts: []AttemptID{{Run: 2, Started: 1}, {Run: 2, Started: 3}}}}},
		{name: "when Then with an attempt seen before then returns AlreadyTold", course: Course{attempts: []AttemptID{{Run: 2, Started: 1}, {Run: 1, Started: 1}}}, what: WorkflowRun{Seen: 5, CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 2, Started: 1}}}, want: AlreadyTold{}},
		{name: "when Then with a merge found and none before it then returns News with it in the course", course: Course{states: []StateEntry{{State: "Merged", Entered: OnlySeen{}}}, found: []PullRequestNumber{6}, made: []PullRequestNumber{5}}, what: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: 7, Merging: MergeFound{}}}, want: News{Course: Course{states: []StateEntry{{State: "Merged", Entered: OnlySeen{}}}, found: []PullRequestNumber{6, 7}, made: []PullRequestNumber{5}}}},
		{name: "when Then with a merge found that was found before then returns AlreadyTold", course: Course{found: []PullRequestNumber{7, 6}}, what: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: 7, Merging: MergeFound{}}}, want: AlreadyTold{}},
		{name: "when Then with a merge found that aoni made then returns AlreadyTold", course: Course{made: []PullRequestNumber{7, 6}}, what: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: 7, Merging: MergeFound{}}}, want: AlreadyTold{}},
		{name: "when Then with a merge made that was only found before then returns News as it alone knows the reviewers", course: Course{found: []PullRequestNumber{7}, made: []PullRequestNumber{6}}, what: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: 7, Merging: MergeMade{Approvals: NoReviewers{}}}}, want: News{Course: Course{found: []PullRequestNumber{7}, made: []PullRequestNumber{6, 7}}}},
		{name: "when Then with a merge made that another process told as made then returns AlreadyTold", course: Course{made: []PullRequestNumber{7, 6}}, what: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: 7, Merging: MergeMade{Approvals: NoReviewers{}}}}, want: AlreadyTold{}},
		{name: "when Then with a version of the process and none before it then returns News with it as the last of the course", course: Course{found: []PullRequestNumber{6}}, what: ProcessVersion{Seen: 9, Version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}, want: News{Course: Course{found: []PullRequestNumber{6}, version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}}},
		{name: "when Then with the version the change is under whose files were listed in another order then returns AlreadyTold", course: Course{version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}, what: ProcessVersion{Seen: 8, Version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"b": Undigested{}, "a": Digest("1")}}}, want: AlreadyTold{}},
		{name: "when Then with another version of aoni then returns News", course: Course{version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}, what: ProcessVersion{Seen: 9, Version: Version{Aoni: "1.2.3", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}, want: News{Course: Course{version: Version{Aoni: "1.2.3", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}}},
		{name: "when Then with a file of settings that was not there then returns News", course: Course{version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}, what: ProcessVersion{Seen: 9, Version: Version{Aoni: "dev", Settings: Undigested{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}, want: News{Course: Course{version: Version{Aoni: "dev", Settings: Undigested{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}}},
		{name: "when Then with a file whose digest differs then returns News", course: Course{version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}, what: ProcessVersion{Seen: 9, Version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("2"), "b": Undigested{}}}}, want: News{Course: Course{version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("2"), "b": Undigested{}}}}}},
		{name: "when Then with a file fewer then returns News", course: Course{version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}, what: ProcessVersion{Seen: 9, Version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1")}}}, want: News{Course: Course{version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1")}}}}},
		{name: "when Then with a run of a check then returns News with the course as it was", course: Course{attempts: []AttemptID{{Run: 2, Started: 1}}}, what: CheckRun{}, want: News{Course: Course{attempts: []AttemptID{{Run: 2, Started: 1}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.course.Then(tt.what); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCourseThenLaws(t *testing.T) {
	tests := []struct {
		name  string
		one   Happening
		other Happening
	}{
		{name: "when Then with two courses told on from the same one then returns neither changed by the other", one: StateEntry{State: "Editing", Entered: EnteredAt(0)}, other: StateEntry{State: "PR", Entered: EnteredAt(0)}},
		{name: "when Then with two attempts told on from the same course then returns neither changed by the other", one: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: -1}}}, other: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: -2}}}},
		{name: "when Then with two merges found told on from the same course then returns neither changed by the other", one: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: -1, Merging: MergeFound{}}}, other: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: -2, Merging: MergeFound{}}}},
		{name: "when Then with two merges made told on from the same course then returns neither changed by the other", one: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: -1, Merging: MergeMade{Approvals: NoReviewers{}}}}, other: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: -2, Merging: MergeMade{Approvals: NoReviewers{}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(states []uint8) bool {
				course := Course{}
				for index := range states {
					for _, what := range []Happening{StateEntry{Seen: Instant(index), Entered: EnteredAt(index)}, WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: RunID(index)}}}, ChangeMerge{PullRequestMerge: PullRequestMerge{Number: PullRequestNumber(index), Merging: MergeFound{}}}, ChangeMerge{PullRequestMerge: PullRequestMerge{Number: PullRequestNumber(index), Merging: MergeMade{Approvals: NoReviewers{}}}}} {
						if news, is := course.Then(what).(News); is {
							course = news.Course
						}
					}
				}
				told := course.Then(tt.one).(News).Course
				course.Then(tt.other)
				return told.Then(tt.one) == Telling(AlreadyTold{})
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseHistory(t *testing.T) {
	tests := []struct {
		name     string
		recorded []Event
		want     []Record
	}{
		{name: "when ParseHistory with nothing recorded then returns no record", want: []Record{}},
		{name: "when ParseHistory with events recorded out of order then returns them oldest first with those of the same time as recorded", recorded: []Event{
			{ID: "D4", Change: ChangeName{Branch: "b", ID: "c0"}, What: CheckRun{Started: 2000}},
			{ID: "C3", Change: ChangeName{Branch: "b", ID: "c0"}, What: StateEntry{State: "Editing", Seen: 1000, Entered: OnlySeen{}}},
			{ID: "B2", Change: ChangeName{Branch: "b", ID: "c0"}, What: CheckRun{Started: 1000}},
			{ID: "A1", Change: ChangeName{Branch: "b", ID: "c0"}, What: ThreadTrace{At: 0}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{Branch: "b", ID: "D4"}, What: ThreadTrace{At: 0}},
			{ID: "C3", Change: ToldChange{Branch: "b", ID: "D4"}, What: StateEntry{State: "Editing", Seen: 1000, Entered: OnlySeen{}}},
			{ID: "B2", Change: ToldChange{Branch: "b", ID: "D4"}, What: CheckRun{Started: 1000}},
			{ID: "D4", Change: ToldChange{Branch: "b", ID: "D4"}, What: CheckRun{Started: 2000}},
		}},
		{name: "when ParseHistory with changes of one branch and of one id then returns each named by its own first event", recorded: []Event{
			{ID: "A1", Change: ChangeName{Branch: "a", ID: "c0"}, What: CheckRun{}},
			{ID: "B2", Change: ChangeName{Branch: "a", ID: "c1"}, What: CheckRun{}},
			{ID: "C3", Change: ChangeName{Branch: "b", ID: "c0"}, What: CheckRun{}},
			{ID: "D4", Change: ChangeName{Branch: "a", ID: "c0"}, What: CheckRun{}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{Branch: "a", ID: "A1"}, What: CheckRun{}},
			{ID: "B2", Change: ToldChange{Branch: "a", ID: "B2"}, What: CheckRun{}},
			{ID: "C3", Change: ToldChange{Branch: "b", ID: "C3"}, What: CheckRun{}},
			{ID: "D4", Change: ToldChange{Branch: "a", ID: "A1"}, What: CheckRun{}},
		}},
		{name: "when ParseHistory with a state seen by two processes at once then returns its first sighting", recorded: []Event{
			{ID: "A1", What: StateEntry{State: "Scoping", Seen: 2, Entered: EnteredAt(1)}}, {ID: "B2", What: StateEntry{State: "Scoping", Seen: 1, Entered: EnteredAt(1)}}, {ID: "C3", What: StateEntry{State: "Scoping", Seen: 3, Entered: OnlySeen{}}},
		}, want: []Record{{ID: "A1", Change: ToldChange{ID: "A1"}, What: StateEntry{State: "Scoping", Seen: 2, Entered: EnteredAt(1)}}}},
		{name: "when ParseHistory with a state the change came back to then returns each entry", recorded: []Event{
			{ID: "A1", What: StateEntry{State: "Editing", Seen: 1, Entered: OnlySeen{}}}, {ID: "B2", What: StateEntry{State: "AgentReview", Seen: 2, Entered: OnlySeen{}}}, {ID: "C3", What: StateEntry{State: "Editing", Seen: 3, Entered: OnlySeen{}}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{ID: "A1"}, What: StateEntry{State: "Editing", Seen: 1, Entered: OnlySeen{}}}, {ID: "B2", Change: ToldChange{ID: "A1"}, What: StateEntry{State: "AgentReview", Seen: 2, Entered: OnlySeen{}}}, {ID: "C3", Change: ToldChange{ID: "A1"}, What: StateEntry{State: "Editing", Seen: 3, Entered: OnlySeen{}}},
		}},
		{name: "when ParseHistory with a move whose state another process saw between the ledger and the clock then returns both as the change may have left it in between", recorded: []Event{
			{ID: "A1", What: StateEntry{State: "Editing", Seen: 5, Entered: OnlySeen{}}}, {ID: "B2", What: StateEntry{State: "Editing", Seen: 10, Entered: EnteredAt(10)}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{ID: "A1"}, What: StateEntry{State: "Editing", Seen: 5, Entered: OnlySeen{}}}, {ID: "B2", Change: ToldChange{ID: "A1"}, What: StateEntry{State: "Editing", Seen: 10, Entered: EnteredAt(10)}},
		}},
		{name: "when ParseHistory with a move to the state last seen then returns both as the change had left it unseen", recorded: []Event{
			{ID: "A1", What: StateEntry{State: "AgentReview", Seen: 1, Entered: EnteredAt(1)}}, {ID: "B2", What: StateEntry{State: "AgentReview", Seen: 5, Entered: EnteredAt(5)}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{ID: "A1"}, What: StateEntry{State: "AgentReview", Seen: 1, Entered: EnteredAt(1)}}, {ID: "B2", Change: ToldChange{ID: "A1"}, What: StateEntry{State: "AgentReview", Seen: 5, Entered: EnteredAt(5)}},
		}},
		{name: "when ParseHistory with an attempt seen by two processes at once then returns the one recorded first", recorded: []Event{
			{ID: "A1", What: WorkflowRun{Seen: 5, CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 1}}}}, {ID: "B2", What: WorkflowRun{Seen: 6, CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 1}}}},
		}, want: []Record{{ID: "A1", Change: ToldChange{ID: "A1"}, What: WorkflowRun{Seen: 5, CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 1}}}}}},
		{name: "when ParseHistory with a run started again and another run then returns every attempt", recorded: []Event{
			{ID: "A1", What: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 1}}}}, {ID: "B2", What: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 2}}}}, {ID: "C3", What: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 8, Started: 1}}}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{ID: "A1"}, What: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 1}}}}, {ID: "B2", Change: ToldChange{ID: "A1"}, What: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 2}}}}, {ID: "C3", Change: ToldChange{ID: "A1"}, What: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 8, Started: 1}}}},
		}},
		{name: "when ParseHistory with an attempt known to two changes then returns that of each", recorded: []Event{
			{ID: "A1", Change: ChangeName{ID: "c0"}, What: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 1}}}}, {ID: "B2", Change: ChangeName{ID: "c1"}, What: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 1}}}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{ID: "A1"}, What: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 1}}}}, {ID: "B2", Change: ToldChange{ID: "B2"}, What: WorkflowRun{CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: 7, Started: 1}}}},
		}},
		{name: "when ParseHistory with a merge found by two processes after a third made it then returns the one made", recorded: []Event{
			{ID: "A1", What: ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: 9, Number: 7, Merging: MergeMade{Approvals: NoReviewers{}}}}}, {ID: "B2", What: ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: 8, Number: 7, Merging: MergeFound{}}}}, {ID: "C3", What: ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: 7, Number: 7, Merging: MergeFound{}}}},
		}, want: []Record{{ID: "A1", Change: ToldChange{ID: "A1"}, What: ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: 9, Number: 7, Merging: MergeMade{Approvals: NoReviewers{}}}}}}},
		{name: "when ParseHistory with a merge found twice before the process that made it told so then returns the one found first and the one made", recorded: []Event{
			{ID: "A1", What: ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: 1, Number: 7, Merging: MergeFound{}}}}, {ID: "B2", What: ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: 2, Number: 7, Merging: MergeFound{}}}}, {ID: "C3", What: ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: 3, Number: 7, Merging: MergeMade{Approvals: NoReviewers{}}}}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{ID: "A1"}, What: ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: 1, Number: 7, Merging: MergeFound{}}}}, {ID: "C3", Change: ToldChange{ID: "A1"}, What: ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: 3, Number: 7, Merging: MergeMade{Approvals: NoReviewers{}}}}},
		}},
		{name: "when ParseHistory with a version the change was under before then returns it again as a record", recorded: []Event{
			{ID: "A1", What: ProcessVersion{Seen: 1, Version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}}, {ID: "B2", What: ProcessVersion{Seen: 2, Version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}}, {ID: "C3", What: ProcessVersion{Seen: 3, Version: Version{Aoni: "1.2.3", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}}, {ID: "D4", What: ProcessVersion{Seen: 4, Version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{ID: "A1"}, What: ProcessVersion{Seen: 1, Version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}}, {ID: "C3", Change: ToldChange{ID: "A1"}, What: ProcessVersion{Seen: 3, Version: Version{Aoni: "1.2.3", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}}, {ID: "D4", Change: ToldChange{ID: "A1"}, What: ProcessVersion{Seen: 4, Version: Version{Aoni: "dev", Settings: NoSettings{}, Rules: FileDigests{}, Checks: Unlistable{}, Policies: FileDigests{"a": Digest("1"), "b": Undigested{}}}}},
		}},
		{name: "when ParseHistory with a merge known to two changes then returns that of each", recorded: []Event{
			{ID: "A1", Change: ChangeName{ID: "c0"}, What: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: 7, Merging: MergeFound{}}}}, {ID: "B2", Change: ChangeName{ID: "c1"}, What: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: 7, Merging: MergeFound{}}}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{ID: "A1"}, What: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: 7, Merging: MergeFound{}}}}, {ID: "B2", Change: ToldChange{ID: "B2"}, What: ChangeMerge{PullRequestMerge: PullRequestMerge{Number: 7, Merging: MergeFound{}}}},
		}},
		{name: "when ParseHistory with two equal runs of a check and equal tokens of two stops then returns all of them", recorded: []Event{
			{ID: "A1", What: CheckRun{Check: "lint", End: ShellExited{Code: 1}}}, {ID: "B2", What: CheckRun{Check: "lint", End: ShellExited{Code: 1}}}, {ID: "C3", What: TokenUsage{Tokens: Tokens{Input: 1}}}, {ID: "D4", What: TokenUsage{Tokens: Tokens{Input: 1}}},
		}, want: []Record{
			{ID: "A1", Change: ToldChange{ID: "A1"}, What: CheckRun{Check: "lint", End: ShellExited{Code: 1}}}, {ID: "B2", Change: ToldChange{ID: "A1"}, What: CheckRun{Check: "lint", End: ShellExited{Code: 1}}}, {ID: "C3", Change: ToldChange{ID: "A1"}, What: TokenUsage{Tokens: Tokens{Input: 1}}}, {ID: "D4", Change: ToldChange{ID: "A1"}, What: TokenUsage{Tokens: Tokens{Input: 1}}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseHistory(tt.recorded).Records; !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseEvent(t *testing.T) {
	tests := []struct {
		name    string
		told    ToldEvent
		want    Event
		wantErr string
	}{
		{name: "when ParseEvent with a body of its kind then returns what happened to the change", told: ToldEvent{ID: "A1", Change: ChangeName{Branch: "b", ID: "c0"}, Kind: "state-entry", Body: []byte(`{"seen-at":"1970-01-01T00:00:00.001Z","state":"Editing"}`)}, want: Event{ID: "A1", Change: ChangeName{Branch: "b", ID: "c0"}, What: StateEntry{State: "Editing", Seen: 1, Entered: OnlySeen{}}}, wantErr: "<nil>"},
		{name: "when ParseEvent with a body of another kind then returns an error that names the event", told: ToldEvent{ID: "A1", Kind: "check-run", Body: []byte(`{"seen-at":"1970-01-01T00:00:00.001Z","state":"Editing"}`)}, wantErr: `the event "A1": the run of a check does not tell its check, its transition and its times`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := ParseEvent(tt.told); !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %+v, %v, want %+v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseHistoryLaws(t *testing.T) {
	type seed struct {
		Kind, Change, State, Run, Started, At uint8
		Moved                                 bool
	}
	kept := func(events []Event) []Event {
		told := map[EventID]bool{}
		for _, record := range ParseHistory(events).Records {
			told[record.ID] = true
		}
		return slices.DeleteFunc(slices.Clone(events), func(event Event) bool { return !told[event.ID] })
	}
	tests := []struct {
		name    string
		changes []ChangeName
		states  []StateName
		times   []Instant
		runs    []RunID
		starts  []Instant
		law     func(pieces [][]Event) bool
	}{
		{name: "when ParseHistory with pieces told on one by one from what was kept then returns what it does with all of them at once", changes: []ChangeName{{ID: "c0"}, {ID: "c1"}}, states: []StateName{"Editing", "PR"}, times: []Instant{1, 2, 3}, runs: []RunID{1, 2}, starts: []Instant{1, 2}, law: func(pieces [][]Event) bool {
			a, b, c := pieces[0], pieces[1], pieces[2]
			return reflect.DeepEqual(ParseHistory(slices.Concat(kept(slices.Concat(kept(a), b)), c)), ParseHistory(slices.Concat(a, b, c)))
		}},
		{name: "when ParseHistory with pieces composed one by one then returns what it does with all of them at once", changes: []ChangeName{{ID: "c0"}, {ID: "c1"}}, states: []StateName{"Editing", "PR"}, times: []Instant{1, 2, 3}, runs: []RunID{1, 2}, starts: []Instant{1, 2}, law: func(pieces [][]Event) bool {
			a, b, c := pieces[0], pieces[1], pieces[2]
			whole := ParseHistory(slices.Concat(a, b, c))
			left := ParseHistory(slices.Concat(kept(slices.Concat(kept(a), kept(b))), kept(c)))
			right := ParseHistory(slices.Concat(kept(a), kept(slices.Concat(kept(b), kept(c)))))
			return reflect.DeepEqual(left, whole) && reflect.DeepEqual(right, whole)
		}},
		{name: "when ParseHistory with pieces received again and again then returns what it does with each once", changes: []ChangeName{{ID: "c0"}, {ID: "c1"}}, states: []StateName{"Editing", "PR"}, times: []Instant{1, 2, 3}, runs: []RunID{1, 2}, starts: []Instant{1, 2}, law: func(pieces [][]Event) bool {
			a, b, c := pieces[0], pieces[1], pieces[2]
			return reflect.DeepEqual(ParseHistory(slices.Concat(a, b, a, c, b, b, a)), ParseHistory(slices.Concat(a, b, c)))
		}},
		{name: "when ParseHistory with more events than before then returns every record it did before unchanged", changes: []ChangeName{{ID: "c0"}, {ID: "c1"}}, states: []StateName{"Editing", "PR"}, times: []Instant{1, 2, 3}, runs: []RunID{1, 2}, starts: []Instant{1, 2}, law: func(pieces [][]Event) bool {
			a, b, c := pieces[0], pieces[1], pieces[2]
			later := ParseHistory(slices.Concat(a, b, c)).Records
			return !slices.ContainsFunc(ParseHistory(a).Records, func(before Record) bool {
				return !slices.ContainsFunc(later, func(record Record) bool { return reflect.DeepEqual(record, before) })
			})
		}},
		{name: "when ParseHistory with the events of one change alone then returns the course it has among all", changes: []ChangeName{{ID: "c0"}, {ID: "c1"}, {Branch: "b", ID: "c1"}}, states: []StateName{"Editing", "PR"}, times: []Instant{1, 2, 3}, runs: []RunID{1, 2}, starts: []Instant{1, 2}, law: func(pieces [][]Event) bool {
			a, b, c := pieces[0], pieces[1], pieces[2]
			all := slices.Concat(a, b, c)
			for of, course := range ParseHistory(all).Courses {
				alone := slices.DeleteFunc(slices.Clone(all), func(event Event) bool { return event.Change != of })
				if !reflect.DeepEqual(ParseHistory(alone).Courses, map[ChangeName]Course{of: course}) {
					return false
				}
			}
			return true
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(first, second, third []seed) bool {
				made := len(tt.name)
				pieces := [][]Event{}
				for _, seeds := range [][]seed{first, second, third} {
					piece := []Event{}
					for _, s := range seeds {
						at := tt.times[int(s.At)%len(tt.times)]
						entry := StateEntry{State: tt.states[int(s.State)%len(tt.states)], Seen: at, Entered: OnlySeen{}}
						if s.Moved {
							entry.Entered = EnteredAt(at)
						}
						happened := []Happening{
							entry, StateEntry{State: entry.State, Seen: at, Entered: OnlySeen{}},
							WorkflowRun{Seen: at, CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Run: tt.runs[int(s.Run)%len(tt.runs)], Started: tt.starts[int(s.Started)%len(tt.starts)]}}},
							ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: at, Number: PullRequestNumber(tt.runs[int(s.Run)%len(tt.runs)]), Merging: MergeFound{}}},
							ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: at, Number: PullRequestNumber(tt.runs[int(s.Run)%len(tt.runs)]), Merging: MergeMade{Approvals: NoReviewers{}}}},
							ProcessVersion{Seen: at, Version: Version{Aoni: string(tt.states[int(s.State)%len(tt.states)]), Settings: NoSettings{}, Rules: FileDigests{string(entry.State): Undigested{}}, Checks: FileDigests{}, Policies: Unlistable{}}},
							CheckRun{Started: at}, TokenUsage{Seen: at, Tokens: Tokens{Input: Tally(s.Run)}},
						}
						made++
						piece = append(piece, Event{ID: EventID(strconv.Itoa(made)), Change: tt.changes[int(s.Change)%len(tt.changes)], What: happened[int(s.Kind)%len(happened)]})
					}
					pieces = append(pieces, piece)
				}
				return tt.law(pieces)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
