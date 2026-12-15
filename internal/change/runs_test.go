//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func Test_parseRunOutcome(t *testing.T) {
	tests := []struct {
		name       string
		status     string
		conclusion string
		url        string
		want       RunOutcome
	}{
		{name: "when parseRunOutcome with a run in progress then returns RunPending", status: "in_progress", conclusion: "", url: "https://github.com/octo/greeting/actions/runs/1", want: RunPending{}},
		{name: "when parseRunOutcome with a queued run then returns RunPending", status: "queued", conclusion: "", url: "https://github.com/octo/greeting/actions/runs/1", want: RunPending{}},
		{name: "when parseRunOutcome with a success then returns RunPassed", status: "completed", conclusion: "success", url: "https://github.com/octo/greeting/actions/runs/1", want: RunPassed{}},
		{name: "when parseRunOutcome with a neutral conclusion then returns RunPassed", status: "completed", conclusion: "neutral", url: "https://github.com/octo/greeting/actions/runs/1", want: RunPassed{}},
		{name: "when parseRunOutcome with a skipped run then returns RunPassed", status: "completed", conclusion: "skipped", url: "https://github.com/octo/greeting/actions/runs/1", want: RunPassed{}},
		{name: "when parseRunOutcome with a failure then returns RunFailed with its url", status: "completed", conclusion: "failure", url: "https://github.com/octo/greeting/actions/runs/1", want: RunFailed{URL: "https://github.com/octo/greeting/actions/runs/1"}},
		{name: "when parseRunOutcome with a cancelled run then returns RunFailed with its url", status: "completed", conclusion: "cancelled", url: "https://github.com/octo/greeting/actions/runs/1", want: RunFailed{URL: "https://github.com/octo/greeting/actions/runs/1"}},
		{name: "when parseRunOutcome with a run awaiting approval then returns RunAwaitingApproval", status: "completed", conclusion: "action_required", url: "https://github.com/octo/greeting/actions/runs/1", want: RunAwaitingApproval{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseRunOutcome(tt.status, tt.conclusion, tt.url)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseWorkflowRuns(t *testing.T) {
	tests := []struct {
		name     string
		expected []WorkflowName
		commits  []CommitID
		list     string
		want     func(Approval) State
		wantErr  string
	}{
		{name: "when ParseWorkflowRuns with no runs then returns the PR waiting", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[]`, want: func(approval Approval) State { return PR{Approval: approval, Action: Wait{}} }, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run then returns Failing with it", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: func(Approval) State {
			return Failing{Failures: []Failure{{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}}}
		}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a passed run then returns the PR waiting", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"success","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: func(approval Approval) State { return PR{Approval: approval, Action: Wait{}} }, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run of a workflow not expected then returns the PR waiting", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"release","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: func(approval Approval) State { return PR{Approval: approval, Action: Wait{}} }, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run on a commit outside the pull request then returns the PR waiting", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"89abcdef0123456789abcdef0123456789abcdef","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: func(approval Approval) State { return PR{Approval: approval, Action: Wait{}} }, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run before a running one then returns the PR waiting", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"in_progress","conclusion":"","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:22Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: func(approval Approval) State { return PR{Approval: approval, Action: Wait{}} }, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a running run before a failed one created later then returns Failing", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"in_progress","conclusion":"","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:21Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:22Z"}]`, want: func(Approval) State {
			return Failing{Failures: []Failure{{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}}}
		}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run before one awaiting approval then returns Failing with the failed run", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"action_required","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:22Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: func(Approval) State {
			return Failing{Failures: []Failure{{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}}}
		}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a running run listed before a failed one created at once then returns the PR waiting", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"in_progress","conclusion":"","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:21Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: func(approval Approval) State { return PR{Approval: approval, Action: Wait{}} }, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with failed runs then returns Failing with them in the order of the expected workflows", expected: []WorkflowName{"build", "lint"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"lint","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:22Z"},{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"timed_out","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: func(Approval) State {
			return Failing{Failures: []Failure{{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}, {Workflow: "lint", URL: "https://github.com/octo/greeting/actions/runs/2"}}}
		}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with a failed run while another runs then returns Failing with the failed run", expected: []WorkflowName{"build", "lint"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"0123456789abcdef0123456789abcdef01234567","status":"in_progress","conclusion":"","url":"https://github.com/octo/greeting/actions/runs/2","createdAt":"2023-11-14T22:13:22Z"},{"workflowName":"lint","headSha":"0123456789abcdef0123456789abcdef01234567","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: func(Approval) State {
			return Failing{Failures: []Failure{{Workflow: "lint", URL: "https://github.com/octo/greeting/actions/runs/1"}}}
		}, wantErr: `<nil>`},
		{name: "when ParseWorkflowRuns with output that is no JSON then returns an error", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `HTTP 502`, want: func(Approval) State { return nil }, wantErr: `gh gave no list of runs: invalid character 'H' looking for beginning of value`},
		{name: "when ParseWorkflowRuns with a run on a commit that is not an object id then returns an error", expected: []WorkflowName{"build"}, commits: []CommitID{"0123456789abcdef0123456789abcdef01234567"}, list: `[{"workflowName":"build","headSha":"HEAD","status":"completed","conclusion":"failure","url":"https://github.com/octo/greeting/actions/runs/1","createdAt":"2023-11-14T22:13:21Z"}]`, want: func(Approval) State { return nil }, wantErr: `gh gave no commit of a run: "HEAD" is not a hex object id of 40 or 64 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(approval Approval) bool {
				got, err := ParseWorkflowRuns(approval, tt.expected, tt.commits, []byte(tt.list))

				return reflect.DeepEqual(got, tt.want(approval)) && fmt.Sprint(err) == tt.wantErr
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
