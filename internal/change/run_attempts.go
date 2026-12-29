package change

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

type RunID int64

type RunAttempt struct {
	Workflow   WorkflowName
	Event      string
	Run        RunID
	Conclusion string
	Created    Instant
	Started    Instant
	Updated    Instant
}

//sumtype:decl
type AttemptsRead interface {
	attemptsRead()
}

type NoAttempts struct{}

type Attempts struct {
	First RunAttempt
	Rest  []RunAttempt
}

type UntoldAttempts struct {
	Err error
}

type UnrecordedAttempts struct {
	Attempts Attempts
	Err      error
}

func (NoAttempts) attemptsRead()     {}
func (Attempts) attemptsRead()       {}
func (UntoldAttempts) attemptsRead() {}

func (u UnrecordedAttempts) Error() string {
	workflows := []WorkflowName{u.Attempts.First.Workflow}
	for _, attempt := range u.Attempts.Rest {
		if !slices.Contains(workflows, attempt.Workflow) {
			workflows = append(workflows, attempt.Workflow)
		}
	}
	return fmt.Sprintf("cannot record the runs of the workflows %q in the telemetry, which changes nothing else: %v", workflows, u.Err)
}

func ParseAttempts(expected []WorkflowName, commits []CommitID, list []byte) AttemptsRead {
	var runs []struct {
		WorkflowName WorkflowName `json:"workflowName"`
		HeadSha      CommitID     `json:"headSha"`
		Status       string       `json:"status"`
		Conclusion   string       `json:"conclusion"`
		URL          string       `json:"url"`
		CreatedAt    time.Time    `json:"createdAt"`
		UpdatedAt    time.Time    `json:"updatedAt"`
		DatabaseID   RunID        `json:"databaseId"`
		StartedAt    time.Time    `json:"startedAt"`
		Event        string       `json:"event"`
	}
	if err := json.Unmarshal(list, &runs); err != nil {
		return UntoldAttempts{Err: fmt.Errorf("cannot record the runs of the workflows %q in the telemetry, which changes nothing else: gh gave no list of runs: %w", expected, err)}
	}
	var attempts []RunAttempt
	for _, run := range runs {
		if !slices.Contains(expected, run.WorkflowName) || !slices.Contains(commits, run.HeadSha) {
			continue
		}
		switch parseRunOutcome(run.Status, run.Conclusion, run.URL).(type) {
		case RunPending, RunAwaitingApproval:
			continue
		case RunPassed, RunFailed:
		}
		if run.DatabaseID < 1 || run.Event == "" || run.Conclusion == "" || run.CreatedAt.IsZero() || run.StartedAt.IsZero() || run.UpdatedAt.IsZero() {
			return UntoldAttempts{Err: fmt.Errorf("cannot record the runs of the workflow %q in the telemetry, which changes nothing else: gh does not give the number, the event, the conclusion and the times of the run %q", run.WorkflowName, run.URL)}
		}
		attempts = append(attempts, RunAttempt{
			Workflow:   run.WorkflowName,
			Event:      run.Event,
			Run:        run.DatabaseID,
			Conclusion: run.Conclusion,
			Created:    Instant(run.CreatedAt.UnixMilli()),
			Started:    Instant(run.StartedAt.UnixMilli()),
			Updated:    Instant(run.UpdatedAt.UnixMilli()),
		})
	}
	if len(attempts) == 0 {
		return NoAttempts{}
	}
	return Attempts{First: attempts[0], Rest: attempts[1:]}
}
