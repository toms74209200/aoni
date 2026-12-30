package telemetry

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"

	"github.com/toms74209200/aoni/internal/change"
)

const (
	eventColumns = `(
	place INTEGER PRIMARY KEY,
	id TEXT NOT NULL,
	branch TEXT NOT NULL,
	change BLOB NOT NULL,
	kind TEXT NOT NULL,
	body TEXT NOT NULL
) STRICT`
	createEvents = `CREATE TABLE IF NOT EXISTS events ` + eventColumns + `;
CREATE INDEX IF NOT EXISTS events_of_state_entry ON events (change) WHERE kind = '` + string(change.KindStateEntry) + `';
CREATE INDEX IF NOT EXISTS events_of_workflow_run ON events (change) WHERE kind = '` + string(change.KindWorkflowRun) + `';
CREATE INDEX IF NOT EXISTS events_of_change_merge ON events (change) WHERE kind = '` + string(change.KindChangeMerge) + `';
CREATE INDEX IF NOT EXISTS events_of_process_version ON events (change) WHERE kind = '` + string(change.KindProcessVersion) + `'`
	attachNone   = `ATTACH ':memory:' AS none; CREATE TABLE none.events ` + eventColumns
	insertEvent  = `INSERT INTO events (id, branch, change, kind, body) VALUES (?, ?, unhex(?), ?, ?)`
	ofCourse     = ` FROM events WHERE change = unhex(?) AND branch = ? AND (kind = '` + string(change.KindStateEntry) + `' OR kind = '` + string(change.KindWorkflowRun) + `' OR kind = '` + string(change.KindChangeMerge) + `' OR kind = '` + string(change.KindProcessVersion) + `')`
	eventRow     = `SELECT id, branch, lower(hex(change)), kind, body`
	countEvents  = `SELECT count(*) FROM events`
	selectEvents = eventRow + ` FROM events ORDER BY place`
	countLatest  = `SELECT count(*) FROM (SELECT place FROM events LIMIT 1)`
	selectLatest = eventRow + ` FROM events ORDER BY place DESC LIMIT 1`
	countCourse  = `SELECT count(*)` + ofCourse
	selectCourse = eventRow + ofCourse + ` ORDER BY place`
)

func Append(commonDir string, of change.ChangeName, first change.Happening, rest ...change.Happening) error {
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
	_, err = writing.Exec(createEvents)
	for _, what := range append([]change.Happening{first}, rest...) {
		told, tellErr := change.Tell(what)
		_, insertErr := writing.Exec(insertEvent, rand.Text(), of.Branch, of.ID, told.Kind, string(told.Body))
		err = errors.Join(err, tellErr, insertErr)
	}
	if err != nil {
		return errors.Join(err, writing.Rollback(), db.Close())
	}
	return errors.Join(writing.Commit(), db.Close())
}

func Read(commonDir string, whose change.Whose) ([]change.Event, error) {
	path := filepath.Join(commonDir, "aoni", "telemetry.db")
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", (&url.URL{Scheme: "file", OmitHost: true, Path: path, RawQuery: "_busy_timeout=5000"}).String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(attachNone)
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	reading, err := db.Begin()
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	counting, selecting, of := countEvents, selectEvents, []any{}
	switch w := whose.(type) {
	case change.EveryChange:
	case change.CourseOf:
		counting, selecting, of = countCourse, selectCourse, []any{w.ID, w.Branch}
	case change.LatestEvent:
		counting, selecting = countLatest, selectLatest
	}
	var count int
	if err := reading.QueryRow(counting, of...).Scan(&count); err != nil {
		return nil, errors.Join(err, reading.Rollback(), db.Close())
	}
	rows, err := reading.Query(selecting, of...)
	if err != nil {
		return nil, errors.Join(err, reading.Rollback(), db.Close())
	}
	events := make([]change.Event, count)
	for place := range events {
		rows.Next()
		var told change.ToldEvent
		err := rows.Scan(&told.ID, &told.Change.Branch, &told.Change.ID, &told.Kind, (*[]byte)(&told.Body))
		if err == nil {
			events[place], err = change.ParseEvent(told)
		}
		if err != nil {
			return nil, fmt.Errorf("the telemetry is broken: %w", errors.Join(err, rows.Close(), reading.Rollback(), db.Close()))
		}
	}
	return events, errors.Join(rows.Close(), reading.Rollback(), db.Close())
}
