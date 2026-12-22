//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
	"time"
)

func Test_parseRunOutcome(t *testing.T) {
	tests := []struct {
		name       string
		status     string
		conclusion string
		want       func(url string) RunOutcome
	}{
		{name: "when parseRunOutcome with a run in progress then returns RunPending", status: "in_progress", conclusion: "", want: func(string) RunOutcome { return RunPending{} }},
		{name: "when parseRunOutcome with a queued run then returns RunPending", status: "queued", conclusion: "", want: func(string) RunOutcome { return RunPending{} }},
		{name: "when parseRunOutcome with a success then returns RunPassed", status: "completed", conclusion: "success", want: func(string) RunOutcome { return RunPassed{} }},
		{name: "when parseRunOutcome with a neutral conclusion then returns RunPassed", status: "completed", conclusion: "neutral", want: func(string) RunOutcome { return RunPassed{} }},
		{name: "when parseRunOutcome with a skipped run then returns RunPassed", status: "completed", conclusion: "skipped", want: func(string) RunOutcome { return RunPassed{} }},
		{name: "when parseRunOutcome with a failure then returns RunFailed with its url", status: "completed", conclusion: "failure", want: func(url string) RunOutcome { return RunFailed{URL: url} }},
		{name: "when parseRunOutcome with a cancelled run then returns RunFailed with its url", status: "completed", conclusion: "cancelled", want: func(url string) RunOutcome { return RunFailed{URL: url} }},
		{name: "when parseRunOutcome with a run awaiting approval then returns RunAwaitingApproval", status: "completed", conclusion: "action_required", want: func(string) RunOutcome { return RunAwaitingApproval{} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(url string) bool {
				got := parseRunOutcome(tt.status, tt.conclusion, url)

				return reflect.DeepEqual(got, tt.want(url))
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseWorkflowRuns(t *testing.T) {
	tests := []struct {
		name     string
		expected []WorkflowName
		before   []CommitID
		onward   HeadOnward
		list     string
		want     Checks
		wantErr  string
	}{
		{name: "when ParseWorkflowRuns with no runs then returns ChecksPending", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[]`, want: ChecksPending{First: "build", Rest: []WorkflowName{}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with two expected workflows not run then returns ChecksPending naming both in order", expected: []WorkflowName{"build", "test"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[]`, want: ChecksPending{First: "build", Rest: []WorkflowName{"test"}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run then returns ChecksFailed with it", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: ChecksFailed{First: Failure{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}, Rest: []Failure{}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a passed run then returns ChecksPassed with the time of CI from its creation to its last update", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z","updatedAt":"2023-11-14T22:16:20Z"}]`, want: ChecksPassed{CI: new(Waited(179 * time.Second))}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with runs on the head and on an earlier commit then returns the time of CI from the earliest creation to the latest update on the head", expected: []WorkflowName{"build"}, before: []CommitID{"89abcdef0123456789abcdef0123456789abcdef"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"89abcdef0123456789abcdef0123456789abcdef","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:00:00Z","updatedAt":"2023-11-14T23:00:00Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:10:00Z","updatedAt":"2023-11-14T22:20:00Z"},{"workflowName":"lint","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/3","createdAt":"2023-11-14T22:15:00Z","updatedAt":"2023-11-14T22:34:30Z"}]`, want: ChecksPassed{CI: new(Waited(24*time.Minute + 30*time.Second))}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with runs on the head and on two commits after it then returns the time of CI from the earliest creation to the latest update on the three", expected: []WorkflowName{"build"}, before: []CommitID{"89abcdef0123456789abcdef0123456789abcdef"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567", After: []CommitID{"fedcba9876543210fedcba9876543210fedcba98", "76543210fedcba9876543210fedcba9876543210"}}, list: `[{"workflowName":"build","headSha":"89abcdef0123456789abcdef0123456789abcdef","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:00:00Z","updatedAt":"2023-11-14T22:59:00Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:20:00Z","updatedAt":"2023-11-14T22:25:00Z"},{"workflowName":"build","headSha":"fedcba9876543210fedcba9876543210fedcba98","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/3","createdAt":"2023-11-14T22:10:00Z","updatedAt":"2023-11-14T22:15:00Z"},{"workflowName":"build","headSha":"76543210fedcba9876543210fedcba9876543210","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/4","createdAt":"2023-11-14T22:22:00Z","updatedAt":"2023-11-14T22:34:00Z"}]`, want: ChecksPassed{CI: new(Waited(24 * time.Minute))}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a run on the head and none on the commits after it then returns the time of CI of the head", expected: []WorkflowName{"build"}, before: []CommitID{"89abcdef0123456789abcdef0123456789abcdef"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567", After: []CommitID{"fedcba9876543210fedcba9876543210fedcba98", "76543210fedcba9876543210fedcba9876543210"}}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:10:00Z","updatedAt":"2023-11-14T22:20:00Z"}]`, want: ChecksPassed{CI: new(Waited(10 * time.Minute))}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a passed run on the head before a failed one on a commit after it then returns ChecksFailed", expected: []WorkflowName{"build"}, before: []CommitID{"89abcdef0123456789abcdef0123456789abcdef"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567", After: []CommitID{"fedcba9876543210fedcba9876543210fedcba98", "76543210fedcba9876543210fedcba9876543210"}}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:10:00Z","updatedAt":"2023-11-14T22:20:00Z"},{"workflowName":"build","headSha":"fedcba9876543210fedcba9876543210fedcba98","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:21:00Z","updatedAt":"2023-11-14T22:25:00Z"}]`, want: ChecksFailed{First: Failure{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/2"}, Rest: []Failure{}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a passed run only on a commit before the head then returns ChecksPassed with no time of CI", expected: []WorkflowName{"build"}, before: []CommitID{"89abcdef0123456789abcdef0123456789abcdef"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567", After: []CommitID{"fedcba9876543210fedcba9876543210fedcba98", "76543210fedcba9876543210fedcba9876543210"}}, list: `[{"workflowName":"build","headSha":"89abcdef0123456789abcdef0123456789abcdef","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:10:00Z","updatedAt":"2023-11-14T22:20:00Z"}]`, want: ChecksPassed{}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with no expected workflow and no run on the head then returns ChecksPassed with no time of CI", expected: []WorkflowName{}, before: []CommitID{"89abcdef0123456789abcdef0123456789abcdef"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"89abcdef0123456789abcdef0123456789abcdef","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:00:00Z","updatedAt":"2023-11-14T23:00:00Z"}]`, want: ChecksPassed{}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run of a workflow not expected then returns ChecksPending", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"release","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: ChecksPending{First: "build", Rest: []WorkflowName{}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run on a commit outside the pull request then returns ChecksPending", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"89abcdef0123456789abcdef0123456789abcdef","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: ChecksPending{First: "build", Rest: []WorkflowName{}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run before a running one then returns ChecksPending", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"in_progress","conclusion":"","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:22Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: ChecksPending{First: "build", Rest: []WorkflowName{}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a running run before a failed one created later then returns ChecksFailed", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"in_progress","conclusion":"","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:21Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:22Z"}]`, want: ChecksFailed{First: Failure{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}, Rest: []Failure{}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run before one awaiting approval then returns ChecksFailed with the failed run", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"action_required","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:22Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: ChecksFailed{First: Failure{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}, Rest: []Failure{}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a running run listed before a failed one created at once then returns ChecksPending", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"in_progress","conclusion":"","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:21Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: ChecksPending{First: "build", Rest: []WorkflowName{}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with failed runs then returns ChecksFailed with them in the order of the expected workflows", expected: []WorkflowName{"build", "lint"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"lint","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:22Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"timed_out","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: ChecksFailed{First: Failure{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}, Rest: []Failure{{Workflow: "lint", URL: "https://github.com/octo/greeting/actions/runs/2"}}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run while another runs then returns ChecksFailed with the failed run", expected: []WorkflowName{"build", "lint"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"in_progress","conclusion":"","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:22Z"},{"workflowName":"lint","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: ChecksFailed{First: Failure{Workflow: "lint", URL: "https://github.com/octo/greeting/actions/runs/1"}, Rest: []Failure{}}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with output that is no JSON then returns an error", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `HTTP 502`, want: nil, wantErr: `gh gave no list of runs: invalid character 'H' looking for beginning of value`},
		{name: "when ParseWorkflowRuns with a run on a commit that is not an object id then returns an error", expected: []WorkflowName{"build"}, onward: HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"HEAD","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: nil, wantErr: `gh gave no commit of a run: "HEAD" is not a hex object id of 40 or 64 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseWorkflowRuns(tt.expected, tt.before, tt.onward, []byte(tt.list))

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
