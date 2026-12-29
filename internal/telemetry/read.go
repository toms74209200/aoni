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

const selectRecords = `SELECT json_group_array(json(record) ORDER BY happened_at_ms, after_check_run, after_state_entry, after_token_usage, after_review_act, after_thread_entry, workflow_run) FROM (
SELECT json_set(record, '$.change', first_value(record ->> 'id') OVER (
	PARTITION BY record ->> 'branch', record ->> 'change'
	ORDER BY after_check_run, after_state_entry, after_token_usage, after_review_act, after_thread_entry, workflow_run
)) AS record, happened_at_ms, after_check_run, after_state_entry, after_token_usage, after_review_act, after_thread_entry, workflow_run
FROM (
	SELECT json_object('id', id, 'branch', branch, 'change', change, 'check_run', json_object(
		'started_at_ms', started_at_ms,
		'check_name', check_name,
		'transition', transition,
		'ended_by', ended_by,
		'code', code,
		'duration_ms', duration_ms
	)) AS record, started_at_ms AS happened_at_ms, rowid AS after_check_run, 0 AS after_state_entry, 0 AS after_token_usage, 0 AS after_review_act, 0 AS after_thread_entry, 0 AS workflow_run FROM check_runs
	UNION ALL
	SELECT json_object('id', id, 'branch', branch, 'change', change, 'state_entry', json_object(
		'state', state,
		'seen_at_ms', seen_at_ms,
		'entered_at_ms', entered_at_ms
	)), seen_at_ms, after_check_run, rowid, 0, 0, 0, 0 FROM state_entries
	UNION ALL
	SELECT json_object('id', id, 'branch', branch, 'change', change, 'token_usage', json_object(
		'seen_at_ms', seen_at_ms,
		'state', state,
		'model', model,
		'used_by', used_by,
		'tokens', json_object('input', input, 'cache-creation', cache_creation, 'cache-read', cache_read, 'output', output),
		'parts', json_object('cache-creation-5m', cache_creation_5m, 'cache-creation-1h', cache_creation_1h, 'thinking', thinking)
	)), seen_at_ms, after_check_run, after_state_entry, rowid, 0, 0, 0 FROM token_usages
	UNION ALL
	SELECT json_object('id', id, 'branch', branch, 'change', change, 'agent_review', json_object(
		'recorded_at_ms', recorded_at_ms,
		'review', review,
		'policies', json(policies),
		'findings', json(findings)
	)), recorded_at_ms, after_check_run, after_state_entry, after_token_usage, rowid, 0, 0 FROM review_acts WHERE kind = 'review'
	UNION ALL
	SELECT json_object('id', id, 'branch', branch, 'change', change, 'finding_settlement', json_object(
		'recorded_at_ms', recorded_at_ms,
		'review', review,
		'finding', finding,
		'resolution', resolution
	)), recorded_at_ms, after_check_run, after_state_entry, after_token_usage, rowid, 0, 0 FROM review_acts WHERE kind = 'settlement'
	UNION ALL
	SELECT json_object('id', id, 'branch', branch, 'change', change, 'finding_dispute', json_object(
		'recorded_at_ms', recorded_at_ms,
		'review', review,
		'finding', finding
	)), recorded_at_ms, after_check_run, after_state_entry, after_token_usage, rowid, 0, 0 FROM review_acts WHERE kind = 'dispute'
	UNION ALL
	SELECT json_object('id', id, 'branch', branch, 'change', change, 'thread_entry', json_object(
		'recorded_at_ms', recorded_at_ms,
		'review', review,
		'thread', thread,
		'entry', json(entry)
	)), recorded_at_ms, after_check_run, after_state_entry, after_token_usage, after_review_act, rowid, 0 FROM thread_entries
	UNION ALL
	SELECT json_object('id', id, 'branch', branch, 'change', change, 'workflow_run', json_object(
		'seen_at_ms', seen_at_ms,
		'workflow', workflow,
		'event', event,
		'run', run,
		'conclusion', conclusion,
		'created_at_ms', created_at_ms,
		'started_at_ms', started_at_ms,
		'updated_at_ms', updated_at_ms
	)), seen_at_ms, after_check_run, after_state_entry, after_token_usage, after_review_act, after_thread_entry, rowid FROM workflow_runs
))`

func Read(commonDir string) change.LedgerRead {
	path := filepath.Join(commonDir, "aoni", "telemetry.db")
	_, err := os.Stat(path)
	return change.ParseTelemetryRead(err, func() (*sql.DB, error) {
		return sql.Open("sqlite3", (&url.URL{Scheme: "file", OmitHost: true, Path: path, RawQuery: "_busy_timeout=5000"}).String())
	}, func(db *sql.DB) ([]byte, error) {
		var records []byte
		db.SetMaxOpenConns(1)
		_, err := db.Exec("ATTACH ':memory:' AS none; " + fmt.Sprintf(createCheckRuns, "none") + "; " + fmt.Sprintf(createStateEntries, "none") + "; " + fmt.Sprintf(createTokenUsages, "none") + "; " + fmt.Sprintf(createReviewActs, "none") + "; " + fmt.Sprintf(createThreadEntries, "none") + "; " + fmt.Sprintf(createWorkflowRuns, "none"))
		if err == nil {
			err = db.QueryRow(selectRecords).Scan(&records)
		}
		return records, errors.Join(err, db.Close())
	})
}
