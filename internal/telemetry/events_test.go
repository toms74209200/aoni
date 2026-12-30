//go:build medium

package telemetry_test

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
	"strings"
	"testing"
	"testing/quick"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/telemetry"
)

func TestAppend(t *testing.T) {
	type piece struct {
		of    change.ChangeName
		first change.Happening
		rest  []change.Happening
	}
	type kept struct {
		Change change.ChangeName
		What   change.Happening
	}
	tests := []struct {
		name   string
		driver string
		scheme string
		dir    string
		path   string
		before []string
		pieces []piece
		whose  change.Whose
		want   []kept
	}{
		{name: "when Append with every kind in a repository without the directory of aoni then returns no error with each kept in the order given", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", pieces: []piece{
			{of: change.ChangeName{Branch: "a", ID: "c0"}, first: change.WorkflowRun{Seen: 9, CompleteAttempt: change.CompleteAttempt{AttemptID: change.AttemptID{Run: 1, Started: 2}, Workflow: `b"u'i\ld`, Event: "push", Conclusion: "success", Created: 1, Updated: 3}}, rest: []change.Happening{change.StateEntry{State: "Editing", Seen: 5, Entered: change.OnlySeen{}}}},
			{of: change.ChangeName{Branch: "b", ID: "c1"}, first: change.CheckRun{Started: 1, Check: "lint", Transition: "edit", End: change.ShellKilled{Signal: 9}}},
			{of: change.ChangeName{Branch: "a", ID: "c0"}, first: change.TokenUsage{Seen: 1, Attribution: change.Attribution{State: change.InUntoldState{}, Model: change.UnnamedModel{}, UsedBy: "agent"}}, rest: []change.Happening{change.DisputedFinding{ID: 1}, change.ThreadTrace{Thread: 1, Entry: change.CommentOutline{}}}},
		}, whose: change.EveryChange{}, want: []kept{
			{Change: change.ChangeName{Branch: "a", ID: "c0"}, What: change.WorkflowRun{Seen: 9, CompleteAttempt: change.CompleteAttempt{AttemptID: change.AttemptID{Run: 1, Started: 2}, Workflow: `b"u'i\ld`, Event: "push", Conclusion: "success", Created: 1, Updated: 3}}},
			{Change: change.ChangeName{Branch: "a", ID: "c0"}, What: change.StateEntry{State: "Editing", Seen: 5, Entered: change.OnlySeen{}}},
			{Change: change.ChangeName{Branch: "b", ID: "c1"}, What: change.CheckRun{Started: 1, Check: "lint", Transition: "edit", End: change.ShellKilled{Signal: 9}}},
			{Change: change.ChangeName{Branch: "a", ID: "c0"}, What: change.TokenUsage{Seen: 1, Attribution: change.Attribution{State: change.InUntoldState{}, Model: change.UnnamedModel{}, UsedBy: "agent"}}},
			{Change: change.ChangeName{Branch: "a", ID: "c0"}, What: change.DisputedFinding{ID: 1}},
			{Change: change.ChangeName{Branch: "a", ID: "c0"}, What: change.ThreadTrace{Thread: 1, Entry: change.CommentOutline{}}},
		}},
		{name: "when Append with changes of one branch and of one id then returns no error with those of the one asked for alone", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", pieces: []piece{
			{of: change.ChangeName{Branch: "a", ID: "c0"}, first: change.StateEntry{State: "Editing", Seen: 1, Entered: change.OnlySeen{}}},
			{of: change.ChangeName{Branch: "a", ID: "c1"}, first: change.StateEntry{State: "Editing", Seen: 2, Entered: change.OnlySeen{}}},
			{of: change.ChangeName{Branch: "b", ID: "c0"}, first: change.StateEntry{State: "Editing", Seen: 3, Entered: change.OnlySeen{}}},
			{of: change.ChangeName{Branch: "a", ID: "c0"}, first: change.StateEntry{State: "PR", Seen: 4, Entered: change.OnlySeen{}}},
		}, whose: change.CourseOf{Branch: "a", ID: "c0"}, want: []kept{
			{Change: change.ChangeName{Branch: "a", ID: "c0"}, What: change.StateEntry{State: "Editing", Seen: 1, Entered: change.OnlySeen{}}},
			{Change: change.ChangeName{Branch: "a", ID: "c0"}, What: change.StateEntry{State: "PR", Seen: 4, Entered: change.OnlySeen{}}},
		}},
		{name: "when Append with the same twice then returns no error with both kept", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", pieces: []piece{
			{first: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}}, {first: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}},
		}, whose: change.EveryChange{}, want: []kept{{What: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}}, {What: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}}}},
		{name: "when Append with a git directory whose path reads as a URI with options then returns no error with it kept there", driver: "sqlite3", scheme: "file", dir: "file:a?mode=ro#b%20c", path: "aoni/telemetry.db", pieces: []piece{
			{first: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}},
		}, whose: change.EveryChange{}, want: []kept{{What: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}}}},
		{name: "when Append with a database of an earlier aoni then returns no error with it kept beside what was there", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: []string{"CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO check_runs VALUES ('A1')"}, pieces: []piece{
			{first: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}},
		}, whose: change.EveryChange{}, want: []kept{{What: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}}}},
		{name: "when Append with a database left in the WAL mode then returns no error with it kept", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: []string{"PRAGMA journal_mode=WAL; CREATE TABLE other (id TEXT) STRICT"}, pieces: []piece{
			{first: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}},
		}, whose: change.EveryChange{}, want: []kept{{What: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			common := filepath.Join(t.TempDir(), tt.dir)
			path := filepath.Join(common, tt.path)
			for _, statements := range tt.before {
				if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
					t.Fatal(err)
				}
				db, err := sql.Open(tt.driver, (&url.URL{Scheme: tt.scheme, OmitHost: true, Path: path}).String())
				if err != nil {
					t.Fatal(err)
				}
				_, err = db.Exec(statements)
				if err := errors.Join(err, db.Close()); err != nil {
					t.Fatal(err)
				}
			}

			var appendErr error
			for _, piece := range tt.pieces {
				appendErr = errors.Join(appendErr, telemetry.Append(common, piece.of, piece.first, piece.rest...))
			}

			events, err := telemetry.Read(common, tt.whose)
			var got []kept
			ids := map[change.EventID]bool{}
			for _, event := range events {
				got = append(got, kept{Change: event.Change, What: event.What})
				ids[event.ID] = true
			}
			if appendErr != nil || err != nil || !reflect.DeepEqual(got, tt.want) || len(ids) != len(tt.want) {
				t.Errorf("got %v, %v, %+v with %d ids, want %+v", appendErr, err, got, len(ids), tt.want)
			}
		})
	}
}

