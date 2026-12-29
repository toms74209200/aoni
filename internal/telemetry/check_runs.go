package telemetry

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"

	"github.com/toms74209200/aoni/internal/change"
)

const (
	createCheckRuns = `CREATE TABLE IF NOT EXISTS %s.check_runs (
	id TEXT NOT NULL PRIMARY KEY,
	branch TEXT NOT NULL,
	change TEXT NOT NULL,
	started_at_ms INTEGER NOT NULL,
	check_name TEXT NOT NULL,
	transition TEXT NOT NULL,
	ended_by TEXT NOT NULL CHECK (ended_by IN ('exit', 'signal')),
	code INTEGER NOT NULL,
	duration_ms INTEGER NOT NULL
) STRICT`

	insertCheckRun = `INSERT INTO check_runs (id, branch, change, started_at_ms, check_name, transition, ended_by, code, duration_ms)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	selectCheckRuns = `SELECT json_group_array(json_object(
	'id', id,
	'branch', branch,
	'change', change,
	'started_at_ms', started_at_ms,
	'check_name', check_name,
	'transition', transition,
	'ended_by', ended_by,
	'code', code,
	'duration_ms', duration_ms
) ORDER BY started_at_ms, rowid) FROM check_runs`
)

func RecordCheckRun(commonDir string, run change.CheckRun) error {
	var (
		endedBy change.EndedBy
		code    int
	)
	switch end := run.End.(type) {
	case change.ShellExited:
		endedBy, code = change.EndedByExit, end.Code
	case change.ShellKilled:
		endedBy, code = change.EndedBySignal, int(end.Signal)
	default:
		return fmt.Errorf("the end of the shell was not told: %v", end)
	}
	db, err := sql.Open("sqlite3", (&url.URL{Scheme: "file", OmitHost: true, Path: filepath.Join(commonDir, "aoni", "telemetry.db"), RawQuery: "_busy_timeout=5000&_journal_mode=DELETE&_synchronous=FULL"}).String())
	if err != nil {
		return err
	}
	_, err = db.Exec(fmt.Sprintf(createCheckRuns, "main")+"; "+insertCheckRun, rand.Text(), run.Change.Branch, run.Change.ID, run.Started.UnixMilli(), run.Check, string(run.Transition), string(endedBy), code, run.Took.Milliseconds())
	return errors.Join(err, db.Close())
}

func ReadCheckRuns(commonDir string) change.LedgerRead {
	path := filepath.Join(commonDir, "aoni", "telemetry.db")
	_, err := os.Stat(path)
	return change.ParseTelemetryRead(err, func() (*sql.DB, error) {
		return sql.Open("sqlite3", (&url.URL{Scheme: "file", OmitHost: true, Path: path, RawQuery: "_busy_timeout=5000"}).String())
	}, func(db *sql.DB) ([]byte, error) {
		var rows []byte
		db.SetMaxOpenConns(1)
		_, err := db.Exec("ATTACH ':memory:' AS none; " + fmt.Sprintf(createCheckRuns, "none"))
		if err == nil {
			err = db.QueryRow(selectCheckRuns).Scan(&rows)
		}
		return rows, errors.Join(err, db.Close())
	})
}
