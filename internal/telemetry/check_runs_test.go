//go:build medium

package telemetry

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/toms74209200/aoni/internal/change"
)

func TestRecordCheckRun(t *testing.T) {
	tests := []struct {
		name   string
		driver string
		scheme string
		dir    string
		path   string
		before string
		runs   []change.CheckRun
		query  string
		want   string
	}{
		{name: "when RecordCheckRun with a run in a repository without a database then returns no error with the run in a row", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", runs: []change.CheckRun{
			{Change: change.ChangeName{Branch: "add-greeting", ID: "c0"}, Started: time.UnixMilli(1798506123456), Check: "lint", Transition: "edit", End: change.ShellExited{Code: 1}, Took: 1500 * time.Microsecond},
		}, query: "SELECT json_array(branch, change, started_at_ms, check_name, transition, ended_by, code, duration_ms) FROM check_runs", want: `["add-greeting","c0",1798506123456,"lint","edit","exit",1,1]`},
		{name: "when RecordCheckRun with a run a signal ended then returns no error with the signal in the row", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", runs: []change.CheckRun{
			{Check: "lint", End: change.ShellKilled{Signal: 9}},
		}, query: "SELECT json_array(ended_by, code) FROM check_runs", want: `["signal",9]`},
		{name: "when RecordCheckRun with the same run twice then returns no error with a row and an id for each", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", runs: []change.CheckRun{
			{Check: "lint", End: change.ShellKilled{Signal: 9}}, {Check: "lint", End: change.ShellKilled{Signal: 9}},
		}, query: "SELECT json_array(count(*), count(DISTINCT id), min(length(id)) > 20) FROM check_runs", want: "[2,2,1]"},
		{name: "when RecordCheckRun with a git directory whose path reads as a URI with options then returns no error with the run in a row", driver: "sqlite3", scheme: "file", dir: "file:a?mode=ro#b%20c", path: "aoni/telemetry.db", runs: []change.CheckRun{
			{Check: "it's \"lint\"", End: change.ShellExited{Code: 0}},
		}, query: "SELECT check_name FROM check_runs", want: "it's \"lint\""},
		{name: "when RecordCheckRun with a database holding another kind of record then returns no error with both kept", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: "CREATE TABLE tokens (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO tokens VALUES ('A1')", runs: []change.CheckRun{
			{Check: "lint", End: change.ShellExited{Code: 0}},
		}, query: "SELECT json_array((SELECT count(*) FROM tokens), (SELECT count(*) FROM check_runs))", want: "[1,1]"},
		{name: "when RecordCheckRun with a database left in the WAL mode then returns no error with the database back on the rollback journal", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: "PRAGMA journal_mode = WAL", runs: []change.CheckRun{
			{Check: "lint", End: change.ShellExited{Code: 0}},
		}, query: "PRAGMA journal_mode", want: "delete"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			common := filepath.Join(t.TempDir(), tt.dir)
			path := filepath.Join(common, tt.path)
			uri := (&url.URL{Scheme: tt.scheme, OmitHost: true, Path: path}).String()
			if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open(tt.driver, uri)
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
			for _, run := range tt.runs {
				recordErr = errors.Join(recordErr, RecordCheckRun(common, run))
			}

			db, err = sql.Open(tt.driver, uri)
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

func TestReadCheckRuns(t *testing.T) {
	tests := []struct {
		name   string
		driver string
		scheme string
		dir    string
		path   string
		before string
		want   change.LedgerRead
	}{
		{name: "when ReadCheckRuns with runs recorded out of order then returns them oldest first with those of the same time as recorded", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (
	id TEXT NOT NULL PRIMARY KEY,
	branch TEXT NOT NULL,
	change TEXT NOT NULL,
	started_at_ms INTEGER NOT NULL,
	check_name TEXT NOT NULL,
	transition TEXT NOT NULL,
	ended_by TEXT NOT NULL CHECK (ended_by IN ('exit', 'signal')),
	code INTEGER NOT NULL,
	duration_ms INTEGER NOT NULL
) STRICT;
INSERT INTO check_runs VALUES ('D4', 'b', 'c0', 2000, 'late', 'task', 'exit', 0, 5), ('C3', 'b', 'c0', 1000, 'same', 'task', 'signal', 9, 5), ('B2', 'b', 'c0', 1000, 'same', 'task', 'exit', 1, 5), ('A1', 'b', 'c0', 0, 'early', 'edit', 'exit', 0, 5)`, want: change.Present{Content: []byte(`[{"id":"A1","branch":"b","change":"c0","started_at_ms":0,"check_name":"early","transition":"edit","ended_by":"exit","code":0,"duration_ms":5},{"id":"C3","branch":"b","change":"c0","started_at_ms":1000,"check_name":"same","transition":"task","ended_by":"signal","code":9,"duration_ms":5},{"id":"B2","branch":"b","change":"c0","started_at_ms":1000,"check_name":"same","transition":"task","ended_by":"exit","code":1,"duration_ms":5},{"id":"D4","branch":"b","change":"c0","started_at_ms":2000,"check_name":"late","transition":"task","ended_by":"exit","code":0,"duration_ms":5}]`)}},
		{name: "when ReadCheckRuns with a database nothing was written to yet then returns no row leaving the file as it was", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: "SELECT 1", want: change.Present{Content: []byte("[]")}},
		{name: "when ReadCheckRuns with a database holding another kind of record alone then returns no row leaving the file as it was", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: "CREATE TABLE tokens (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO tokens VALUES ('A1')", want: change.Present{Content: []byte("[]")}},
		{name: "when ReadCheckRuns with a git directory whose path reads as a URI with options then returns no row leaving the file as it was", driver: "sqlite3", scheme: "file", dir: "file:a?mode=ro#b%20c", path: "aoni/telemetry.db", before: "CREATE TABLE tokens (id TEXT NOT NULL PRIMARY KEY) STRICT", want: change.Present{Content: []byte("[]")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			common := filepath.Join(t.TempDir(), tt.dir)
			path := filepath.Join(common, tt.path)
			uri := (&url.URL{Scheme: tt.scheme, OmitHost: true, Path: path}).String()
			if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open(tt.driver, uri)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(tt.before); err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			got := ReadCheckRuns(common)

			after, err := os.ReadFile(path)
			if err != nil || !reflect.DeepEqual(got, tt.want) || !bytes.Equal(after, before) {
				t.Errorf("got %s, file read %v, unchanged %v, want %s, <nil>, true", got, err, bytes.Equal(after, before), tt.want)
			}
		})
	}
}

func TestCheckRunsWithoutDatabase(t *testing.T) {
	tests := []struct {
		name  string
		dirs  []string
		files map[string]string
		act   func(common string) any
		want  any
	}{
		{name: "when ReadCheckRuns with no database then returns Absent leaving none", act: func(common string) any {
			return []any{ReadCheckRuns(common), ReadCheckRuns(common)}
		}, want: []any{change.Absent{}, change.Absent{}}},
		{name: "when ReadCheckRuns with a directory in the place of the database then returns Unreadable", dirs: []string{"aoni/telemetry.db"}, act: func(common string) any {
			return reflect.TypeOf(ReadCheckRuns(common))
		}, want: reflect.TypeOf(change.Unreadable{})},
		{name: "when ReadCheckRuns with a file that is no database then returns Unreadable with the reason once", dirs: []string{"aoni"}, files: map[string]string{"aoni/telemetry.db": "not a database"}, act: func(common string) any {
			read := ReadCheckRuns(common)
			return []any{reflect.TypeOf(read), fmt.Sprint(read)}
		}, want: []any{reflect.TypeOf(change.Unreadable{}), "{file is not a database}"}},
		{name: "when ReadCheckRuns with a file in the place of the directory of aoni then returns Unreadable", files: map[string]string{"aoni": ""}, act: func(common string) any {
			return reflect.TypeOf(ReadCheckRuns(common))
		}, want: reflect.TypeOf(change.Unreadable{})},
		{name: "when RecordCheckRun with a directory in the place of the database then returns an error", dirs: []string{"aoni/telemetry.db"}, act: func(common string) any {
			return RecordCheckRun(common, change.CheckRun{End: change.ShellExited{Code: 0}}) != nil
		}, want: true},
		{name: "when RecordCheckRun with a file in the place of the directory of aoni then returns an error", files: map[string]string{"aoni": ""}, act: func(common string) any {
			return RecordCheckRun(common, change.CheckRun{End: change.ShellExited{Code: 0}}) != nil
		}, want: true},
		{name: "when RecordCheckRun with a run whose end was not told then returns an error leaving no database", dirs: []string{"aoni"}, act: func(common string) any {
			return []any{RecordCheckRun(common, change.CheckRun{}) != nil, ReadCheckRuns(common)}
		}, want: []any{true, change.Absent{}}},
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

			got := tt.act(common)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRecordCheckRunFromProcesses(t *testing.T) {
	tests := []struct {
		name      string
		variable  string
		setting   string
		arguments []string
		processes int
		each      int
		end       change.ShellEnd
		driver    string
		path      string
		query     string
		want      string
	}{
		{name: "when RecordCheckRun with processes recording at the same time from the first record on then returns no error with every run in a row", variable: "AONI_TEST_RECORD_INTO", setting: "AONI_TEST_RECORD_INTO=%s", arguments: []string{"-test.run=^TestRecordCheckRunFromProcesses$"}, processes: 8, each: 20, end: change.ShellExited{Code: 0}, driver: "sqlite3", path: "aoni/telemetry.db", query: "SELECT json_array(count(*), count(DISTINCT id), count(DISTINCT check_name)) FROM check_runs", want: "[160,160,160]"},
	}
	for _, tt := range tests {
		if common, recording := os.LookupEnv(tt.variable); recording {
			for i := range tt.each {
				if err := RecordCheckRun(common, change.CheckRun{Check: fmt.Sprint(os.Getpid(), i), End: tt.end}); err != nil {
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