func TestAppendJournal(t *testing.T) {
	tests := []struct {
		name   string
		driver string
		path   string
		before string
		asked  string
		want   string
	}{
		{name: "when Append with a database left in the WAL mode then returns no error with the database back on the rollback journal", driver: "sqlite3", path: "aoni/telemetry.db", before: "PRAGMA journal_mode=WAL; CREATE TABLE other (id TEXT) STRICT", asked: "PRAGMA journal_mode", want: "delete"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			common := t.TempDir()
			path := filepath.Join(common, tt.path)
			if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open(tt.driver, path)
			if err != nil {
				t.Fatal(err)
			}
			_, err = db.Exec(tt.before)
			if err := errors.Join(err, db.Close()); err != nil {
				t.Fatal(err)
			}

			appendErr := telemetry.Append(common, change.ChangeName{}, change.StateEntry{State: change.StateName(tt.name), Entered: change.OnlySeen{}})

			after, err := sql.Open(tt.driver, path)
			if err != nil {
				t.Fatal(err)
			}
			var got string
			err = errors.Join(after.QueryRow(tt.asked).Scan(&got), after.Close())
			if appendErr != nil || err != nil || got != tt.want {
				t.Errorf("got %v, %v, %s, want <nil>, <nil>, %s", appendErr, err, got, tt.want)
			}
		})
	}
}

