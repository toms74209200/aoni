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
	createTokenUsages = `CREATE TABLE IF NOT EXISTS %s.token_usages (
	id TEXT NOT NULL PRIMARY KEY,
	branch TEXT NOT NULL,
	change TEXT NOT NULL,
	seen_at_ms INTEGER NOT NULL,
	state TEXT,
	model TEXT,
	used_by TEXT NOT NULL CHECK (used_by IN ('agent', 'subagent')),
	input INTEGER NOT NULL,
	cache_creation INTEGER NOT NULL,
	cache_read INTEGER NOT NULL,
	output INTEGER NOT NULL,
	cache_creation_5m INTEGER,
	cache_creation_1h INTEGER,
	thinking INTEGER,
	after_check_run INTEGER NOT NULL,
	after_state_entry INTEGER NOT NULL
) STRICT`

	selectStates = `SELECT json_group_array(json_object('State', state, 'Seen', seen_at_ms, 'Entered', entered_at_ms) ORDER BY rowid) FROM state_entries WHERE branch = ? AND change = ?`

	insertTokenUsage = `INSERT INTO token_usages (id, branch, change, seen_at_ms, state, model, used_by, input, cache_creation, cache_read, output, cache_creation_5m, cache_creation_1h, thinking, after_check_run, after_state_entry)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, (SELECT coalesce(max(rowid), 0) FROM check_runs), (SELECT coalesce(max(rowid), 0) FROM state_entries))`
)

func RecordTokens(commonDir string, of change.ChangeName, reading change.TokenReading) error {
	db, err := sql.Open("sqlite3", (&url.URL{Scheme: "file", OmitHost: true, Path: filepath.Join(commonDir, "aoni", "telemetry.db"), RawQuery: "_busy_timeout=5000&_journal_mode=DELETE&_synchronous=FULL&_txlock=immediate"}).String())
	if err != nil {
		return err
	}
	writing, err := db.Begin()
	if err != nil {
		return errors.Join(err, db.Close())
	}
	var recorded []byte
	_, err = writing.Exec(fmt.Sprintf(createCheckRuns, "main") + "; " + fmt.Sprintf(createStateEntries, "main") + "; " + fmt.Sprintf(createTokenUsages, "main"))
	if err == nil {
		err = writing.QueryRow(selectStates, of.Branch, of.ID).Scan(&recorded)
	}
	var entries []change.StateEntry
	if err == nil {
		err = json.Unmarshal(recorded, &entries)
	}
	var usages []change.TokenUsage
	if err == nil {
		usages, err = reading.Usages(entries)
	}
	for _, usage := range usages {
		var state, model *string
		switch s := usage.State.(type) {
		case change.InState:
			state = &s.Name
		case change.InUntoldState:
		}
		switch m := usage.Model.(type) {
		case change.NamedModel:
			model = &m.Name
		case change.UnnamedModel:
		}
		_, insertErr := writing.Exec(insertTokenUsage, rand.Text(), of.Branch, of.ID, reading.Seen, state, model, string(usage.UsedBy), usage.Tokens.Input, usage.Tokens.CacheCreation, usage.Tokens.CacheRead, usage.Tokens.Output, usage.Parts.CacheCreation5m, usage.Parts.CacheCreation1h, usage.Parts.Thinking)
		err = errors.Join(err, insertErr)
	}
	if err != nil {
		return errors.Join(err, writing.Rollback(), db.Close())
	}
	return errors.Join(writing.Commit(), db.Close())
}
