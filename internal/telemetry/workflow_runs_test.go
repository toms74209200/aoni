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

func TestRecordWorkflowRuns(t *testing.T) {
	tests := []struct {
		name     string
		driver   string
		path     string
		before   string
		of       change.ChangeName
		seen     change.Instant
		attempts []change.Attempts
		query    string
		want     string
		wantErr  string
	}{
		{name: "when RecordWorkflowRuns with an attempt in a repository without a database then returns no error with it in a row", driver: "sqlite3", path: "aoni/telemetry.db", of: change.ChangeName{Branch: "a", ID: "c0"}, seen: 9000, attempts: []change.Attempts{{First: change.RunAttempt{Workflow: "build", Event: "push", Run: 50000000001, Conclusion: "failure", Created: 1000, Started: 2000, Updated: 3000}}}, query: "SELECT json_array(branch, change, seen_at_ms, workflow, event, run, conclusion, created_at_ms, started_at_ms, updated_at_ms, after_check_run, after_state_entry, after_token_usage, after_review_act, after_thread_entry, length(id) > 20) FROM workflow_runs", wantErr: "<nil>", want: `["a","c0",9000,"build","push",50000000001,"failure",1000,2000,3000,0,0,0,0,0,1]`},
		{name: "when RecordWorkflowRuns with several attempts then returns no error with each in a row in the order given", driver: "sqlite3", path: "aoni/telemetry.db", attempts: []change.Attempts{{First: change.RunAttempt{Workflow: "test", Run: 3}, Rest: []change.RunAttempt{{Workflow: "build", Run: 1}, {Workflow: "build", Run: 2}}}}, query: "SELECT json_array(json_group_array(json_array(workflow, run) ORDER BY rowid), count(DISTINCT id)) FROM workflow_runs", wantErr: "<nil>", want: `[[["test",3],["build",1],["build",2]],3]`},
		{name: "when RecordWorkflowRuns with attempts recorded before among new ones then returns no error with the rows before as they were", driver: "sqlite3", path: "aoni/telemetry.db", attempts: []change.Attempts{{First: change.RunAttempt{Run: 1, Started: 1000, Conclusion: "failure"}}, {First: change.RunAttempt{Run: 2, Started: 1000}, Rest: []change.RunAttempt{{Run: 1, Started: 1000, Conclusion: "success"}, {Run: 3, Started: 1000}}}}, query: "SELECT json_group_array(json_array(run, started_at_ms, conclusion) ORDER BY rowid) FROM workflow_runs", wantErr: "<nil>", want: `[[1,1000,"failure"],[2,1000,""],[3,1000,""]]`},
		{name: "when RecordWorkflowRuns with a run started again then returns no error with each attempt in a row", driver: "sqlite3", path: "aoni/telemetry.db", attempts: []change.Attempts{{First: change.RunAttempt{Run: 1, Started: 1000, Conclusion: "failure"}}, {First: change.RunAttempt{Run: 1, Started: 2000, Conclusion: "success"}}}, query: "SELECT json_group_array(json_array(run, started_at_ms, conclusion) ORDER BY rowid) FROM workflow_runs", wantErr: "<nil>", want: `[[1,1000,"failure"],[1,2000,"success"]]`},
		{name: "when RecordWorkflowRuns with times apart by less than a second then returns no error with each to the millisecond", driver: "sqlite3", path: "aoni/telemetry.db", attempts: []change.Attempts{{First: change.RunAttempt{Run: 1, Created: 1799999999999, Started: 1799999999999, Updated: 1800000000001}, Rest: []change.RunAttempt{{Run: 1, Created: 1799999999999, Started: 1800000000001, Updated: 2182687672075}}}}, query: "SELECT json_group_array(json_array(created_at_ms, started_at_ms, updated_at_ms) ORDER BY rowid) FROM workflow_runs", wantErr: "<nil>", want: `[[1799999999999,1799999999999,1800000000001],[1799999999999,1800000000001,2182687672075]]`},
		{name: "when RecordWorkflowRuns with the other kinds recorded before then returns no error with the row after the last of each", driver: "sqlite3", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO check_runs VALUES ('A1'), ('B2'), ('C3'), ('D4'), ('E5');
CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO state_entries VALUES ('F6'), ('G7'), ('H8'), ('I9');
CREATE TABLE token_usages (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO token_usages VALUES ('J0'), ('K1'), ('L2');
CREATE TABLE review_acts (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO review_acts VALUES ('M3'), ('N4');
CREATE TABLE thread_entries (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO thread_entries VALUES ('O5')`, attempts: []change.Attempts{{}}, query: "SELECT json_array(after_check_run, after_state_entry, after_token_usage, after_review_act, after_thread_entry) FROM workflow_runs", wantErr: "<nil>", want: "[5,4,3,2,1]"},
		{name: "when RecordWorkflowRuns with names that JSON or SQL would escape then returns no error with each as it is", driver: "sqlite3", path: "aoni/telemetry.db", attempts: []change.Attempts{{First: change.RunAttempt{Workflow: "it's \"ビルド\" <a> & \\ 🚀\u2028", Event: "push", Conclusion: "success"}}}, query: "SELECT workflow FROM workflow_runs", wantErr: "<nil>", want: "it's \"ビルド\" <a> & \\ 🚀\u2028"},
		{name: "when RecordWorkflowRuns with an attempt among others that the database refuses then returns its error with none of them in a row", driver: "sqlite3", path: "aoni/telemetry.db", before: "CREATE TABLE workflow_runs (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, workflow TEXT NOT NULL, event TEXT NOT NULL, run INTEGER NOT NULL CHECK (run <> 3), conclusion TEXT NOT NULL, created_at_ms INTEGER NOT NULL, started_at_ms INTEGER NOT NULL, updated_at_ms INTEGER NOT NULL, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL, after_review_act INTEGER NOT NULL, after_thread_entry INTEGER NOT NULL, UNIQUE (run, started_at_ms)) STRICT", attempts: []change.Attempts{{First: change.RunAttempt{Run: 1}, Rest: []change.RunAttempt{{Run: 2}, {Run: 3}, {Run: 4}}}}, query: "SELECT count(*) FROM workflow_runs", wantErr: "CHECK constraint failed: run <> 3", want: "0"},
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

			var recordErr error
			for _, attempts := range tt.attempts {
				recordErr = errors.Join(recordErr, RecordWorkflowRuns(common, tt.of, tt.seen, attempts))
			}

			db, err = sql.Open(tt.driver, filepath.Join(common, tt.path))
			if err != nil {
				t.Fatal(err)
			}
			var got string
			err = errors.Join(db.QueryRow(tt.query).Scan(&got), db.Close())
			if fmt.Sprint(recordErr) != tt.wantErr || err != nil || got != tt.want {
				t.Errorf("got %v, %v, %s, want %s, <nil>, %s", recordErr, err, got, tt.wantErr, tt.want)
			}
		})
	}
}

func TestRecordWorkflowRunsWithoutDatabase(t *testing.T) {
	tests := []struct {
		name     string
		dirs     []string
		files    map[string]string
		seen     change.Instant
		attempts change.Attempts
	}{
		{name: "when RecordWorkflowRuns with a directory in the place of the database then returns an error", dirs: []string{"aoni/telemetry.db"}, seen: 9000, attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}},
		{name: "when RecordWorkflowRuns with a file that is no database then returns an error", dirs: []string{"aoni"}, files: map[string]string{"aoni/telemetry.db": "not a database"}, seen: 9000, attempts: change.Attempts{First: change.RunAttempt{Workflow: "build", Run: 1}}},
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

			if err := RecordWorkflowRuns(common, change.ChangeName{}, tt.seen, tt.attempts); err == nil {
				t.Error("got no error, want one")
			}
		})
	}
}

func TestRecordWorkflowRunsFromProcesses(t *testing.T) {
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
		{name: "when RecordWorkflowRuns with processes recording the same attempts at the same time from the first record on then returns no error with each attempt in one row", variable: "AONI_TEST_RECORD_WORKFLOW_RUNS_INTO", setting: "AONI_TEST_RECORD_WORKFLOW_RUNS_INTO=%s", arguments: []string{"-test.run=^TestRecordWorkflowRunsFromProcesses$"}, processes: 8, each: 20, driver: "sqlite3", path: "aoni/telemetry.db", query: "SELECT json_array(count(*), count(DISTINCT id), count(DISTINCT run)) FROM workflow_runs", want: "[20,20,20]"},
	}
	for _, tt := range tests {
		if common, recording := os.LookupEnv(tt.variable); recording {
			for i := range tt.each {
				if err := RecordWorkflowRuns(common, change.ChangeName{ID: fmt.Sprint(os.Getpid())}, change.Instant(i), change.Attempts{First: change.RunAttempt{Run: change.RunID(i)}}); err != nil {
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
