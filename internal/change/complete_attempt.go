package change

import (
	"encoding/json"
	"fmt"
	"slices"
)

type RunID int64

type AttemptID struct {
	Run     RunID
	Started Instant
}

type CompleteAttempt struct {
	AttemptID
	Workflow   WorkflowName
	Event      string
	Conclusion string
	Created    Instant
	Updated    Instant
}

type WorkflowRun struct {
	Seen Instant
	CompleteAttempt
}

type AttemptsRead struct {
	Complete []CompleteAttempt
	Untold   []error
}

type AttemptsSeen struct {
	At       Instant
	Attempts []CompleteAttempt
}

type runFields struct {
	Workflow   WorkflowName
	Event      string
	Run        RunID
	Conclusion string
	Created    Instant
	Started    Instant
	Updated    Instant
}

func (a AttemptsSeen) Happenings(Course) []Happening {
	runs := make([]Happening, 0, len(a.Attempts))
	for _, attempt := range a.Attempts {
		runs = append(runs, WorkflowRun{Seen: a.At, CompleteAttempt: attempt})
	}
	return runs
}

func parseCompleteAttempt(run runFields) (CompleteAttempt, error) {
	if run.Workflow == "" || run.Event == "" || run.Run < 1 || run.Conclusion == "" || min(run.Created, run.Started, run.Updated) <= 0 {
		return CompleteAttempt{}, fmt.Errorf("the run %d of the workflow %q does not tell its number, its event, its conclusion and its times", run.Run, run.Workflow)
	}
	return CompleteAttempt{AttemptID: AttemptID{Run: run.Run, Started: run.Started}, Workflow: run.Workflow, Event: run.Event, Conclusion: run.Conclusion, Created: run.Created, Updated: run.Updated}, nil
}

func ParseAttempts(expected []WorkflowName, commits []CommitID, list []byte) AttemptsRead {
	var runs []struct {
		WorkflowName WorkflowName `json:"workflowName"`
		HeadSha      CommitID     `json:"headSha"`
		Status       string       `json:"status"`
		Conclusion   string       `json:"conclusion"`
		URL          string       `json:"url"`
		CreatedAt    Instant      `json:"createdAt"`
		UpdatedAt    Instant      `json:"updatedAt"`
		DatabaseID   RunID        `json:"databaseId"`
		StartedAt    Instant      `json:"startedAt"`
		Event        string       `json:"event"`
	}
	if err := json.Unmarshal(list, &runs); err != nil {
		return AttemptsRead{Untold: []error{fmt.Errorf("gh gave no list of the runs of the workflows %q: %w", expected, err)}}
	}
	read := AttemptsRead{}
	for _, run := range runs {
		if !slices.Contains(expected, run.WorkflowName) || !slices.Contains(commits, run.HeadSha) {
			continue
		}
		switch parseRunOutcome(run.Status, run.Conclusion, run.URL).(type) {
		case RunPending, RunAwaitingApproval:
		case RunPassed, RunFailed:
			attempt, err := parseCompleteAttempt(runFields{Workflow: run.WorkflowName, Event: run.Event, Run: run.DatabaseID, Conclusion: run.Conclusion, Created: run.CreatedAt, Started: run.StartedAt, Updated: run.UpdatedAt})
			if err != nil {
				read.Untold = append(read.Untold, err)
				continue
			}
			read.Complete = append(read.Complete, attempt)
		}
	}
	return read
}