func TestAppendRefused(t *testing.T) {
	tests := []struct {
		name     string
		driver   string
		dirs     []string
		files    map[string]string
		before   []string
		path     string
		first    change.Happening
		rest     []change.Happening
		root     string
		wantRead string
	}{
		{name: "when Append with a directory in the place of the database then returns an error", dirs: []string{"aoni/telemetry.db"}, first: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}, wantRead: "[] unable to open database file: is a directory"},
		{name: "when Append with a file that is no database then returns an error", dirs: []string{"aoni"}, files: map[string]string{"aoni/telemetry.db": "not a database"}, first: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}, wantRead: "[] file is not a database"},
		{name: "when Append with a file in the place of the directory of aoni then returns an error", files: map[string]string{"aoni": ""}, root: "<common>", first: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}, wantRead: "[] stat <common>/aoni/telemetry.db: not a directory"},
		{name: "when Append with an event the database refuses after another then returns an error with neither kept", driver: "sqlite3", dirs: []string{"aoni"}, path: "aoni/telemetry.db", before: []string{"CREATE TABLE events (place INTEGER PRIMARY KEY, id TEXT, branch TEXT, change BLOB, kind TEXT CHECK (kind <> 'check-run'), body TEXT) STRICT"}, first: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}, rest: []change.Happening{change.CheckRun{Transition: change.OnEdit, End: change.ShellExited{}}}, wantRead: "[] <nil>"},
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
			for _, before := range tt.before {
				db, err := sql.Open(tt.driver, filepath.Join(common, tt.path))
				if err != nil {
					t.Fatal(err)
				}
				_, err = db.Exec(before)
				if err := errors.Join(err, db.Close()); err != nil {
					t.Fatal(err)
				}
			}

			err := telemetry.Append(common, change.ChangeName{}, tt.first, tt.rest...)

			events, readErr := telemetry.Read(common, change.EveryChange{})
			if got := strings.ReplaceAll(fmt.Sprint(events, readErr), common, tt.root); err == nil || got != tt.wantRead {
				t.Errorf("got %v, read %s, want an error, read %s", err, got, tt.wantRead)
			}
		})
	}
}

