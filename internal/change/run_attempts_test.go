//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseAttempts(t *testing.T) {
	tests := []struct {
		name     string
		expected []WorkflowName
		commits  []CommitID
		list     string
		want     AttemptsRead
	}{
		{name: "when ParseAttempts with a run that passed then returns its attempt", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"2026-12-29T01:02:03Z","updatedAt":"2026-12-29T03:00:00Z","databaseId":50000000001,"startedAt":"2026-12-29T02:00:00Z","event":"push"}]`, want: Attempts{First: RunAttempt{Workflow: "build", Event: "push", Run: 50000000001, Conclusion: "success", Created: 1798506123000, Started: 1798509600000, Updated: 1798513200000}, Rest: []RunAttempt{}}},
		{name: "when ParseAttempts with runs that ended in every way then returns each in the word of GitHub as listed", expected: []WorkflowName{"build", "test"}, commits: []CommitID{"a", "b", "c"}, list: `[{"workflowName":"test","headSha":"c","status":"completed","conclusion":"timed_out","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":3,"startedAt":"1970-01-01T00:00:02Z","event":"push"},{"workflowName":"build","headSha":"b","status":"completed","conclusion":"skipped","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":2,"startedAt":"1970-01-01T00:00:02Z","event":"push"},{"workflowName":"build","headSha":"a","status":"completed","conclusion":"cancelled","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: Attempts{First: RunAttempt{Workflow: "test", Event: "push", Run: 3, Conclusion: "timed_out", Created: 1000, Started: 2000, Updated: 3000}, Rest: []RunAttempt{{Workflow: "build", Event: "push", Run: 2, Conclusion: "skipped", Created: 1000, Started: 2000, Updated: 3000}, {Workflow: "build", Event: "push", Run: 1, Conclusion: "cancelled", Created: 1000, Started: 2000, Updated: 3000}}}},
		{name: "when ParseAttempts with no runs then returns NoAttempts", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[]`, want: NoAttempts{}},
		{name: "when ParseAttempts with a run awaiting approval then returns NoAttempts", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"action_required","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: NoAttempts{}},
		{name: "when ParseAttempts with a run in progress then returns NoAttempts", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"in_progress","conclusion":"","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: NoAttempts{}},
		{name: "when ParseAttempts with a run of a workflow that is not expected then returns NoAttempts", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"deploy","headSha":"a","status":"completed","conclusion":"success","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: NoAttempts{}},
		{name: "when ParseAttempts with a run on a commit outside the pull request then returns NoAttempts", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"b","status":"completed","conclusion":"success","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: NoAttempts{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseAttempts(tt.expected, tt.commits, []byte(tt.list))

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseAttemptsUntold(t *testing.T) {
	tests := []struct {
		name     string
		expected []WorkflowName
		commits  []CommitID
		list     string
		want     string
	}{
		{name: "when ParseAttempts with a run without its number then returns UntoldAttempts naming the workflow", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: `{cannot record the runs of the workflow "build" in the telemetry, which changes nothing else: gh does not give the number, the event, the conclusion and the times of the run "u1"}`},
		{name: "when ParseAttempts with a run without its event then returns UntoldAttempts naming the workflow", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z"}]`, want: `{cannot record the runs of the workflow "build" in the telemetry, which changes nothing else: gh does not give the number, the event, the conclusion and the times of the run "u1"}`},
		{name: "when ParseAttempts with a run without its conclusion then returns UntoldAttempts naming the workflow", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","url":"u1","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: `{cannot record the runs of the workflow "build" in the telemetry, which changes nothing else: gh does not give the number, the event, the conclusion and the times of the run "u1"}`},
		{name: "when ParseAttempts with a run without its creation then returns UntoldAttempts naming the workflow", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: `{cannot record the runs of the workflow "build" in the telemetry, which changes nothing else: gh does not give the number, the event, the conclusion and the times of the run "u1"}`},
		{name: "when ParseAttempts with a run whose start gh gives as the zero time then returns UntoldAttempts naming the workflow", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"0001-01-01T00:00:00Z","event":"push"}]`, want: `{cannot record the runs of the workflow "build" in the telemetry, which changes nothing else: gh does not give the number, the event, the conclusion and the times of the run "u1"}`},
		{name: "when ParseAttempts with a run without its update then returns UntoldAttempts naming the workflow", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"1970-01-01T00:00:01Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: `{cannot record the runs of the workflow "build" in the telemetry, which changes nothing else: gh does not give the number, the event, the conclusion and the times of the run "u1"}`},
		{name: "when ParseAttempts with a list that is not JSON then returns UntoldAttempts naming the workflows expected", expected: []WorkflowName{"build", "test"}, commits: []CommitID{"a"}, list: `not JSON`, want: `{cannot record the runs of the workflows ["build" "test"] in the telemetry, which changes nothing else: gh gave no list of runs: invalid character 'o' in literal null (expecting 'u')}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseAttempts(tt.expected, tt.commits, []byte(tt.list))

			if _, untold := got.(UntoldAttempts); !untold || fmt.Sprint(got) != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnrecordedAttemptsError(t *testing.T) {
	tests := []struct {
		name     string
		attempts Attempts
		err      error
		want     string
	}{
		{name: "when Error with an attempt then returns the workflow with the cause", attempts: Attempts{First: RunAttempt{Workflow: "build"}}, err: errors.New("disk full"), want: `cannot record the runs of the workflows ["build"] in the telemetry, which changes nothing else: disk full`},
		{name: "when Error with several attempts of a workflow then returns each workflow once", attempts: Attempts{First: RunAttempt{Workflow: "build"}, Rest: []RunAttempt{{Workflow: "test"}, {Workflow: "build"}, {Workflow: "test"}}}, err: errors.New("disk full"), want: `cannot record the runs of the workflows ["build" "test"] in the telemetry, which changes nothing else: disk full`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := UnrecordedAttempts{Attempts: tt.attempts, Err: tt.err}.Error()

			if got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
