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

//sumtype:decl
type Checks interface {
	checks()
}

type ChecksFailed struct {
	First Failure
	Rest  []Failure
}

type ChecksPending struct {
	First WorkflowName
	Rest  []WorkflowName
}

type ChecksPassed struct {
	CI *Waited
}

type Failure struct {
	Workflow WorkflowName `json:"workflow"`
	URL      string       `json:"url"`
}

func (RunPending) runOutcome()          {}
func (RunPassed) runOutcome()           {}
func (RunFailed) runOutcome()           {}
func (RunAwaitingApproval) runOutcome() {}

func (ChecksFailed) checks()  {}
func (ChecksPending) checks() {}
func (ChecksPassed) checks()  {}

func (RunPending) counted() {}
func (RunPassed) counted()  {}
func (RunFailed) counted()  {}

func parseRunOutcome(status string, conclusion string, url string) RunOutcome {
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

func ParseWorkflowRuns(expected []WorkflowName, commits []CommitID, head CommitID, list []byte) (Checks, error) {
	var runs []struct {
		WorkflowName string    `json:"workflowName"`
		HeadSha      string    `json:"headSha"`
		Status       string    `json:"status"`
		Conclusion   string    `json:"conclusion"`
		URL          string    `json:"url"`
		CreatedAt    time.Time `json:"createdAt"`
		UpdatedAt    time.Time `json:"updatedAt"`
	}
	if err := json.Unmarshal(list, &runs); err != nil {
		return nil, fmt.Errorf("gh gave no list of runs: %w", err)
	}
	type latestRun struct {
		created time.Time
		outcome countedOutcome
	}
	latest := map[WorkflowName]latestRun{}
	var ci *Waited
	var started, ended time.Time
	for _, run := range runs {
		commit, err := ParseCommitID(run.HeadSha)
		if err != nil {
			return nil, fmt.Errorf("gh gave no commit of a run: %w", err)
		}
		if commit == head {
			if ci == nil || run.CreatedAt.Before(started) {
				started = run.CreatedAt
			}
			if ci == nil || run.UpdatedAt.After(ended) {
				ended = run.UpdatedAt
			}
			waited := Waited(max(ended.Sub(started), 0))
			ci = &waited
		}
		outcome, counts := parseRunOutcome(run.Status, run.Conclusion, run.URL).(countedOutcome)
		if !counts {
			continue
		}
		last, seen := latest[WorkflowName(run.WorkflowName)]
		if slices.Contains(commits, commit) && (!seen || run.CreatedAt.After(last.created)) {
			latest[WorkflowName(run.WorkflowName)] = latestRun{created: run.CreatedAt, outcome: outcome}
		}
	}
	failures := []Failure{}
	pending := []WorkflowName{}
	for _, name := range expected {
		counted, seen := latest[name]
		if !seen {
			pending = append(pending, name)
			continue
		}
		switch o := counted.outcome.(type) {
		case RunFailed:
			failures = append(failures, Failure{Workflow: name, URL: o.URL})
		case RunPending:
			pending = append(pending, name)
		case RunPassed:
		}
	}
	switch {
	case len(failures) > 0:
		return ChecksFailed{First: failures[0], Rest: failures[1:]}, nil
	case len(pending) > 0:
		return ChecksPending{First: pending[0], Rest: pending[1:]}, nil
	}
	return ChecksPassed{CI: ci}, nil
}
