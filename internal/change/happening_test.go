//go:build small

package change

import "testing"

func TestHappened(t *testing.T) {
	tests := []struct {
		name string
		what Happening
		want Instant
	}{
		{name: "when Happened with a run of a check then returns when it started", what: CheckRun{Started: 1, DurationMS: 2}, want: 1},
		{name: "when Happened with an entry into a state then returns when it was seen", what: StateEntry{Seen: 2, Entered: EnteredAt(1)}, want: 2},
		{name: "when Happened with a use of tokens then returns when it was seen", what: TokenUsage{Seen: 1}, want: 1},
		{name: "when Happened with a recorded review then returns when it was recorded", what: RecordedReview{At: 1}, want: 1},
		{name: "when Happened with a settled finding then returns when it was settled", what: SettledFinding{At: 1}, want: 1},
		{name: "when Happened with a disputed finding then returns when it was disputed", what: DisputedFinding{At: 1}, want: 1},
		{name: "when Happened with an entry in a thread then returns when it was recorded", what: ThreadTrace{At: 1}, want: 1},
		{name: "when Happened with a run of a workflow then returns when it was seen", what: WorkflowRun{Seen: 4, CompleteAttempt: CompleteAttempt{AttemptID: AttemptID{Started: 1}, Created: 2, Updated: 3}}, want: 4},
		{name: "when Happened with a merge then returns when it was seen", what: ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: 2, Opened: 1}}, want: 2},
		{name: "when Happened with a version of the process then returns when it was seen", what: ProcessVersion{Seen: 1}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.what.Happened(); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
