//go:build medium

package telemetry

import (
	"bytes"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestRead(t *testing.T) {
	tests := []struct {
		name   string
		driver string
		scheme string
		dir    string
		path   string
		before string
		want   change.LedgerRead
	}{
		{name: "when Read with runs recorded out of order then returns them oldest first with those of the same time as recorded", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (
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
INSERT INTO check_runs VALUES ('D4', 'b', 'c0', 2000, 'late', 'task', 'exit', 0, 5), ('C3', 'b', 'c0', 1000, 'same', 'task', 'signal', 9, 5), ('B2', 'b', 'c0', 1000, 'same', 'task', 'exit', 1, 5), ('A1', 'b', 'c0', 0, 'early', 'edit', 'exit', 0, 5)`, want: change.Present{Content: []byte(`[{"id":"A1","branch":"b","change":"D4","check_run":{"started_at_ms":0,"check_name":"early","transition":"edit","ended_by":"exit","code":0,"duration_ms":5}},{"id":"C3","branch":"b","change":"D4","check_run":{"started_at_ms":1000,"check_name":"same","transition":"task","ended_by":"signal","code":9,"duration_ms":5}},{"id":"B2","branch":"b","change":"D4","check_run":{"started_at_ms":1000,"check_name":"same","transition":"task","ended_by":"exit","code":1,"duration_ms":5}},{"id":"D4","branch":"b","change":"D4","check_run":{"started_at_ms":2000,"check_name":"late","transition":"task","ended_by":"exit","code":0,"duration_ms":5}}]`)}},
		{name: "when Read with states in a database without runs then returns them oldest first with the time of entry null when it is not known", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, state TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, entered_at_ms INTEGER, after_check_run INTEGER NOT NULL) STRICT;
INSERT INTO state_entries VALUES ('B2', 'b', 'c0', 'Editing', 2000, 2000, 0), ('A1', 'b', 'c0', 'PR', 1000, NULL, 0)`, want: change.Present{Content: []byte(`[{"id":"A1","branch":"b","change":"B2","state_entry":{"state":"PR","seen_at_ms":1000,"entered_at_ms":null}},{"id":"B2","branch":"b","change":"B2","state_entry":{"state":"Editing","seen_at_ms":2000,"entered_at_ms":2000}}]`)}},
		{name: "when Read with several changes then returns each named by the id of its first record", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, state TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, entered_at_ms INTEGER, after_check_run INTEGER NOT NULL) STRICT;
INSERT INTO state_entries VALUES ('C3', 'b', 'c0', 'Editing', 3000, NULL, 0), ('B2', 'b', 'c1', 'Editing', 2000, NULL, 0), ('A1', 'a', 'c0', 'Editing', 1000, NULL, 0), ('D4', 'b', 'c0', 'Editing', 0, NULL, 0)`, want: change.Present{Content: []byte(`[{"id":"D4","branch":"b","change":"C3","state_entry":{"state":"Editing","seen_at_ms":0,"entered_at_ms":null}},{"id":"A1","branch":"a","change":"A1","state_entry":{"state":"Editing","seen_at_ms":1000,"entered_at_ms":null}},{"id":"B2","branch":"b","change":"B2","state_entry":{"state":"Editing","seen_at_ms":2000,"entered_at_ms":null}},{"id":"C3","branch":"b","change":"C3","state_entry":{"state":"Editing","seen_at_ms":3000,"entered_at_ms":null}}]`)}},
		{name: "when Read with changes that start with a later kind then returns each named by the id of its first record", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE token_usages (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, state TEXT, model TEXT, used_by TEXT NOT NULL, input INTEGER NOT NULL, cache_creation INTEGER NOT NULL, cache_read INTEGER NOT NULL, output INTEGER NOT NULL, cache_creation_5m INTEGER, cache_creation_1h INTEGER, thinking INTEGER, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL) STRICT;
CREATE TABLE review_acts (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, recorded_at_ms INTEGER NOT NULL, review INTEGER NOT NULL, kind TEXT NOT NULL, policies TEXT, findings TEXT, finding INTEGER, resolution TEXT, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL) STRICT;
CREATE TABLE thread_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, recorded_at_ms INTEGER NOT NULL, review INTEGER NOT NULL, thread INTEGER NOT NULL, entry TEXT NOT NULL, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL, after_review_act INTEGER NOT NULL) STRICT;
CREATE TABLE workflow_runs (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, workflow TEXT NOT NULL, event TEXT NOT NULL, run INTEGER NOT NULL, conclusion TEXT NOT NULL, created_at_ms INTEGER NOT NULL, started_at_ms INTEGER NOT NULL, updated_at_ms INTEGER NOT NULL, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL, after_review_act INTEGER NOT NULL, after_thread_entry INTEGER NOT NULL) STRICT;
INSERT INTO workflow_runs VALUES ('F6', 'b', 'c2', 6000, 'build', 'push', 1, 'failure', 1, 2, 3, 0, 0, 0, 0, 0);
INSERT INTO thread_entries VALUES ('B2', 'b', 'c1', 2000, 0, 1, '{}', 0, 0, 0, 0), ('E5', 'b', 'c2', 5000, 0, 2, '{}', 0, 0, 0, 0);
INSERT INTO review_acts VALUES ('D4', 'b', 'c0', 4000, 0, 'dispute', NULL, NULL, 1, NULL, 0, 0, 0), ('A1', 'b', 'c1', 1000, 0, 'dispute', NULL, NULL, 2, NULL, 0, 0, 0);
INSERT INTO token_usages VALUES ('C3', 'b', 'c0', 3000, NULL, NULL, 'agent', 1, 2, 3, 4, NULL, NULL, NULL, 0, 0)`, want: change.Present{Content: []byte(`[{"id":"A1","branch":"b","change":"B2","finding_dispute":{"recorded_at_ms":1000,"review":0,"finding":2}},{"id":"B2","branch":"b","change":"B2","thread_entry":{"recorded_at_ms":2000,"review":0,"thread":1,"entry":{}}},{"id":"C3","branch":"b","change":"D4","token_usage":{"seen_at_ms":3000,"state":null,"model":null,"used_by":"agent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":null,"cache-creation-1h":null,"thinking":null}}},{"id":"D4","branch":"b","change":"D4","finding_dispute":{"recorded_at_ms":4000,"review":0,"finding":1}},{"id":"E5","branch":"b","change":"F6","thread_entry":{"recorded_at_ms":5000,"review":0,"thread":2,"entry":{}}},{"id":"F6","branch":"b","change":"F6","workflow_run":{"seen_at_ms":6000,"workflow":"build","event":"push","run":1,"conclusion":"failure","created_at_ms":1,"started_at_ms":2,"updated_at_ms":3}}]`)}},
		{name: "when Read with states recorded between runs of the same time then returns both kinds as recorded", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, started_at_ms INTEGER NOT NULL, check_name TEXT NOT NULL, transition TEXT NOT NULL, ended_by TEXT NOT NULL, code INTEGER NOT NULL, duration_ms INTEGER NOT NULL) STRICT;
CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, state TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, entered_at_ms INTEGER, after_check_run INTEGER NOT NULL) STRICT;
INSERT INTO check_runs VALUES ('Z1', 'b', 'c0', 1000, 'lint', 'edit', 'exit', 0, 5), ('X3', 'b', 'c0', 1000, 'lint', 'edit', 'exit', 0, 5);
INSERT INTO state_entries VALUES ('Y2', 'b', 'c0', 'Editing', 1000, NULL, 1), ('W4', 'b', 'c0', 'Stuck', 1000, 1000, 2), ('A0', 'b', 'c0', 'Scoping', 1000, 0, 0)`, want: change.Present{Content: []byte(`[{"id":"A0","branch":"b","change":"A0","state_entry":{"state":"Scoping","seen_at_ms":1000,"entered_at_ms":0}},{"id":"Z1","branch":"b","change":"A0","check_run":{"started_at_ms":1000,"check_name":"lint","transition":"edit","ended_by":"exit","code":0,"duration_ms":5}},{"id":"Y2","branch":"b","change":"A0","state_entry":{"state":"Editing","seen_at_ms":1000,"entered_at_ms":null}},{"id":"X3","branch":"b","change":"A0","check_run":{"started_at_ms":1000,"check_name":"lint","transition":"edit","ended_by":"exit","code":0,"duration_ms":5}},{"id":"W4","branch":"b","change":"A0","state_entry":{"state":"Stuck","seen_at_ms":1000,"entered_at_ms":1000}}]`)}},
		{name: "when Read with tokens in a database without the other kinds then returns them oldest first with what is not known null", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE token_usages (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, state TEXT, model TEXT, used_by TEXT NOT NULL, input INTEGER NOT NULL, cache_creation INTEGER NOT NULL, cache_read INTEGER NOT NULL, output INTEGER NOT NULL, cache_creation_5m INTEGER, cache_creation_1h INTEGER, thinking INTEGER, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL) STRICT;
INSERT INTO token_usages VALUES ('B2', 'b', 'c0', 2000, 'Editing', 'a', 'agent', 1, 2, 3, 4, 0, 2, 3, 0, 0), ('A1', 'b', 'c0', 1000, NULL, NULL, 'subagent', 1, 2, 3, 4, NULL, NULL, NULL, 0, 0)`, want: change.Present{Content: []byte(`[{"id":"A1","branch":"b","change":"B2","token_usage":{"seen_at_ms":1000,"state":null,"model":null,"used_by":"subagent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":null,"cache-creation-1h":null,"thinking":null}}},{"id":"B2","branch":"b","change":"B2","token_usage":{"seen_at_ms":2000,"state":"Editing","model":"a","used_by":"agent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":0,"cache-creation-1h":2,"thinking":3}}}]`)}},
		{name: "when Read with every kind recorded in turn at the same time then returns them as recorded", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, started_at_ms INTEGER NOT NULL, check_name TEXT NOT NULL, transition TEXT NOT NULL, ended_by TEXT NOT NULL, code INTEGER NOT NULL, duration_ms INTEGER NOT NULL) STRICT;
CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, state TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, entered_at_ms INTEGER, after_check_run INTEGER NOT NULL) STRICT;
CREATE TABLE token_usages (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, state TEXT, model TEXT, used_by TEXT NOT NULL, input INTEGER NOT NULL, cache_creation INTEGER NOT NULL, cache_read INTEGER NOT NULL, output INTEGER NOT NULL, cache_creation_5m INTEGER, cache_creation_1h INTEGER, thinking INTEGER, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL) STRICT;
INSERT INTO state_entries VALUES ('Z1', 'b', 'c0', 'Editing', 1000, NULL, 0), ('W4', 'b', 'c0', 'Stuck', 1000, 1000, 1);
INSERT INTO check_runs VALUES ('X3', 'b', 'c0', 1000, 'lint', 'task', 'exit', 0, 5);
INSERT INTO token_usages VALUES ('Y2', 'b', 'c0', 1000, NULL, NULL, 'agent', 1, 2, 3, 4, NULL, NULL, NULL, 0, 1), ('V5', 'b', 'c0', 1000, NULL, NULL, 'agent', 1, 2, 3, 4, NULL, NULL, NULL, 1, 2)`, want: change.Present{Content: []byte(`[{"id":"Z1","branch":"b","change":"Z1","state_entry":{"state":"Editing","seen_at_ms":1000,"entered_at_ms":null}},{"id":"Y2","branch":"b","change":"Z1","token_usage":{"seen_at_ms":1000,"state":null,"model":null,"used_by":"agent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":null,"cache-creation-1h":null,"thinking":null}}},{"id":"X3","branch":"b","change":"Z1","check_run":{"started_at_ms":1000,"check_name":"lint","transition":"task","ended_by":"exit","code":0,"duration_ms":5}},{"id":"W4","branch":"b","change":"Z1","state_entry":{"state":"Stuck","seen_at_ms":1000,"entered_at_ms":1000}},{"id":"V5","branch":"b","change":"Z1","token_usage":{"seen_at_ms":1000,"state":null,"model":null,"used_by":"agent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":null,"cache-creation-1h":null,"thinking":null}}}]`)}},
		{name: "when Read with the acts of reviews in a database without the other kinds then returns each kind oldest first with policies null when they are not known", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE review_acts (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, recorded_at_ms INTEGER NOT NULL, review INTEGER NOT NULL, kind TEXT NOT NULL, policies TEXT, findings TEXT, finding INTEGER, resolution TEXT, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL) STRICT;
INSERT INTO review_acts VALUES ('D4', 'b', 'c0', 4000, 1, 'review', '["tests"]', '[{"id":1,"severity":"must","policy":"tests"}]', NULL, NULL, 0, 0, 0), ('C3', 'b', 'c0', 3000, 0, 'dispute', NULL, NULL, 2, NULL, 0, 0, 0), ('B2', 'b', 'c0', 2000, 0, 'settlement', NULL, NULL, 1, 'accepted', 0, 0, 0), ('A1', 'b', 'c0', 1000, 0, 'review', NULL, '[]', NULL, NULL, 0, 0, 0)`, want: change.Present{Content: []byte(`[{"id":"A1","branch":"b","change":"D4","agent_review":{"recorded_at_ms":1000,"review":0,"policies":null,"findings":[]}},{"id":"B2","branch":"b","change":"D4","finding_settlement":{"recorded_at_ms":2000,"review":0,"finding":1,"resolution":"accepted"}},{"id":"C3","branch":"b","change":"D4","finding_dispute":{"recorded_at_ms":3000,"review":0,"finding":2}},{"id":"D4","branch":"b","change":"D4","agent_review":{"recorded_at_ms":4000,"review":1,"policies":["tests"],"findings":[{"id":1,"severity":"must","policy":"tests"}]}}]`)}},
		{name: "when Read with the acts of reviews recorded between the other kinds at the same time then returns them as recorded", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, started_at_ms INTEGER NOT NULL, check_name TEXT NOT NULL, transition TEXT NOT NULL, ended_by TEXT NOT NULL, code INTEGER NOT NULL, duration_ms INTEGER NOT NULL) STRICT;
CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, state TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, entered_at_ms INTEGER, after_check_run INTEGER NOT NULL) STRICT;
CREATE TABLE token_usages (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, state TEXT, model TEXT, used_by TEXT NOT NULL, input INTEGER NOT NULL, cache_creation INTEGER NOT NULL, cache_read INTEGER NOT NULL, output INTEGER NOT NULL, cache_creation_5m INTEGER, cache_creation_1h INTEGER, thinking INTEGER, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL) STRICT;
CREATE TABLE review_acts (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, recorded_at_ms INTEGER NOT NULL, review INTEGER NOT NULL, kind TEXT NOT NULL, policies TEXT, findings TEXT, finding INTEGER, resolution TEXT, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL) STRICT;
INSERT INTO review_acts VALUES ('Z1', 'b', 'c0', 1000, 0, 'dispute', NULL, NULL, 1, NULL, 0, 0, 0), ('X3', 'b', 'c0', 1000, 0, 'settlement', NULL, NULL, 1, 'declined', 0, 1, 0), ('W4', 'b', 'c0', 1000, 1, 'review', '[]', '[]', NULL, NULL, 0, 1, 0), ('U6', 'b', 'c0', 1000, 1, 'dispute', NULL, NULL, 1, NULL, 0, 1, 1), ('S8', 'b', 'c0', 1000, 1, 'dispute', NULL, NULL, 2, NULL, 1, 1, 1);
INSERT INTO state_entries VALUES ('Y2', 'b', 'c0', 'Editing', 1000, NULL, 0);
INSERT INTO token_usages VALUES ('V5', 'b', 'c0', 1000, NULL, NULL, 'agent', 1, 2, 3, 4, NULL, NULL, NULL, 0, 1);
INSERT INTO check_runs VALUES ('T7', 'b', 'c0', 1000, 'lint', 'task', 'exit', 0, 5)`, want: change.Present{Content: []byte(`[{"id":"Z1","branch":"b","change":"Z1","finding_dispute":{"recorded_at_ms":1000,"review":0,"finding":1}},{"id":"Y2","branch":"b","change":"Z1","state_entry":{"state":"Editing","seen_at_ms":1000,"entered_at_ms":null}},{"id":"X3","branch":"b","change":"Z1","finding_settlement":{"recorded_at_ms":1000,"review":0,"finding":1,"resolution":"declined"}},{"id":"W4","branch":"b","change":"Z1","agent_review":{"recorded_at_ms":1000,"review":1,"policies":[],"findings":[]}},{"id":"V5","branch":"b","change":"Z1","token_usage":{"seen_at_ms":1000,"state":null,"model":null,"used_by":"agent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":null,"cache-creation-1h":null,"thinking":null}}},{"id":"U6","branch":"b","change":"Z1","finding_dispute":{"recorded_at_ms":1000,"review":1,"finding":1}},{"id":"T7","branch":"b","change":"Z1","check_run":{"started_at_ms":1000,"check_name":"lint","transition":"task","ended_by":"exit","code":0,"duration_ms":5}},{"id":"S8","branch":"b","change":"Z1","finding_dispute":{"recorded_at_ms":1000,"review":1,"finding":2}}]`)}},
		{name: "when Read with the entries of threads in a database without the other kinds then returns them oldest first", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE thread_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, recorded_at_ms INTEGER NOT NULL, review INTEGER NOT NULL, thread INTEGER NOT NULL, entry TEXT NOT NULL, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL, after_review_act INTEGER NOT NULL) STRICT;
INSERT INTO thread_entries VALUES ('B2', 'b', 'c0', 2000, 1, 2, '{"entry":2,"kind":"reply","severity":"must","shift-right":true,"policy":"tests"}', 0, 0, 0, 0), ('A1', 'b', 'c0', 1000, 0, 1, '{"entry":1,"kind":"comment"}', 0, 0, 0, 0)`, want: change.Present{Content: []byte(`[{"id":"A1","branch":"b","change":"B2","thread_entry":{"recorded_at_ms":1000,"review":0,"thread":1,"entry":{"entry":1,"kind":"comment"}}},{"id":"B2","branch":"b","change":"B2","thread_entry":{"recorded_at_ms":2000,"review":1,"thread":2,"entry":{"entry":2,"kind":"reply","severity":"must","shift-right":true,"policy":"tests"}}}]`)}},
		{name: "when Read with the entries of threads recorded between the other kinds at the same time then returns them as recorded", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, started_at_ms INTEGER NOT NULL, check_name TEXT NOT NULL, transition TEXT NOT NULL, ended_by TEXT NOT NULL, code INTEGER NOT NULL, duration_ms INTEGER NOT NULL) STRICT;
CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, state TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, entered_at_ms INTEGER, after_check_run INTEGER NOT NULL) STRICT;
CREATE TABLE token_usages (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, state TEXT, model TEXT, used_by TEXT NOT NULL, input INTEGER NOT NULL, cache_creation INTEGER NOT NULL, cache_read INTEGER NOT NULL, output INTEGER NOT NULL, cache_creation_5m INTEGER, cache_creation_1h INTEGER, thinking INTEGER, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL) STRICT;
CREATE TABLE review_acts (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, recorded_at_ms INTEGER NOT NULL, review INTEGER NOT NULL, kind TEXT NOT NULL, policies TEXT, findings TEXT, finding INTEGER, resolution TEXT, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL) STRICT;
CREATE TABLE thread_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, recorded_at_ms INTEGER NOT NULL, review INTEGER NOT NULL, thread INTEGER NOT NULL, entry TEXT NOT NULL, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL, after_review_act INTEGER NOT NULL) STRICT;
INSERT INTO thread_entries VALUES ('Z1', 'b', 'c0', 1000, 0, 1, '{}', 0, 0, 0, 0), ('X3', 'b', 'c0', 1000, 0, 2, '{}', 0, 1, 0, 0), ('W4', 'b', 'c0', 1000, 0, 3, '{}', 0, 1, 0, 0), ('U6', 'b', 'c0', 1000, 0, 4, '{}', 0, 1, 0, 1), ('S8', 'b', 'c0', 1000, 0, 5, '{}', 0, 1, 1, 1), ('Q0', 'b', 'c0', 1000, 0, 6, '{}', 1, 1, 1, 1);
INSERT INTO state_entries VALUES ('Y2', 'b', 'c0', 'Editing', 1000, NULL, 0);
INSERT INTO review_acts VALUES ('V5', 'b', 'c0', 1000, 1, 'dispute', NULL, NULL, 1, NULL, 0, 1, 0);
INSERT INTO token_usages VALUES ('T7', 'b', 'c0', 1000, NULL, NULL, 'agent', 1, 2, 3, 4, NULL, NULL, NULL, 0, 1);
INSERT INTO check_runs VALUES ('R9', 'b', 'c0', 1000, 'lint', 'task', 'exit', 0, 5)`, want: change.Present{Content: []byte(`[{"id":"Z1","branch":"b","change":"Z1","thread_entry":{"recorded_at_ms":1000,"review":0,"thread":1,"entry":{}}},{"id":"Y2","branch":"b","change":"Z1","state_entry":{"state":"Editing","seen_at_ms":1000,"entered_at_ms":null}},{"id":"X3","branch":"b","change":"Z1","thread_entry":{"recorded_at_ms":1000,"review":0,"thread":2,"entry":{}}},{"id":"W4","branch":"b","change":"Z1","thread_entry":{"recorded_at_ms":1000,"review":0,"thread":3,"entry":{}}},{"id":"V5","branch":"b","change":"Z1","finding_dispute":{"recorded_at_ms":1000,"review":1,"finding":1}},{"id":"U6","branch":"b","change":"Z1","thread_entry":{"recorded_at_ms":1000,"review":0,"thread":4,"entry":{}}},{"id":"T7","branch":"b","change":"Z1","token_usage":{"seen_at_ms":1000,"state":null,"model":null,"used_by":"agent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":null,"cache-creation-1h":null,"thinking":null}}},{"id":"S8","branch":"b","change":"Z1","thread_entry":{"recorded_at_ms":1000,"review":0,"thread":5,"entry":{}}},{"id":"R9","branch":"b","change":"Z1","check_run":{"started_at_ms":1000,"check_name":"lint","transition":"task","ended_by":"exit","code":0,"duration_ms":5}},{"id":"Q0","branch":"b","change":"Z1","thread_entry":{"recorded_at_ms":1000,"review":0,"thread":6,"entry":{}}}]`)}},
		{name: "when Read with the runs of workflows in a database without the other kinds then returns them by when they were seen", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE workflow_runs (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, workflow TEXT NOT NULL, event TEXT NOT NULL, run INTEGER NOT NULL, conclusion TEXT NOT NULL, created_at_ms INTEGER NOT NULL, started_at_ms INTEGER NOT NULL, updated_at_ms INTEGER NOT NULL, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL, after_review_act INTEGER NOT NULL, after_thread_entry INTEGER NOT NULL) STRICT;
INSERT INTO workflow_runs VALUES ('B2', 'b', 'c0', 2000, 'build', 'push', 50000000001, 'failure', 1, 2, 3, 0, 0, 0, 0, 0), ('A1', 'b', 'c0', 1000, 'build', 'push', 2, 'failure', 1, 2, 3, 0, 0, 0, 0, 0)`, want: change.Present{Content: []byte(`[{"id":"A1","branch":"b","change":"B2","workflow_run":{"seen_at_ms":1000,"workflow":"build","event":"push","run":2,"conclusion":"failure","created_at_ms":1,"started_at_ms":2,"updated_at_ms":3}},{"id":"B2","branch":"b","change":"B2","workflow_run":{"seen_at_ms":2000,"workflow":"build","event":"push","run":50000000001,"conclusion":"failure","created_at_ms":1,"started_at_ms":2,"updated_at_ms":3}}]`)}},
		{name: "when Read with the runs of workflows recorded between the other kinds at the same time then returns them as recorded", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: `CREATE TABLE check_runs (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, started_at_ms INTEGER NOT NULL, check_name TEXT NOT NULL, transition TEXT NOT NULL, ended_by TEXT NOT NULL, code INTEGER NOT NULL, duration_ms INTEGER NOT NULL) STRICT;
CREATE TABLE state_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, state TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, entered_at_ms INTEGER, after_check_run INTEGER NOT NULL) STRICT;
CREATE TABLE token_usages (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, state TEXT, model TEXT, used_by TEXT NOT NULL, input INTEGER NOT NULL, cache_creation INTEGER NOT NULL, cache_read INTEGER NOT NULL, output INTEGER NOT NULL, cache_creation_5m INTEGER, cache_creation_1h INTEGER, thinking INTEGER, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL) STRICT;
CREATE TABLE review_acts (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, recorded_at_ms INTEGER NOT NULL, review INTEGER NOT NULL, kind TEXT NOT NULL, policies TEXT, findings TEXT, finding INTEGER, resolution TEXT, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL) STRICT;
CREATE TABLE thread_entries (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, recorded_at_ms INTEGER NOT NULL, review INTEGER NOT NULL, thread INTEGER NOT NULL, entry TEXT NOT NULL, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL, after_review_act INTEGER NOT NULL) STRICT;
CREATE TABLE workflow_runs (id TEXT NOT NULL PRIMARY KEY, branch TEXT NOT NULL, change TEXT NOT NULL, seen_at_ms INTEGER NOT NULL, workflow TEXT NOT NULL, event TEXT NOT NULL, run INTEGER NOT NULL, conclusion TEXT NOT NULL, created_at_ms INTEGER NOT NULL, started_at_ms INTEGER NOT NULL, updated_at_ms INTEGER NOT NULL, after_check_run INTEGER NOT NULL, after_state_entry INTEGER NOT NULL, after_token_usage INTEGER NOT NULL, after_review_act INTEGER NOT NULL, after_thread_entry INTEGER NOT NULL) STRICT;
INSERT INTO workflow_runs VALUES ('Z1', 'b', 'c0', 1000, 'build', 'push', 1, 'failure', 1, 2, 3, 0, 0, 0, 0, 0), ('X3', 'b', 'c0', 1000, 'build', 'push', 2, 'failure', 1, 2, 3, 0, 1, 0, 0, 0), ('W4', 'b', 'c0', 1000, 'build', 'push', 3, 'failure', 1, 2, 3, 0, 1, 0, 0, 0), ('U6', 'b', 'c0', 1000, 'build', 'push', 4, 'failure', 1, 2, 3, 0, 1, 1, 0, 0), ('S8', 'b', 'c0', 1000, 'build', 'push', 5, 'failure', 1, 2, 3, 0, 1, 1, 1, 0), ('Q0', 'b', 'c0', 1000, 'build', 'push', 6, 'failure', 1, 2, 3, 0, 1, 1, 1, 1), ('O2', 'b', 'c0', 1000, 'build', 'push', 7, 'failure', 1, 2, 3, 1, 1, 1, 1, 1);
INSERT INTO state_entries VALUES ('Y2', 'b', 'c0', 'Editing', 1000, NULL, 0);
INSERT INTO token_usages VALUES ('V5', 'b', 'c0', 1000, NULL, NULL, 'agent', 1, 2, 3, 4, NULL, NULL, NULL, 0, 1);
INSERT INTO review_acts VALUES ('T7', 'b', 'c0', 1000, 1, 'dispute', NULL, NULL, 1, NULL, 0, 1, 1);
INSERT INTO thread_entries VALUES ('R9', 'b', 'c0', 1000, 0, 1, '{}', 0, 1, 1, 1);
INSERT INTO check_runs VALUES ('P1', 'b', 'c0', 1000, 'lint', 'task', 'exit', 0, 5)`, want: change.Present{Content: []byte(`[{"id":"Z1","branch":"b","change":"Z1","workflow_run":{"seen_at_ms":1000,"workflow":"build","event":"push","run":1,"conclusion":"failure","created_at_ms":1,"started_at_ms":2,"updated_at_ms":3}},{"id":"Y2","branch":"b","change":"Z1","state_entry":{"state":"Editing","seen_at_ms":1000,"entered_at_ms":null}},{"id":"X3","branch":"b","change":"Z1","workflow_run":{"seen_at_ms":1000,"workflow":"build","event":"push","run":2,"conclusion":"failure","created_at_ms":1,"started_at_ms":2,"updated_at_ms":3}},{"id":"W4","branch":"b","change":"Z1","workflow_run":{"seen_at_ms":1000,"workflow":"build","event":"push","run":3,"conclusion":"failure","created_at_ms":1,"started_at_ms":2,"updated_at_ms":3}},{"id":"V5","branch":"b","change":"Z1","token_usage":{"seen_at_ms":1000,"state":null,"model":null,"used_by":"agent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":null,"cache-creation-1h":null,"thinking":null}}},{"id":"U6","branch":"b","change":"Z1","workflow_run":{"seen_at_ms":1000,"workflow":"build","event":"push","run":4,"conclusion":"failure","created_at_ms":1,"started_at_ms":2,"updated_at_ms":3}},{"id":"T7","branch":"b","change":"Z1","finding_dispute":{"recorded_at_ms":1000,"review":1,"finding":1}},{"id":"S8","branch":"b","change":"Z1","workflow_run":{"seen_at_ms":1000,"workflow":"build","event":"push","run":5,"conclusion":"failure","created_at_ms":1,"started_at_ms":2,"updated_at_ms":3}},{"id":"R9","branch":"b","change":"Z1","thread_entry":{"recorded_at_ms":1000,"review":0,"thread":1,"entry":{}}},{"id":"Q0","branch":"b","change":"Z1","workflow_run":{"seen_at_ms":1000,"workflow":"build","event":"push","run":6,"conclusion":"failure","created_at_ms":1,"started_at_ms":2,"updated_at_ms":3}},{"id":"P1","branch":"b","change":"Z1","check_run":{"started_at_ms":1000,"check_name":"lint","transition":"task","ended_by":"exit","code":0,"duration_ms":5}},{"id":"O2","branch":"b","change":"Z1","workflow_run":{"seen_at_ms":1000,"workflow":"build","event":"push","run":7,"conclusion":"failure","created_at_ms":1,"started_at_ms":2,"updated_at_ms":3}}]`)}},
		{name: "when Read with a database nothing was written to yet then returns no row leaving the file as it was", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: "SELECT 1", want: change.Present{Content: []byte("[]")}},
		{name: "when Read with a database holding another kind of record alone then returns no row leaving the file as it was", driver: "sqlite3", scheme: "file", dir: ".git", path: "aoni/telemetry.db", before: "CREATE TABLE tokens (id TEXT NOT NULL PRIMARY KEY) STRICT; INSERT INTO tokens VALUES ('A1')", want: change.Present{Content: []byte("[]")}},
		{name: "when Read with a git directory whose path reads as a URI with options then returns no row leaving the file as it was", driver: "sqlite3", scheme: "file", dir: "file:a?mode=ro#b%20c", path: "aoni/telemetry.db", before: "CREATE TABLE tokens (id TEXT NOT NULL PRIMARY KEY) STRICT", want: change.Present{Content: []byte("[]")}},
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

			got := Read(common)

			after, err := os.ReadFile(path)
			if err != nil || !reflect.DeepEqual(got, tt.want) || !bytes.Equal(after, before) {
				t.Errorf("got %s, file read %v, unchanged %v, want %s, <nil>, true", got, err, bytes.Equal(after, before), tt.want)
			}
		})
	}
}