func TestRead(t *testing.T) {
	tests := []struct {
		name    string
		driver  string
		path    string
		before  string
		whose   change.Whose
		want    []change.Event
		wantErr string
	}{
		{name: "when Read with a database nothing was written to yet then returns nothing leaving the file as it was", driver: "sqlite3", path: "aoni/telemetry.db", before: "SELECT 1", whose: change.EveryChange{}, want: []change.Event{}, wantErr: "<nil>"},
		{name: "when Read with a database of an earlier aoni then returns nothing leaving the file as it was", driver: "sqlite3", path: "aoni/telemetry.db", before: "CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY) STRICT", whose: change.CourseOf{ID: "c0"}, want: []change.Event{}, wantErr: "<nil>"},
		{name: "when Read with an event of no known kind after another then returns an error naming it with nothing read", driver: "sqlite3", path: "aoni/telemetry.db", before: `CREATE TABLE events (place INTEGER PRIMARY KEY, id TEXT, branch TEXT, change BLOB, kind TEXT, body TEXT) STRICT; INSERT INTO events (id, branch, change, kind, body) VALUES ('A1', 'a', x'c0', 'state-entry', '{"seen-at":"1970-01-01T00:00:00.000Z","state":"Editing"}'), ('B2', 'a', x'c0', 'tokens', '{}')`, whose: change.EveryChange{}, wantErr: `the telemetry is broken: the event "B2": "tokens" is no kind of what aoni records`},
		{name: "when Read with a broken run of a check beside the course of a change then returns the course", driver: "sqlite3", path: "aoni/telemetry.db", before: `CREATE TABLE events (place INTEGER PRIMARY KEY, id TEXT, branch TEXT, change BLOB, kind TEXT, body TEXT) STRICT; INSERT INTO events (id, branch, change, kind, body) VALUES ('A1', 'a', x'c0', 'check-run', 'broken'), ('B2', 'a', x'c0', 'state-entry', '{"seen-at":"1970-01-01T00:00:00.000Z","state":"Editing"}')`, whose: change.CourseOf{Branch: "a", ID: "c0"}, want: []change.Event{{ID: "B2", Change: change.ChangeName{Branch: "a", ID: "c0"}, What: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}}}, wantErr: "<nil>"},
		{name: "when Read with the latest of a broken event and a state then returns the state alone", driver: "sqlite3", path: "aoni/telemetry.db", before: `CREATE TABLE events (place INTEGER PRIMARY KEY, id TEXT, branch TEXT, change BLOB, kind TEXT, body TEXT) STRICT; INSERT INTO events (id, branch, change, kind, body) VALUES ('A1', 'a', x'c0', 'check-run', 'broken'), ('B2', 'a', x'c0', 'state-entry', '{"seen-at":"1970-01-01T00:00:00.000Z","state":"Editing"}')`, whose: change.LatestEvent{}, want: []change.Event{{ID: "B2", Change: change.ChangeName{Branch: "a", ID: "c0"}, What: change.StateEntry{State: "Editing", Entered: change.OnlySeen{}}}}, wantErr: "<nil>"},
		{name: "when Read with the latest of no event then returns nothing", driver: "sqlite3", path: "aoni/telemetry.db", before: "SELECT 1", whose: change.LatestEvent{}, want: []change.Event{}, wantErr: "<nil>"},
		{name: "when Read with an event without a change then returns an error with nothing read", driver: "sqlite3", path: "aoni/telemetry.db", before: "CREATE TABLE events (place INTEGER PRIMARY KEY, id TEXT, branch TEXT, change BLOB, kind TEXT, body TEXT) STRICT; INSERT INTO events (id) VALUES ('A1')", whose: change.EveryChange{}, wantErr: `the telemetry is broken: sql: Scan error on column index 1, name "branch": converting NULL to string is unsupported`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			common := t.TempDir()
			path := filepath.Join(common, tt.path)
			if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open(tt.driver, path)
			if err != nil {
				t.Fatal(err)
			}
			_, err = db.Exec(tt.before)
			if err := errors.Join(err, db.Close()); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			got, readErr := telemetry.Read(common, tt.whose)

			after, err := os.ReadFile(path)
			if err != nil || !reflect.DeepEqual(got, tt.want) || fmt.Sprint(readErr) != tt.wantErr || !bytes.Equal(after, before) {
				t.Errorf("got %+v, %v, file read %v, unchanged %v, want %+v, %s", got, readErr, err, bytes.Equal(after, before), tt.want, tt.wantErr)
			}
		})
	}
}

func TestReadWithoutDatabase(t *testing.T) {
	tests := []struct {
		name     string
		want     []change.Event
		wantLeft []os.DirEntry
	}{
		{name: "when Read with no database then returns nothing leaving none", wantLeft: []os.DirEntry{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			common := t.TempDir()

			got, err := telemetry.Read(common, change.EveryChange{})

			left, dirErr := os.ReadDir(common)
			if !reflect.DeepEqual(got, tt.want) || err != nil || !reflect.DeepEqual(left, tt.wantLeft) || dirErr != nil {
				t.Errorf("got %+v, %v, left %v, %v, want %+v, left %v", got, err, left, dirErr, tt.want, tt.wantLeft)
			}
		})
	}
}

