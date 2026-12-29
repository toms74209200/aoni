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

func TestRecordThreadEntry(t *testing.T) {
	tests := []struct {
		name   string
		driver string
		path   string
		before string
		of     change.ChangeName
		trace  change.ThreadTrace
		query  string
		want   string
	}{
		{name: "when RecordThreadEntry with a comment in a repository without a database then returns no error with it in a row", driver: "sqlite3", path: "aoni/telemetry.db", of: change.ChangeName{Branch: "a", ID: "c0"}, trace: change.ThreadTrace{At: 9, Review: 2, Thread: 3, Entry: change.CommentOutline{}}, query: "SELECT json_array(branch, change, recorded_at_ms, review, thread, json(entry), after_check_run, after_state_entry, after_token_usage, after_review_act, length(id) > 20) FROM thread_entries", want: `["a","c0",9,2,3,{"entry":1,"kind":"comment"},0,0,0,0,1]`},
		{name: "when RecordThreadEntry with a resolution of a policy then returns no error with what it gives in a row", driver: "sqlite3", path: "aoni/telemetry.db", of: change.ChangeName{Branch: "a", ID: "c0"}, trace: change.ThreadTrace{At: 9, Review: 0, Thread: 1, Entry: change.TurnOutline{Position: 4, Kind: "resolution", Severity: change.MustGiven{Policy: change.PolicyID("tests")}, ShiftRight: change.NotShiftedRight{}}}, query: "SELECT json_array(review, thread, json(entry)) FROM thread_entries", want: `[0,1,{"entry":4,"kind":"resolution","severity":"must","shift-right":false,"policy":"tests"}]`},
		{name: "when RecordThreadEntry with the other kinds recorded before then returns no error with the row after the last of each", driver: "sqlite3", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO check_runs VALUES ('A1'), ('B2'), ('C3'), ('D4');
CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO state_entries VALUES ('E5'), ('F6'), ('G7');
CREATE TABLE token_usages (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO token_usages VALUES ('H8'), ('I9');
CREATE TABLE review_acts (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO review_acts VALUES ('J0')`, trace: change.ThreadTrace{Entry: change.CommentOutline{}}, query: "SELECT json_array(after_check_run, after_state_entry, after_token_usage, after_review_act) FROM thread_entries", want: "[4,3,2,1]"},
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

			recordErr := RecordThreadEntry(common, tt.of, tt.trace)

			db, err = sql.Open(tt.driver, filepath.Join(common, tt.path))
			if err != nil {
				t.Fatal(err)
			}
			var got string
			err = errors.Join(db.QueryRow(tt.query).Scan(&got), db.Close())
			if recordErr != nil || err != nil || got != tt.want {
				t.Errorf("got %v, %v, %s, want <nil>, <nil>, %s", recordErr, err, got, tt.want)
			}
		})
	}
}

func TestRecordThreadEntryWithoutDatabase(t *testing.T) {
	tests := []struct {
		name  string
		dirs  []string
		files map[string]string
		trace change.ThreadTrace
	}{
		{name: "when RecordThreadEntry with a directory in the place of the database then returns an error", dirs: []string{"aoni/telemetry.db"}, trace: change.ThreadTrace{Entry: change.CommentOutline{}}},
		{name: "when RecordThreadEntry with a file that is no database then returns an error", dirs: []string{"aoni"}, files: map[string]string{"aoni/telemetry.db": "not a database"}, trace: change.ThreadTrace{Entry: change.CommentOutline{}}},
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

			if err := RecordThreadEntry(common, change.ChangeName{}, tt.trace); err == nil {
				t.Error("got no error, want one")
			}
		})
	}
}

func TestRecordThreadEntryFromProcesses(t *testing.T) {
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
		{name: "when RecordThreadEntry with processes recording at the same time from the first record on then returns no error with every entry in a row", variable: "AONI_TEST_RECORD_THREAD_ENTRY_INTO", setting: "AONI_TEST_RECORD_THREAD_ENTRY_INTO=%s", arguments: []string{"-test.run=^TestRecordThreadEntryFromProcesses$"}, processes: 8, each: 20, driver: "sqlite3", path: "aoni/telemetry.db", query: "SELECT json_array(count(*), count(DISTINCT id), count(DISTINCT change)) FROM thread_entries", want: "[160,160,160]"},
	}
	for _, tt := range tests {
		if common, recording := os.LookupEnv(tt.variable); recording {
			for i := range tt.each {
				if err := RecordThreadEntry(common, change.ChangeName{ID: fmt.Sprint(os.Getpid(), i)}, change.ThreadTrace{Thread: change.ThreadID(i), Entry: change.CommentOutline{}}); err != nil {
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