func TestReadWithoutDatabase(t *testing.T) {
	tests := []struct {
		name  string
		dirs  []string
		files map[string]string
		act   func(common string) any
		want  any
	}{
		{name: "when Read with no database then returns Absent leaving none", act: func(common string) any {
			return []any{Read(common), Read(common)}
		}, want: []any{change.Absent{}, change.Absent{}}},
		{name: "when Read with a directory in the place of the database then returns Unreadable", dirs: []string{"aoni/telemetry.db"}, act: func(common string) any {
			return reflect.TypeOf(Read(common))
		}, want: reflect.TypeOf(change.Unreadable{})},
		{name: "when Read with a file that is no database then returns Unreadable with the reason once", dirs: []string{"aoni"}, files: map[string]string{"aoni/telemetry.db": "not a database"}, act: func(common string) any {
			read := Read(common)
			return []any{reflect.TypeOf(read), fmt.Sprint(read)}
		}, want: []any{reflect.TypeOf(change.Unreadable{}), "{file is not a database}"}},
		{name: "when Read with a file in the place of the directory of aoni then returns Unreadable", files: map[string]string{"aoni": ""}, act: func(common string) any {
			return reflect.TypeOf(Read(common))
		}, want: reflect.TypeOf(change.Unreadable{})},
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