func TestReadCourseLaws(t *testing.T) {
	tests := []struct {
		name  string
		scale float64
		what  []change.Happening
	}{
		{name: "when Read with the course of a change then returns what gives the same course as the events of every kind", scale: 0.2, what: []change.Happening{
			change.StateEntry{State: "Editing", Entered: change.OnlySeen{}},
			change.StateEntry{State: "PR", Entered: change.EnteredAt(1)},
			change.CheckRun{Transition: change.OnEdit, End: change.ShellExited{}},
			change.TokenUsage{Attribution: change.Attribution{State: change.InUntoldState{}, Model: change.UnnamedModel{}, UsedBy: change.UsedByAgent}},
			change.DisputedFinding{ID: 1},
			change.SettledFinding{Resolution: change.Resolution{ID: 1, Settlement: change.Accepted{}}},
			change.RecordedReview{Outline: change.ReviewOutline{Policies: change.UntoldPolicies{}}},
			change.ThreadTrace{Thread: 1, Entry: change.CommentOutline{}},
			change.WorkflowRun{CompleteAttempt: change.CompleteAttempt{AttemptID: change.AttemptID{Run: 1, Started: 1}, Workflow: "build", Event: "push", Conclusion: "success", Created: 1, Updated: 1}},
			change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Number: 1, Approval: change.ApprovedByHuman{}, Merging: change.MergeFound{}}},
			change.ProcessVersion{Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.Unlistable{}, Policies: change.FileDigests{"naming": change.Digest("3218acf57e578d8a")}}},
			change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Number: 1, Approval: change.ApprovedByHuman{}, Merging: change.MergeMade{Approvals: change.NoReviewers{}}}},
			change.WorkflowRun{CompleteAttempt: change.CompleteAttempt{AttemptID: change.AttemptID{Run: 2, Started: 1}, Workflow: "build", Event: "push", Conclusion: "success", Created: 1, Updated: 1}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			common := t.TempDir()
			property := func(branch string, first uint8, picks []uint8) bool {
				of := change.ChangeName{Branch: branch}
				rest := []change.Happening{}
				for _, pick := range picks {
					rest = append(rest, tt.what[int(pick)%len(tt.what)])
				}
				appendErr := telemetry.Append(common, of, tt.what[int(first)%len(tt.what)], rest...)
				all, allErr := telemetry.Read(common, change.EveryChange{})
				course, courseErr := telemetry.Read(common, change.CourseOf(of))
				return errors.Join(appendErr, allErr, courseErr) == nil && reflect.DeepEqual(change.ParseHistory(course).Courses[of], change.ParseHistory(all).Courses[of])
			}
			if err := quick.Check(property, &quick.Config{MaxCountScale: tt.scale}); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestAppendFromProcesses(t *testing.T) {
	tests := []struct {
		name      string
		variable  string
		setting   string
		arguments []string
		processes int
		each      int
		counted   string
		want      string
	}{
		{name: "when Append with processes seeing the same at the same time from the first event on then returns no error with every event kept and each thing seen told once", variable: "AONI_TEST_APPEND_INTO", setting: "AONI_TEST_APPEND_INTO=%s", arguments: []string{"-test.run=^TestAppendFromProcesses$"}, processes: 8, each: 50, counted: "%d runs, %d attempts", want: "400 runs, 50 attempts"},
	}
	for _, tt := range tests {
		if common, recording := os.LookupEnv(tt.variable); recording {
			recordOnce := change.RecordingOnce(telemetry.Read, telemetry.Append)
			for i := range tt.each {
				run := change.CheckRun{Started: change.Instant(i), Check: tt.name, Transition: change.OnEdit, End: change.ShellExited{}}
				attempt := change.CompleteAttempt{AttemptID: change.AttemptID{Run: change.RunID(tt.each - i), Started: change.Instant(tt.each)}, Workflow: change.WorkflowName(tt.name), Event: tt.name, Conclusion: tt.name, Created: change.Instant(tt.each), Updated: change.Instant(tt.each)}
				_, err := recordOnce(common, change.ChangeName{}, change.AttemptsSeen{Attempts: []change.CompleteAttempt{attempt}})
				if err := errors.Join(telemetry.Append(common, change.ChangeName{}, run), err); err != nil {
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

			events, err := telemetry.Read(common, change.EveryChange{})
			runs, attempts := []change.Record{}, []change.Record{}
			for _, record := range change.ParseHistory(events).Records {
				switch record.What.(type) {
				case change.CheckRun:
					runs = append(runs, record)
				case change.WorkflowRun:
					attempts = append(attempts, record)
				case change.StateEntry, change.TokenUsage, change.RecordedReview, change.SettledFinding, change.DisputedFinding, change.ThreadTrace, change.ChangeMerge, change.ProcessVersion:
				}
			}
			if got := fmt.Sprintf(tt.counted, len(runs), len(attempts)); err != nil || got != tt.want {
				t.Errorf("got %v, %s, want <nil>, %s", err, got, tt.want)
			}
		})
	}
}
