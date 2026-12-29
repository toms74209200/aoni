package telemetry

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

const selectRecords = `SELECT json_group_array(json(record) ORDER BY happened_at_ms, after_check_run, entry) FROM (
	SELECT json_object('id', id, 'branch', branch, 'change', change, 'check_run', json_object(
		'started_at_ms', started_at_ms,
		'check_name', check_name,
		'transition', transition,
		'ended_by', ended_by,
		'code', code,
		'duration_ms', duration_ms
	)) AS record, started_at_ms AS happened_at_ms, rowid AS after_check_run, 0 AS entry FROM check_runs
	UNION ALL
	SELECT json_object('id', id, 'branch', branch, 'change', change, 'state_entry', json_object(
		'state', state,
		'seen_at_ms', seen_at_ms,
		'entered_at_ms', entered_at_ms
	)), seen_at_ms, after_check_run, rowid FROM state_entries
)`

func Read(commonDir string) change.LedgerRead {
	path := filepath.Join(commonDir, "aoni", "telemetry.db")
	_, err := os.Stat(path)
	return change.ParseTelemetryRead(err, func() (*sql.DB, error) {
		return sql.Open("sqlite3", (&url.URL{Scheme: "file", OmitHost: true, Path: path, RawQuery: "_busy_timeout=5000"}).String())
	}, func(db *sql.DB) ([]byte, error) {
		var records []byte
		db.SetMaxOpenConns(1)
		_, err := db.Exec("ATTACH ':memory:' AS none; " + fmt.Sprintf(createCheckRuns, "none") + "; " + fmt.Sprintf(createStateEntries, "none"))
		if err == nil {
			err = db.QueryRow(selectRecords).Scan(&records)
		}
		return records, errors.Join(err, db.Close())
	})
}
