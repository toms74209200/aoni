package telemetry

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

const (
	createWorkflowRuns = `CREATE TABLE IF NOT EXISTS %s.workflow_runs (
	id TEXT NOT NULL PRIMARY KEY,
	branch TEXT NOT NULL,
	change TEXT NOT NULL,
	seen_at_ms INTEGER NOT NULL,
	workflow TEXT NOT NULL,
	event TEXT NOT NULL,
	run INTEGER NOT NULL,
	conclusion TEXT NOT NULL,
	created_at_ms INTEGER NOT NULL,
	started_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL,
	after_check_run INTEGER NOT NULL,
	after_state_entry INTEGER NOT NULL,
	after_token_usage INTEGER NOT NULL,
	after_review_act INTEGER NOT NULL,
	after_thread_entry INTEGER NOT NULL,
	UNIQUE (run, started_at_ms)
) STRICT`

	insertWorkflowRuns = `INSERT INTO workflow_runs (id, branch, change, seen_at_ms, workflow, event, run, conclusion, created_at_ms, started_at_ms, updated_at_ms, after_check_run, after_state_entry, after_token_usage, after_review_act, after_thread_entry)
SELECT hex(randomblob(16)), ?, ?, ?, value ->> 'Workflow', value ->> 'Event', value ->> 'Run', value ->> 'Conclusion', CAST(round(unixepoch(value ->> 'Created', 'subsec') * 1000) AS INTEGER), CAST(round(unixepoch(value ->> 'Started', 'subsec') * 1000) AS INTEGER), CAST(round(unixepoch(value ->> 'Updated', 'subsec') * 1000) AS INTEGER), (SELECT coalesce(max(rowid), 0) FROM check_runs), (SELECT coalesce(max(rowid), 0) FROM state_entries), (SELECT coalesce(max(rowid), 0) FROM token_usages), (SELECT coalesce(max(rowid), 0) FROM review_acts), (SELECT coalesce(max(rowid), 0) FROM thread_entries)
FROM json_each(?) WHERE true ORDER BY key
ON CONFLICT (run, started_at_ms) DO NOTHING`
)

func RecordWorkflowRuns(commonDir string, of change.ChangeName, seen change.Instant, attempts change.Attempts) error {
	read, err := json.Marshal(append([]change.RunAttempt{attempts.First}, attempts.Rest...))
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite3", (&url.URL{Scheme: "file", OmitHost: true, Path: filepath.Join(commonDir, "aoni", "telemetry.db"), RawQuery: "_busy_timeout=5000&_journal_mode=DELETE&_synchronous=FULL"}).String())
	if err != nil {
		return err
	}
	_, err = db.Exec(fmt.Sprintf(createCheckRuns, "main")+"; "+fmt.Sprintf(createStateEntries, "main")+"; "+fmt.Sprintf(createTokenUsages, "main")+"; "+fmt.Sprintf(createReviewActs, "main")+"; "+fmt.Sprintf(createThreadEntries, "main")+"; "+fmt.Sprintf(createWorkflowRuns, "main")+"; "+insertWorkflowRuns, of.Branch, of.ID, seen, string(read))
	return errors.Join(err, db.Close())
}
