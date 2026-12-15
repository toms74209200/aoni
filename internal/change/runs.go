package change

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

//sumtype:decl
type RunOutcome interface {
	runOutcome()
}

type RunPending struct{}

type RunPassed struct{}

type RunFailed struct {
	URL string
}

type RunAwaitingApproval struct{}

//sumtype:decl
type countedOutcome interface {
	RunOutcome
	counted()
}

type Failure struct {
	Workflow WorkflowName `json:"workflow"`
	URL      string       `json:"url"`
}

func (RunPending) runOutcome()          {}
func (RunPassed) runOutcome()           {}
func (RunFailed) runOutcome()           {}
func (RunAwaitingApproval) runOutcome() {}

func (RunPending) counted() {}
func (RunPassed) counted()  {}
func (RunFailed) counted()  {}

func ParseRunOutcome(status string, conclusion string, url string) RunOutcome {
	switch {
	case conclusion == "action_required":
		return RunAwaitingApproval{}
	case status != "completed":
		return RunPending{}
	case slices.Contains([]string{"success", "neutral", "skipped"}, conclusion):
		return RunPassed{}
	}
	return RunFailed{URL: url}
}

func ParseWorkflowRuns(approval Approval, expected []WorkflowName, commits []CommitID, list []byte) (State, error) {
	var runs []struct {
		WorkflowName string    `json:"workflowName"`
		HeadSha      string    `json:"headSha"`
		Status       string    `json:"status"`
		Conclusion   string    `json:"conclusion"`
		URL          string    `json:"url"`
		CreatedAt    time.Time `json:"createdAt"`
	}
	if err := json.Unmarshal(list, &runs); err != nil {
		return nil, fmt.Errorf("gh gave no list of runs: %w", err)
	}
	type latestRun struct {
		created time.Time
		outcome countedOutcome
	}
	latest := map[WorkflowName]latestRun{}
	for _, run := range runs {
		commit, err := ParseCommitID(run.HeadSha)
		if err != nil {
			return nil, fmt.Errorf("gh gave no commit of a run: %w", err)
		}
		outcome, counts := ParseRunOutcome(run.Status, run.Conclusion, run.URL).(countedOutcome)
		if !counts {
			continue
		}
		last, seen := latest[WorkflowName(run.WorkflowName)]
		if slices.Contains(commits, commit) && (!seen || run.CreatedAt.After(last.created)) {
			latest[WorkflowName(run.WorkflowName)] = latestRun{created: run.CreatedAt, outcome: outcome}
		}
	}
	failures := []Failure{}
	for _, name := range expected {
		counted, seen := latest[name]
		if !seen {
			continue
		}
		switch o := counted.outcome.(type) {
		case RunFailed:
			failures = append(failures, Failure{Workflow: name, URL: o.URL})
		case RunPending, RunPassed:
		}
	}
	if len(failures) > 0 {
		return Failing{Failures: failures}, nil
	}
	return PR{Approval: approval, Action: Wait{}}, nil
}
