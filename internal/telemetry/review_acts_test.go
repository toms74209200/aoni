//go:build medium

package telemetry

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestRecordReviewAct(t *testing.T) {
	tests := []struct {
		name    string
		driver  string
		path    string
		before  string
		of      change.ChangeName
		trace   change.ReviewTrace
		query   string
		want    string
		wantErr bool
	}{
		{name: "when RecordReviewAct with a review in a repository without a database then returns no error with its policies and findings in a row", driver: "sqlite3", path: "aoni/telemetry.db", of: change.ChangeName{Branch: "a", ID: "c0"}, trace: change.ReviewTrace{At: 9, Review: 2, Act: change.ReviewOutline{Policies: change.MarkedPolicies{"functions", "it's \"tests\""}, Findings: []change.FindingOutline{
			change.MustOutline{ID: 1, Policy: "functions", Repeats: change.RepeatsDisputed(3)}, change.LesserOutline{ID: 2, Severity: "nit"},
		}}}, query: "SELECT json_array(branch, change, recorded_at_ms, review, kind, json(policies), json(findings), finding, resolution, after_check_run, after_state_entry, after_token_usage, length(id) > 20) FROM review_acts", want: `["a","c0",9,2,"review",["functions","it's \"tests\""],[{"id":1,"severity":"must","policy":"functions","repeats":3,"kept":true},{"id":2,"severity":"nit"}],null,null,0,0,0,1]`},
		{name: "when RecordReviewAct with a review without policies or findings then returns no error with both empty", driver: "sqlite3", path: "aoni/telemetry.db", trace: change.ReviewTrace{Act: change.ReviewOutline{Policies: change.MarkedPolicies{}, Findings: []change.FindingOutline{}}}, query: "SELECT json_array(policies, findings) FROM review_acts", want: `["[]","[]"]`},
		{name: "when RecordReviewAct with a review of nil policies and nil findings then returns no error with both empty", driver: "sqlite3", path: "aoni/telemetry.db", trace: change.ReviewTrace{Act: change.ReviewOutline{Policies: change.MarkedPolicies(nil)}}, query: "SELECT json_array(policies, findings) FROM review_acts", want: `["[]","[]"]`},
		{name: "when RecordReviewAct with a review whose policies are not known then returns no error with them null", driver: "sqlite3", path: "aoni/telemetry.db", trace: change.ReviewTrace{Act: change.ReviewOutline{Policies: change.UntoldPolicies{}, Findings: []change.FindingOutline{}}}, query: "SELECT json_array(policies, findings) FROM review_acts", want: `[null,"[]"]`},
		{name: "when RecordReviewAct with a settlement then returns no error with the finding and its resolution in a row", driver: "sqlite3", path: "aoni/telemetry.db", of: change.ChangeName{Branch: "a", ID: "c0"}, trace: change.ReviewTrace{At: 9, Review: 2, Act: change.Resolution{ID: 4, Settlement: change.Declined{}}}, query: "SELECT json_array(branch, change, recorded_at_ms, review, kind, policies, findings, finding, resolution) FROM review_acts", want: `["a","c0",9,2,"settlement",null,null,4,"declined"]`},
		{name: "when RecordReviewAct with a dispute then returns no error with the finding in a row", driver: "sqlite3", path: "aoni/telemetry.db", of: change.ChangeName{Branch: "a", ID: "c0"}, trace: change.ReviewTrace{At: 9, Review: 2, Act: change.DisputedFinding{ID: 4}}, query: "SELECT json_array(branch, change, recorded_at_ms, review, kind, policies, findings, finding, resolution) FROM review_acts", want: `["a","c0",9,2,"dispute",null,null,4,null]`},
		{name: "when RecordReviewAct with the other kinds recorded before then returns no error with the row after the last of each", driver: "sqlite3", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO check_runs VALUES ('A1'), ('B2'), ('C3');
CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO state_entries VALUES ('D4'), ('E5');
CREATE TABLE token_usages (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO token_usages VALUES ('F6')`, trace: change.ReviewTrace{Act: change.DisputedFinding{ID: 1}}, query: "SELECT json_array(after_check_run, after_state_entry, after_token_usage) FROM review_acts", want: "[3,2,1]"},
		{name: "when RecordReviewAct with an act that was not told then returns an error with nothing recorded", driver: "sqlite3", path: "aoni/telemetry.db", query: "SELECT count(*) FROM sqlite_schema", want: "0", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			common := t.TempDir()
			if err := os.MkdirAll(filepath.Join(common, filepath.Dir(tt.path)), os.ModePerm); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open(tt.driver, filepath.Join(common, tt.path))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(tt.before); err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}

			recordErr := RecordReviewAct(common, tt.of, tt.trace)

			db, err = sql.Open(tt.driver, filepath.Join(common, tt.path))
			if err != nil {
				t.Fatal(err)
			}
			var got string
			err = errors.Join(db.QueryRow(tt.query).Scan(&got), db.Close())
			if (recordErr != nil) != tt.wantErr || err != nil || got != tt.want {
				t.Errorf("got %v, %v, %s, want error %v, <nil>, %s", recordErr, err, got, tt.wantErr, tt.want)
			}
		})
	}
}

func TestRecordReviewActWithoutDatabase(t *testing.T) {
	tests := []struct {
		name  string
		dirs  []string
		files map[string]string
		trace change.ReviewTrace
	}{
		{name: "when RecordReviewAct with a directory in the place of the database then returns an error", dirs: []string{"aoni/telemetry.db"}, trace: change.ReviewTrace{Act: change.DisputedFinding{ID: 1}}},
		{name: "when RecordReviewAct with a file that is no database then returns an error", dirs: []string{"aoni"}, files: map[string]string{"aoni/telemetry.db": "not a database"}, trace: change.ReviewTrace{Act: change.DisputedFinding{ID: 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			common := t.TempDir()
			for _, dir := range tt.dirs {
				if err := os.MkdirAll(filepath.Join(common, dir), os.ModePerm); err != nil {
					t.Fatal(err)
				}
			}
			for path, content := range tt.files {
				if err := os.WriteFile(filepath.Join(common, path), []byte(content), os.ModePerm); err != nil {
					t.Fatal(err)
				}
			}

			if err := RecordReviewAct(common, change.ChangeName{}, tt.trace); err == nil {
				t.Error("got no error, want one")
			}
		})
	}
}

func TestRecordReviewActFromProcesses(t *testing.T) {
	tests := []struct {
		name      string
		variable  string
		setting   string
		arguments []string
		processes int
		each      int
		driver    string
		path      string
		query     string
		want      string
	}{
		{name: "when RecordReviewAct with processes recording at the same time from the first record on then returns no error with every act in a row", variable: "AONI_TEST_RECORD_REVIEW_ACT_INTO", setting: "AONI_TEST_RECORD_REVIEW_ACT_INTO=%s", arguments: []string{"-test.run=^TestRecordReviewActFromProcesses$"}, processes: 8, each: 20, driver: "sqlite3", path: "aoni/telemetry.db", query: "SELECT json_array(count(*), count(DISTINCT id), count(DISTINCT change)) FROM review_acts", want: "[160,160,160]"},
	}
	for _, tt := range tests {
		if common, recording := os.LookupEnv(tt.variable); recording {
			for i := range tt.each {
				if err := RecordReviewAct(common, change.ChangeName{ID: fmt.Sprint(os.Getpid(), i)}, change.ReviewTrace{Act: change.DisputedFinding{ID: change.FindingID(i)}}); err != nil {
					t.Fatal(err)
				}
			}
			continue
		}
		t.Run(tt.name, func(t *testing.T) {
			common := t.TempDir()
			if err := os.MkdirAll(filepath.Join(common, filepath.Dir(tt.path)), os.ModePerm); err != nil {
				t.Fatal(err)
			}
			itself, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			outputs := make([]bytes.Buffer, tt.processes)
			recording := make([]*exec.Cmd, tt.processes)
			for i := range recording {
				recording[i] = exec.Command(itself, tt.arguments...)
				recording[i].Env = append(os.Environ(), fmt.Sprintf(tt.setting, common))
				recording[i].Stdout, recording[i].Stderr = &outputs[i], &outputs[i]
				if err := recording[i].Start(); err != nil {
					t.Fatal(err)
				}
			}
			for i, process := range recording {
				if err := process.Wait(); err != nil {
					t.Errorf("a process could not record: %v\n%s", err, outputs[i].String())
				}
			}

			db, err := sql.Open(tt.driver, filepath.Join(common, tt.path))
			if err != nil {
				t.Fatal(err)
			}
			var got string
			err = errors.Join(db.QueryRow(tt.query).Scan(&got), db.Close())
			if err != nil || got != tt.want {
				t.Errorf("got %v, %s, want <nil>, %s", err, got, tt.want)
			}
		})
	}
}
