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
	createReviewActs = `CREATE TABLE IF NOT EXISTS %s.review_acts (
	id TEXT NOT NULL PRIMARY KEY,
	branch TEXT NOT NULL,
	change TEXT NOT NULL,
	recorded_at_ms INTEGER NOT NULL,
	review INTEGER NOT NULL,
	kind TEXT NOT NULL CHECK (kind IN ('review', 'settlement', 'dispute')),
	policies TEXT CHECK (policies IS NULL OR kind = 'review'),
	findings TEXT CHECK ((findings IS NOT NULL) = (kind = 'review')),
	finding INTEGER CHECK ((finding IS NULL) = (kind = 'review')),
	resolution TEXT CHECK (resolution IN ('accepted', 'declined') AND (resolution IS NOT NULL) = (kind = 'settlement')),
	after_check_run INTEGER NOT NULL,
	after_state_entry INTEGER NOT NULL,
	after_token_usage INTEGER NOT NULL
) STRICT`

	insertReviewAct = `INSERT INTO review_acts (id, branch, change, recorded_at_ms, review, kind, policies, findings, finding, resolution, after_check_run, after_state_entry, after_token_usage)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, (SELECT coalesce(max(rowid), 0) FROM check_runs), (SELECT coalesce(max(rowid), 0) FROM state_entries), (SELECT coalesce(max(rowid), 0) FROM token_usages))`
)

func RecordReviewAct(commonDir string, of change.ChangeName, trace change.ReviewTrace) error {
	db, err := sql.Open("sqlite3", (&url.URL{Scheme: "file", OmitHost: true, Path: filepath.Join(commonDir, "aoni", "telemetry.db"), RawQuery: "_busy_timeout=5000&_journal_mode=DELETE&_synchronous=FULL"}).String())
	if err != nil {
		return err
	}
	insert := fmt.Sprintf(createCheckRuns, "main") + "; " + fmt.Sprintf(createStateEntries, "main") + "; " + fmt.Sprintf(createTokenUsages, "main") + "; " + fmt.Sprintf(createReviewActs, "main") + "; " + insertReviewAct
	switch act := trace.Act.(type) {
	case change.ReviewOutline:
		var policies *string
		var policiesErr error
		switch p := act.Policies.(type) {
		case change.MarkedPolicies:
			var marked []byte
			marked, policiesErr = json.Marshal(append(change.MarkedPolicies{}, p...))
			policies = new(string(marked))
		case change.UntoldPolicies:
		}
		findings, findingsErr := json.Marshal(append([]change.FindingOutline{}, act.Findings...))
		err = errors.Join(policiesErr, findingsErr)
		if err == nil {
			_, err = db.Exec(insert, rand.Text(), of.Branch, of.ID, trace.At, trace.Review, "review", policies, string(findings), nil, nil)
		}
	case change.Resolution:
		_, err = db.Exec(insert, rand.Text(), of.Branch, of.ID, trace.At, trace.Review, "settlement", nil, nil, act.ID, act.Settlement.String())
	case change.DisputedFinding:
		_, err = db.Exec(insert, rand.Text(), of.Branch, of.ID, trace.At, trace.Review, "dispute", nil, nil, act.ID, nil)
	default:
		err = fmt.Errorf("what aoni review recorded was not told: %v", trace.Act)
	}
	return errors.Join(err, db.Close())
}
