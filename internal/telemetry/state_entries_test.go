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

func TestRecordState(t *testing.T) {
	type record struct {
		of       change.ChangeName
		sighting change.Sighting
	}
	tests := []struct {
		name    string
		driver  string
		path    string
		before  []string
		records []record
		query   string
		want    string
	}{
		{name: "when RecordState with a state found in a repository without the directory of aoni then returns no error with the entry in a row", driver: "sqlite3", path: "aoni/telemetry.db", records: []record{{of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Found{State: change.Editing{}, Seen: 1}}}, query: "SELECT json_group_array(json_array(branch, change, state, seen_at_ms, entered_at_ms) ORDER BY rowid) FROM state_entries", want: `[["a","c0","Editing",1,null]]`},
		{name: "when RecordState with a state found at a known time of entry then returns no error with both times in the row", driver: "sqlite3", path: "aoni/telemetry.db", records: []record{{of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Found{State: change.Scoping{}, Seen: 2, Entered: new(change.Instant(1))}}}, query: "SELECT json_group_array(json_array(branch, change, state, seen_at_ms, entered_at_ms) ORDER BY rowid) FROM state_entries", want: `[["a","c0","Scoping",2,1]]`},
		{name: "when RecordState with the same state found twice then returns no error with the first alone in a row", driver: "sqlite3", path: "aoni/telemetry.db", records: []record{{of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Found{State: change.Editing{}, Seen: 1}}, {of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Found{State: change.Editing{}, Seen: 2}}}, query: "SELECT json_group_array(json_array(branch, change, state, seen_at_ms, entered_at_ms) ORDER BY rowid) FROM state_entries", want: `[["a","c0","Editing",1,null]]`},
		{name: "when RecordState with a state found that another one followed then returns no error with a row for each", driver: "sqlite3", path: "aoni/telemetry.db", records: []record{{of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Found{State: change.Editing{}, Seen: 1}}, {of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Moved{State: change.Stuck{}, At: 2}}, {of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Found{State: change.Editing{}, Seen: 3}}}, query: "SELECT json_group_array(json_array(branch, change, state, seen_at_ms, entered_at_ms) ORDER BY rowid) FROM state_entries", want: `[["a","c0","Editing",1,null],["a","c0","Stuck",2,2],["a","c0","Editing",3,null]]`},
		{name: "when RecordState with a state found at a clock set back then returns no error with the last one recorded deciding what is new", driver: "sqlite3", path: "aoni/telemetry.db", records: []record{{of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Moved{State: change.Stuck{}, At: 9}}, {of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Found{State: change.Editing{}, Seen: 1}}, {of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Found{State: change.Editing{}, Seen: 2}}}, query: "SELECT json_group_array(json_array(branch, change, state, seen_at_ms, entered_at_ms) ORDER BY rowid) FROM state_entries", want: `[["a","c0","Stuck",9,9],["a","c0","Editing",1,null]]`},
		{name: "when RecordState with the same state found for changes of one branch then returns no error with a row for each change", driver: "sqlite3", path: "aoni/telemetry.db", records: []record{{of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Found{State: change.Editing{}, Seen: 1}}, {of: change.ChangeName{Branch: "a", ID: "c1"}, sighting: change.Found{State: change.Editing{}, Seen: 2}}, {of: change.ChangeName{Branch: "b", ID: "c0"}, sighting: change.Found{State: change.Editing{}, Seen: 3}}}, query: "SELECT json_group_array(json_array(branch, change, state, seen_at_ms, entered_at_ms) ORDER BY rowid) FROM state_entries", want: `[["a","c0","Editing",1,null],["a","c1","Editing",2,null],["b","c0","Editing",3,null]]`},
		{name: "when RecordState with runs of checks recorded before then returns no error with the row after the last of them", driver: "sqlite3", path: "aoni/telemetry.db", before: []string{"CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO check_runs VALUES ('A1'), ('B2')"}, records: []record{{of: change.ChangeName{Branch: "a", ID: "c0"}, sighting: change.Found{State: change.Editing{}, Seen: 1}}}, query: "SELECT json_group_array(after_check_run) FROM state_entries", want: "[2]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			common := t.TempDir()
			for _, statements := range tt.before {
				if err := os.MkdirAll(filepath.Join(common, filepath.Dir(tt.path)), os.ModePerm); err != nil {
					t.Fatal(err)
				}
				db, err := sql.Open(tt.driver, filepath.Join(common, tt.path))
				if err != nil {
					t.Fatal(err)
				}
				if _, err := db.Exec(statements); err != nil {
					t.Fatal(err)
				}
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
			}

			var recordErr error
			for _, record := range tt.records {
				recordErr = errors.Join(recordErr, RecordState(common, record.of, record.sighting))
			}

			db, err := sql.Open(tt.driver, filepath.Join(common, tt.path))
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

func TestRecordStateWithoutDatabase(t *testing.T) {
	tests := []struct {
		name  string
		dirs  []string
		files map[string]string
	}{
		{name: "when RecordState with a directory in the place of the database then returns an error", dirs: []string{"aoni/telemetry.db"}},
		{name: "when RecordState with a file that is no database then returns an error", dirs: []string{"aoni"}, files: map[string]string{"aoni/telemetry.db": "not a database"}},
		{name: "when RecordState with a file in the place of the directory of aoni then returns an error", files: map[string]string{"aoni": ""}},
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

			if err := RecordState(common, change.ChangeName{}, change.Found{State: change.Editing{}}); err == nil {
				t.Error("got no error, want one")
			}
		})
	}
}

func TestRecordStateFromProcesses(t *testing.T) {
	tests := []struct {
		name      string
		variable  string
		setting   string
		arguments []string
		processes int
		each      int
		state     change.State
		driver    string
		path      string
		query     string
		want      string
	}{
		{name: "when RecordState with processes finding the same changes in the same state at the same time from the first record on then returns no error with one row for each change", variable: "AONI_TEST_RECORD_STATE_INTO", setting: "AONI_TEST_RECORD_STATE_INTO=%s", arguments: []string{"-test.run=^TestRecordStateFromProcesses$"}, processes: 8, each: 50, state: change.Editing{}, driver: "sqlite3", path: "aoni/telemetry.db", query: "SELECT json_array(count(*), count(DISTINCT change)) FROM state_entries", want: "[50,50]"},
	}
	for _, tt := range tests {
		if common, recording := os.LookupEnv(tt.variable); recording {
			for i := range tt.each {
				if err := RecordState(common, change.ChangeName{ID: fmt.Sprint(i)}, change.Found{State: tt.state, Seen: change.Instant(i)}); err != nil {
					t.Fatal(err)
				}
			}
			continue
		}
		t.Run(tt.name, func(t *testing.T) {
			common := t.TempDir()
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
