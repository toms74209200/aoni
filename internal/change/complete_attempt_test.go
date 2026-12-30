//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseAttempts(t *testing.T) {
	tests := []struct {
		name       string
		expected   []WorkflowName
		commits    []CommitID
		list       string
		want       []CompleteAttempt
		wantUntold string
	}{
		{name: "when ParseAttempts with a run that passed then returns its attempt", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"2026-12-29T01:02:03Z","updatedAt":"2026-12-29T03:00:00Z","databaseId":50000000001,"startedAt":"2026-12-29T02:00:00Z","event":"push"}]`, want: []CompleteAttempt{{AttemptID: AttemptID{Run: 50000000001, Started: 1798509600000}, Workflow: "build", Event: "push", Conclusion: "success", Created: 1798506123000, Updated: 1798513200000}}, wantUntold: "[]"},
		{name: "when ParseAttempts with runs that ended in every way then returns each in the word of GitHub as listed", expected: []WorkflowName{"build", "test"}, commits: []CommitID{"a", "b", "c"}, list: `[{"workflowName":"test","headSha":"c","status":"completed","conclusion":"timed_out","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":3,"startedAt":"1970-01-01T00:00:02Z","event":"push"},{"workflowName":"build","headSha":"b","status":"completed","conclusion":"skipped","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":2,"startedAt":"1970-01-01T00:00:02Z","event":"push"},{"workflowName":"build","headSha":"a","status":"completed","conclusion":"cancelled","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: []CompleteAttempt{{AttemptID: AttemptID{Run: 3, Started: 2000}, Workflow: "test", Event: "push", Conclusion: "timed_out", Created: 1000, Updated: 3000}, {AttemptID: AttemptID{Run: 2, Started: 2000}, Workflow: "build", Event: "push", Conclusion: "skipped", Created: 1000, Updated: 3000}, {AttemptID: AttemptID{Run: 1, Started: 2000}, Workflow: "build", Event: "push", Conclusion: "cancelled", Created: 1000, Updated: 3000}}, wantUntold: "[]"},
		{name: "when ParseAttempts with no runs then returns none", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[]`, want: nil, wantUntold: "[]"},
		{name: "when ParseAttempts with a run awaiting approval then returns none", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"action_required","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: nil, wantUntold: "[]"},
		{name: "when ParseAttempts with a run in progress then returns none", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"in_progress","conclusion":"","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: nil, wantUntold: "[]"},
		{name: "when ParseAttempts with a run of a workflow that is not expected then returns none", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"deploy","headSha":"a","status":"completed","conclusion":"success","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: nil, wantUntold: "[]"},
		{name: "when ParseAttempts with a run on a commit outside the pull request then returns none", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"b","status":"completed","conclusion":"success","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, want: nil, wantUntold: "[]"},
		{name: "when ParseAttempts with a run without its number then returns that it was not told naming the run", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, wantUntold: `[the run 0 of the workflow "build" does not tell its number, its event, its conclusion and its times]`},
		{name: "when ParseAttempts with a run without its event then returns that it was not told naming the run", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z"}]`, wantUntold: `[the run 1 of the workflow "build" does not tell its number, its event, its conclusion and its times]`},
		{name: "when ParseAttempts with a run without its conclusion then returns that it was not told naming the run", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","url":"u1","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, wantUntold: `[the run 1 of the workflow "build" does not tell its number, its event, its conclusion and its times]`},
		{name: "when ParseAttempts with a run without its creation then returns that it was not told naming the run", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, wantUntold: `[the run 1 of the workflow "build" does not tell its number, its event, its conclusion and its times]`},
		{name: "when ParseAttempts with a run whose start gh gives as the zero time then returns that it was not told naming the run", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","databaseId":1,"startedAt":"0001-01-01T00:00:00Z","event":"push"}]`, wantUntold: `[the run 1 of the workflow "build" does not tell its number, its event, its conclusion and its times]`},
		{name: "when ParseAttempts with a run without its update then returns that it was not told naming the run", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"1970-01-01T00:00:01Z","databaseId":1,"startedAt":"1970-01-01T00:00:02Z","event":"push"}]`, wantUntold: `[the run 1 of the workflow "build" does not tell its number, its event, its conclusion and its times]`},
		{name: "when ParseAttempts with a list that is not JSON then returns that nothing was told of the workflows expected", expected: []WorkflowName{"build", "test"}, commits: []CommitID{"a"}, list: `not JSON`, wantUntold: `[gh gave no list of the runs of the workflows ["build" "test"]: invalid character 'o' in literal null (expecting 'u')]`},
		{name: "when ParseAttempts with a run that is not told among others then returns the others", expected: []WorkflowName{"build"}, commits: []CommitID{"a"}, list: `[{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","startedAt":"1970-01-01T00:00:02Z","event":"push"},{"workflowName":"build","headSha":"a","status":"completed","conclusion":"success","url":"u1","createdAt":"1970-01-01T00:00:01Z","updatedAt":"1970-01-01T00:00:03Z","startedAt":"1970-01-01T00:00:02Z","databaseId":2,"event":"push"}]`, want: []CompleteAttempt{{AttemptID: AttemptID{Run: 2, Started: 2000}, Workflow: "build", Event: "push", Conclusion: "success", Created: 1000, Updated: 3000}}, wantUntold: `[the run 0 of the workflow "build" does not tell its number, its event, its conclusion and its times]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseAttempts(tt.expected, tt.commits, []byte(tt.list))

			if !reflect.DeepEqual(got.Complete, tt.want) || fmt.Sprint(got.Untold) != tt.wantUntold {
				t.Errorf("got %+v, want %+v, %s", got, tt.want, tt.wantUntold)
			}
		})
	}
}
