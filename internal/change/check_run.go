package change

import (
	"encoding/json"
	"fmt"
	"syscall"
	"time"
)

type ChangeName struct {
	Branch string `json:"branch"`
	ID     string `json:"id"`
}

type EndedBy string

const (
	EndedByExit   EndedBy = "exit"
	EndedBySignal EndedBy = "signal"
)

type CheckRun struct {
	Change     ChangeName
	Started    time.Time
	Check      string
	Transition Transition
	End        ShellEnd
	Took       time.Duration
}

type CheckRunRecord struct {
	ID         string     `json:"id"`
	Type       string     `json:"type"`
	Change     ChangeName `json:"change"`
	StartedAt  string     `json:"started-at"`
	Check      string     `json:"check"`
	Transition Transition `json:"transition"`
	Outcome    ShellEnd   `json:"outcome"`
	DurationMS int64      `json:"duration-ms"`
}

func ParseCheckRun(of ChangeName, check string, transition Transition, exited Exited) CheckRun {
	return CheckRun{Change: of, Started: exited.Started, Check: check, Transition: transition, End: exited.end, Took: exited.Took}
}

func ParseCheckRuns(read LedgerRead) ([]CheckRunRecord, error) {
	switch r := read.(type) {
	case Absent:
		return nil, nil
	case Present:
		var rows []struct {
			ID          string     `json:"id"`
			Branch      string     `json:"branch"`
			Change      string     `json:"change"`
			StartedAtMS int64      `json:"started_at_ms"`
			Check       string     `json:"check_name"`
			Transition  Transition `json:"transition"`
			EndedBy     EndedBy    `json:"ended_by"`
			Code        int        `json:"code"`
			DurationMS  int64      `json:"duration_ms"`
		}
		if err := json.Unmarshal(r.Content, &rows); err != nil {
			return nil, fmt.Errorf("the telemetry is broken: the runs of the checks are not a list of rows: %w", err)
		}
		records := make([]CheckRunRecord, 0, len(rows))
		for _, row := range rows {
			var end ShellEnd
			switch row.EndedBy {
			case EndedByExit:
				end = ShellExited{Code: row.Code}
			case EndedBySignal:
				end = ShellKilled{Signal: syscall.Signal(row.Code)}
			default:
				return nil, fmt.Errorf("the telemetry is broken: the run %q of the check %q ended by %q, neither an exit nor a signal", row.ID, row.Check, row.EndedBy)
			}
			records = append(records, CheckRunRecord{
				ID:         row.ID,
				Type:       "check-run",
				Change:     ChangeName{Branch: row.Branch, ID: row.Change},
				StartedAt:  time.UnixMilli(row.StartedAtMS).UTC().Format("2006-01-02T15:04:05.000Z"),
				Check:      row.Check,
				Transition: row.Transition,
				Outcome:    end,
				DurationMS: row.DurationMS,
			})
		}
		return records, nil
	case Unreadable:
		return nil, fmt.Errorf("cannot read the telemetry: %w", r.Err)
	}
	return nil, fmt.Errorf("the telemetry was not read: %v", read)
}
