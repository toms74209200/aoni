package change

import (
	"encoding/json"
	"errors"
	"fmt"
	"syscall"
)

//sumtype:decl
type TelemetryRecord interface {
	telemetryRecord()
}

type CheckRunRecord struct {
	ID         string     `json:"id"`
	Type       string     `json:"type"`
	Change     ChangeName `json:"change"`
	StartedAt  Instant    `json:"started-at"`
	Check      string     `json:"check"`
	Transition Transition `json:"transition"`
	Outcome    ShellEnd   `json:"outcome"`
	DurationMS int64      `json:"duration-ms"`
}

type StateEntryRecord struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	Change    ChangeName `json:"change"`
	State     string     `json:"state"`
	SeenAt    Instant    `json:"seen-at"`
	EnteredAt *Instant   `json:"entered-at,omitempty"`
}

type TokenUsageRecord struct {
	ID     string     `json:"id"`
	Type   string     `json:"type"`
	Change ChangeName `json:"change"`
	SeenAt Instant    `json:"seen-at"`
	State  *string    `json:"state,omitempty"`
	Model  *string    `json:"model,omitempty"`
	UsedBy UsedBy     `json:"used-by"`
	Tokens Tokens     `json:"tokens"`
	Parts  Parts      `json:"parts,omitzero"`
}

type AgentReviewRecord struct {
	ID         string           `json:"id"`
	Type       string           `json:"type"`
	Change     ChangeName       `json:"change"`
	RecordedAt Instant          `json:"recorded-at"`
	Review     ReviewIndex      `json:"review"`
	Policies   *[]PolicyID      `json:"policies,omitempty"`
	Findings   []FindingOutline `json:"findings"`
}

type FindingSettlementRecord struct {
	ID         string      `json:"id"`
	Type       string      `json:"type"`
	Change     ChangeName  `json:"change"`
	RecordedAt Instant     `json:"recorded-at"`
	Review     ReviewIndex `json:"review"`
	Finding    FindingID   `json:"finding"`
	Resolution Settlement  `json:"resolution"`
}

type FindingDisputeRecord struct {
	ID         string      `json:"id"`
	Type       string      `json:"type"`
	Change     ChangeName  `json:"change"`
	RecordedAt Instant     `json:"recorded-at"`
	Review     ReviewIndex `json:"review"`
	Finding    FindingID   `json:"finding"`
}

type ThreadEntryRecord struct {
	ID         string      `json:"id"`
	Type       string      `json:"type"`
	Change     ChangeName  `json:"change"`
	RecordedAt Instant     `json:"recorded-at"`
	Review     ReviewIndex `json:"review"`
	Thread     ThreadID    `json:"thread"`
	EntryFields
}

type WorkflowRunRecord struct {
	ID         string       `json:"id"`
	Type       string       `json:"type"`
	Change     ChangeName   `json:"change"`
	SeenAt     Instant      `json:"seen-at"`
	Workflow   WorkflowName `json:"workflow"`
	Event      string       `json:"event"`
	Run        RunID        `json:"run"`
	Conclusion string       `json:"conclusion"`
	CreatedAt  Instant      `json:"created-at"`
	StartedAt  Instant      `json:"started-at"`
	UpdatedAt  Instant      `json:"updated-at"`
}

func (CheckRunRecord) telemetryRecord()          {}
func (StateEntryRecord) telemetryRecord()        {}
func (TokenUsageRecord) telemetryRecord()        {}
func (AgentReviewRecord) telemetryRecord()       {}
func (FindingSettlementRecord) telemetryRecord() {}
func (FindingDisputeRecord) telemetryRecord()    {}
func (ThreadEntryRecord) telemetryRecord()       {}
func (WorkflowRunRecord) telemetryRecord()       {}

