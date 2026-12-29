package telemetry

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

const (
	createStateEntries = `CREATE TABLE IF NOT EXISTS %s.state_entries (
	id TEXT NOT NULL PRIMARY KEY,
	branch TEXT NOT NULL,
	change TEXT NOT NULL,
	state TEXT NOT NULL,
	seen_at_ms INTEGER NOT NULL,
	entered_at_ms INTEGER,
	after_check_run INTEGER NOT NULL
) STRICT`

	selectLastState = `SELECT (SELECT state FROM state_entries WHERE branch = ? AND change = ? ORDER BY rowid DESC LIMIT 1)`

	insertStateEntry = `INSERT INTO state_entries (id, branch, change, state, seen_at_ms, entered_at_ms, after_check_run)
VALUES (?, ?, ?, ?, ?, ?, (SELECT coalesce(max(rowid), 0) FROM check_runs))`
)

func RecordState(commonDir string, of change.ChangeName, sighting change.Sighting) error {
	dir := filepath.Join(commonDir, "aoni")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	db, err := sql.Open("sqlite3", (&url.URL{Scheme: "file", OmitHost: true, Path: filepath.Join(dir, "telemetry.db"), RawQuery: "_busy_timeout=5000&_journal_mode=DELETE&_synchronous=FULL&_txlock=immediate"}).String())
	if err != nil {
		return err
	}
	writing, err := db.Begin()
	if err != nil {
		return errors.Join(err, db.Close())
	}
	var last *string
	_, err = writing.Exec(fmt.Sprintf(createCheckRuns, "main") + "; " + fmt.Sprintf(createStateEntries, "main"))
	if err == nil {
		err = writing.QueryRow(selectLastState, of.Branch, of.ID).Scan(&last)
	}
	var entries []change.StateEntry
	if err == nil {
		entries, err = sighting.Entries(last)
	}
	for _, entry := range entries {
		_, insertErr := writing.Exec(insertStateEntry, rand.Text(), of.Branch, of.ID, entry.State, entry.Seen, entry.Entered)
		err = errors.Join(err, insertErr)
	}
	if err != nil {
		return errors.Join(err, writing.Rollback(), db.Close())
	}
	return errors.Join(writing.Commit(), db.Close())
}
