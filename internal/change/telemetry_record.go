package change

import (
	"encoding/json"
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

func (CheckRunRecord) telemetryRecord()   {}
func (StateEntryRecord) telemetryRecord() {}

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
			default:
				return nil, fmt.Errorf("the telemetry is broken: the record %q is neither a run of a check nor a change entering a state", row.ID)
			}
		}
		return records, nil
	case Unreadable:
		return nil, fmt.Errorf("cannot read the telemetry: %w", r.Err)
	}
	return nil, fmt.Errorf("the telemetry was not read: %v", read)
}