func ParseTelemetryRecords(read LedgerRead) ([]TelemetryRecord, error) {
	switch r := read.(type) {
	case Absent:
		return nil, nil
	case Present:
		var rows []struct {
			ID       string `json:"id"`
			Branch   string `json:"branch"`
			Change   string `json:"change"`
			CheckRun *struct {
				StartedAt  Instant    `json:"started_at_ms"`
				Check      string     `json:"check_name"`
				Transition Transition `json:"transition"`
				EndedBy    EndedBy    `json:"ended_by"`
				Code       int        `json:"code"`
				DurationMS int64      `json:"duration_ms"`
			} `json:"check_run"`
			StateEntry *struct {
				State     string   `json:"state"`
				SeenAt    Instant  `json:"seen_at_ms"`
				EnteredAt *Instant `json:"entered_at_ms"`
			} `json:"state_entry"`
			TokenUsage *struct {
				SeenAt Instant `json:"seen_at_ms"`
				State  *string `json:"state"`
				Model  *string `json:"model"`
				UsedBy UsedBy  `json:"used_by"`
				Tokens Tokens  `json:"tokens"`
				Parts  Parts   `json:"parts"`
			} `json:"token_usage"`
			AgentReview *struct {
				RecordedAt Instant            `json:"recorded_at_ms"`
				Review     int                `json:"review"`
				Policies   *[]string          `json:"policies"`
				Findings   *[]json.RawMessage `json:"findings"`
			} `json:"agent_review"`
			FindingSettlement *struct {
				RecordedAt Instant `json:"recorded_at_ms"`
				Review     int     `json:"review"`
				Finding    int     `json:"finding"`
				Resolution string  `json:"resolution"`
			} `json:"finding_settlement"`
			FindingDispute *struct {
				RecordedAt Instant `json:"recorded_at_ms"`
				Review     int     `json:"review"`
				Finding    int     `json:"finding"`
			} `json:"finding_dispute"`
			ThreadEntry *struct {
				RecordedAt Instant         `json:"recorded_at_ms"`
				Review     int             `json:"review"`
				Thread     int             `json:"thread"`
				Entry      json.RawMessage `json:"entry"`
			} `json:"thread_entry"`
			WorkflowRun *struct {
				SeenAt     Instant      `json:"seen_at_ms"`
				Workflow   WorkflowName `json:"workflow"`
				Event      string       `json:"event"`
				Run        RunID        `json:"run"`
				Conclusion string       `json:"conclusion"`
				CreatedAt  Instant      `json:"created_at_ms"`
				StartedAt  Instant      `json:"started_at_ms"`
				UpdatedAt  Instant      `json:"updated_at_ms"`
			} `json:"workflow_run"`
		}
		if err := json.Unmarshal(r.Content, &rows); err != nil {
			return nil, fmt.Errorf("the telemetry is broken: its records are not a list of rows: %w", err)
		}
		records := make([]TelemetryRecord, 0, len(rows))
		for _, row := range rows {
			of := ChangeName{Branch: row.Branch, ID: row.Change}
			switch {
			case row.CheckRun != nil:
				run := row.CheckRun
				var end ShellEnd
				switch run.EndedBy {
				case EndedByExit:
					end = ShellExited{Code: run.Code}
				case EndedBySignal:
					end = ShellKilled{Signal: syscall.Signal(run.Code)}
				default:
					return nil, fmt.Errorf("the telemetry is broken: the run %q of the check %q ended by %q, neither an exit nor a signal", row.ID, run.Check, run.EndedBy)
				}
				records = append(records, CheckRunRecord{ID: row.ID, Type: "check-run", Change: of, StartedAt: run.StartedAt, Check: run.Check, Transition: run.Transition, Outcome: end, DurationMS: run.DurationMS})
			case row.StateEntry != nil:
				records = append(records, StateEntryRecord{ID: row.ID, Type: "state-entry", Change: of, State: row.StateEntry.State, SeenAt: row.StateEntry.SeenAt, EnteredAt: row.StateEntry.EnteredAt})
			case row.TokenUsage != nil:
				usage := row.TokenUsage
				switch usage.UsedBy {
				case UsedByAgent, UsedBySubagent:
				default:
					return nil, fmt.Errorf("the telemetry is broken: the tokens %q were used by %q, neither the agent nor a subagent", row.ID, usage.UsedBy)
				}
				records = append(records, TokenUsageRecord{ID: row.ID, Type: "token-usage", Change: of, SeenAt: usage.SeenAt, State: usage.State, Model: usage.Model, UsedBy: usage.UsedBy, Tokens: usage.Tokens, Parts: usage.Parts})
			case row.AgentReview != nil:
				reviewed := row.AgentReview
				review, err := parseReviewIndex(reviewed.Review)
				if err != nil {
					return nil, fmt.Errorf("the telemetry is broken: the review %q: %w", row.ID, err)
				}
				if reviewed.Findings == nil {
					return nil, fmt.Errorf("the telemetry is broken: the review %q does not tell its findings", row.ID)
				}
				var policies *[]PolicyID
				if reviewed.Policies != nil {
					marked := make([]PolicyID, 0, len(*reviewed.Policies))
					for _, name := range *reviewed.Policies {
						policy, err := parsePolicyID(name)
						if err != nil {
							return nil, fmt.Errorf("the telemetry is broken: the review %q: %q is no policy: %w", row.ID, name, err)
						}
						marked = append(marked, policy)
					}
					policies = &marked
				}
				findings := make([]FindingOutline, 0, len(*reviewed.Findings))
				for _, finding := range *reviewed.Findings {
					outline, err := ParseFindingOutline(finding)
					if err != nil {
						return nil, fmt.Errorf("the telemetry is broken: the review %q: %w", row.ID, err)
					}
					findings = append(findings, outline)
				}
				records = append(records, AgentReviewRecord{ID: row.ID, Type: "agent-review", Change: of, RecordedAt: reviewed.RecordedAt, Review: review, Policies: policies, Findings: findings})
			case row.FindingSettlement != nil:
				settled := row.FindingSettlement
				review, reviewErr := parseReviewIndex(settled.Review)
				finding, findingErr := parseFindingID(settled.Finding)
				settlement, settlementErr := parseSettlement(settled.Resolution)
				if err := errors.Join(reviewErr, findingErr, settlementErr); err != nil {
					return nil, fmt.Errorf("the telemetry is broken: the settlement %q: %w", row.ID, err)
				}
				records = append(records, FindingSettlementRecord{ID: row.ID, Type: "finding-settlement", Change: of, RecordedAt: settled.RecordedAt, Review: review, Finding: finding, Resolution: settlement})
			case row.FindingDispute != nil:
				disputed := row.FindingDispute
				review, reviewErr := parseReviewIndex(disputed.Review)
				finding, findingErr := parseFindingID(disputed.Finding)
				if err := errors.Join(reviewErr, findingErr); err != nil {
					return nil, fmt.Errorf("the telemetry is broken: the dispute %q: %w", row.ID, err)
				}
				records = append(records, FindingDisputeRecord{ID: row.ID, Type: "finding-dispute", Change: of, RecordedAt: disputed.RecordedAt, Review: review, Finding: finding})
			case row.ThreadEntry != nil:
				said := row.ThreadEntry
				review, reviewErr := parseReviewIndex(said.Review)
				thread, threadErr := parseThreadID(said.Thread)
				entry, entryErr := ParseEntryOutline(said.Entry)
				if err := errors.Join(reviewErr, threadErr, entryErr); err != nil {
					return nil, fmt.Errorf("the telemetry is broken: the entry %q of a thread: %w", row.ID, err)
				}
				records = append(records, ThreadEntryRecord{ID: row.ID, Type: "thread-entry", Change: of, RecordedAt: said.RecordedAt, Review: review, Thread: thread, EntryFields: entry.Fields()})
			case row.WorkflowRun != nil:
				run := row.WorkflowRun
				records = append(records, WorkflowRunRecord{ID: row.ID, Type: "workflow-run", Change: of, SeenAt: run.SeenAt, Workflow: run.Workflow, Event: run.Event, Run: run.Run, Conclusion: run.Conclusion, CreatedAt: run.CreatedAt, StartedAt: run.StartedAt, UpdatedAt: run.UpdatedAt})
			default:
				return nil, fmt.Errorf("the telemetry is broken: the record %q is of no kind aoni records", row.ID)
			}
		}
		return records, nil
	case Unreadable:
		return nil, fmt.Errorf("cannot read the telemetry: %w", r.Err)
	}
	return nil, fmt.Errorf("the telemetry was not read: %v", read)
}

func parseReviewIndex(index int) (ReviewIndex, error) {
	if index < 0 {
		return 0, fmt.Errorf("the index %d is of no review: the reviews of a change count from 0", index)
	}
	return ReviewIndex(index), nil
}
