//go:build medium

package telemetry

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestRecordTokens(t *testing.T) {
	tests := []struct {
		name    string
		driver  string
		path    string
		before  string
		of      change.ChangeName
		reading change.TokenReading
		query   string
		want    string
		wantErr bool
	}{
		{name: "when RecordTokens with everything known then returns no error with it all in a row", driver: "sqlite3", path: "aoni/telemetry.db", before: `CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, state TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, entered_at_ms INTEGER, after_check_run INTEGER NOT NULL) STRICT;
INSERT INTO state_entries VALUES ('A1', 'a', 'c0', 'Editing', 3, 1, 0)`, of: change.ChangeName{Branch: "a", ID: "c0"}, reading: change.TokenReading{Seen: 9, Uses: []change.Use{
			{At: new(change.Instant(2)), Model: change.NamedModel{Name: "it's \"a\""}, UsedBy: "subagent", Tokens: change.Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, Parts: change.Parts{CacheCreation5m: new(change.Tally(0)), CacheCreation1h: new(change.Tally(2)), Thinking: new(change.Tally(3))}},
		}, Sightings: []change.Sighting{change.Found{State: change.Editing{}, Seen: 9}}}, query: "SELECT json_array(branch, change, seen_at_ms, state, model, used_by, input, cache_creation, cache_read, output, cache_creation_5m, cache_creation_1h, thinking, length(id) > 20) FROM token_usages", want: `["a","c0",9,"Editing","it's \"a\"","subagent",1,2,3,4,0,2,3,1]`},
		{name: "when RecordTokens with nothing known but the tokens in a repository without a database then returns no error with the rest null", driver: "sqlite3", path: "aoni/telemetry.db", of: change.ChangeName{Branch: "a", ID: "c0"}, reading: change.TokenReading{Uses: []change.Use{
			{Model: change.UnnamedModel{}, UsedBy: "agent", Tokens: change.Tokens{Output: 4}},
		}}, query: "SELECT json_array(state, model, output, cache_creation_5m, cache_creation_1h, thinking) FROM token_usages", want: "[null,null,4,null,null,null]"},
		{name: "when RecordTokens with states of other changes recorded then returns no error with no state", driver: "sqlite3", path: "aoni/telemetry.db", before: `CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, state TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, entered_at_ms INTEGER, after_check_run INTEGER NOT NULL) STRICT;
INSERT INTO state_entries VALUES ('A1', 'a', 'c1', 'Editing', 1, 1, 0), ('B2', 'b', 'c0', 'Editing', 1, 1, 0)`, of: change.ChangeName{Branch: "a", ID: "c0"}, reading: change.TokenReading{Uses: []change.Use{
			{At: new(change.Instant(2)), Model: change.UnnamedModel{}, UsedBy: "agent", Tokens: change.Tokens{Output: 4}},
		}, Sightings: []change.Sighting{change.Found{State: change.Editing{}, Seen: 9}}}, query: "SELECT json_array(state) FROM token_usages", want: "[null]"},
		{name: "when RecordTokens with the other kinds recorded before then returns no error with every row after the last of each", driver: "sqlite3", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO check_runs VALUES ('A1'), ('B2');
CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, state TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, entered_at_ms INTEGER, after_check_run INTEGER NOT NULL) STRICT;
INSERT INTO state_entries VALUES ('C3', 'b', 'c0', 'Editing', 1, 1, 0)`, reading: change.TokenReading{Uses: []change.Use{
			{Model: change.UnnamedModel{}, UsedBy: "agent"}, {Model: change.UnnamedModel{}, UsedBy: "subagent"},
		}}, query: "SELECT json_group_array(json_array(used_by, after_check_run, after_state_entry) ORDER BY rowid) || count(DISTINCT id) FROM token_usages", want: `[["agent",2,1],["subagent",2,1]]2`},
		{name: "when RecordTokens with a use the database refuses after another then returns an error with neither recorded", driver: "sqlite3", path: "aoni/telemetry.db", of: change.ChangeName{Branch: "a", ID: "c0"}, reading: change.TokenReading{Uses: []change.Use{
			{Model: change.UnnamedModel{}, UsedBy: "agent"}, {Model: change.UnnamedModel{}, UsedBy: "nobody"},
		}}, query: "SELECT count(*) FROM sqlite_schema", want: "0", wantErr: true},
		{name: "when RecordTokens with states that cannot be read then returns an error with nothing recorded", driver: "sqlite3", path: "aoni/telemetry.db", before: "CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY) STRICT", reading: change.TokenReading{Uses: []change.Use{
			{Model: change.UnnamedModel{}, UsedBy: "agent"},
		}}, query: "SELECT group_concat(name) FROM sqlite_schema WHERE sql IS NOT NULL", want: "state_entries", wantErr: true},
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

			recordErr := RecordTokens(common, tt.of, tt.reading)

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

func TestRecordTokensWithoutDatabase(t *testing.T) {
	tests := []struct {
		name  string
		dirs  []string
		files map[string]string
	}{
		{name: "when RecordTokens with a directory in the place of the database then returns an error", dirs: []string{"aoni/telemetry.db"}},
		{name: "when RecordTokens with a file that is no database then returns an error", dirs: []string{"aoni"}, files: map[string]string{"aoni/telemetry.db": "not a database"}},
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

			if err := RecordTokens(common, change.ChangeName{}, change.TokenReading{}); err == nil {
				t.Error("got no error, want one")
			}
		})
	}
}
