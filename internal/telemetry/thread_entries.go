package telemetry

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

const (
	createThreadEntries = `CREATE TABLE IF NOT EXISTS %s.thread_entries (
	id TEXT NOT NULL PRIMARY KEY,
	branch TEXT NOT NULL,
	change TEXT NOT NULL,
	recorded_at_ms INTEGER NOT NULL,
	review INTEGER NOT NULL,
	thread INTEGER NOT NULL,
	entry TEXT NOT NULL,
	after_check_run INTEGER NOT NULL,
	after_state_entry INTEGER NOT NULL,
	after_token_usage INTEGER NOT NULL,
	after_review_act INTEGER NOT NULL
) STRICT`

	insertThreadEntry = `INSERT INTO thread_entries (id, branch, change, recorded_at_ms, review, thread, entry, after_check_run, after_state_entry, after_token_usage, after_review_act)
VALUES (?, ?, ?, ?, ?, ?, ?, (SELECT coalesce(max(rowid), 0) FROM check_runs), (SELECT coalesce(max(rowid), 0) FROM state_entries), (SELECT coalesce(max(rowid), 0) FROM token_usages), (SELECT coalesce(max(rowid), 0) FROM review_acts))`
)

func RecordThreadEntry(commonDir string, of change.ChangeName, trace change.ThreadTrace) error {
	entry, err := json.Marshal(trace.Entry.Fields())
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite3", (&url.URL{Scheme: "file", OmitHost: true, Path: filepath.Join(commonDir, "aoni", "telemetry.db"), RawQuery: "_busy_timeout=5000&_journal_mode=DELETE&_synchronous=FULL"}).String())
	if err != nil {
		return err
	}
	_, err = db.Exec(fmt.Sprintf(createCheckRuns, "main")+"; "+fmt.Sprintf(createStateEntries, "main")+"; "+fmt.Sprintf(createTokenUsages, "main")+"; "+fmt.Sprintf(createReviewActs, "main")+"; "+fmt.Sprintf(createThreadEntries, "main")+"; "+insertThreadEntry, rand.Text(), of.Branch, of.ID, trace.At, trace.Review, trace.Thread, string(entry))
	return errors.Join(err, db.Close())
}
