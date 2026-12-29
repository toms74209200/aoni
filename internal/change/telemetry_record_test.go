//go:build small

package change

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func TestParseTelemetryRecords(t *testing.T) {
	tests := []struct {
		name    string
		read    LedgerRead
		want    []string
		wantErr bool
	}{
		{name: "when ParseTelemetryRecords with no database then returns no record", read: Absent{}, want: []string{}, wantErr: false},
		{name: "when ParseTelemetryRecords with a database that cannot be read then returns an error", read: Unreadable{Err: errors.New("disk failure")}, want: []string{}, wantErr: true},
		{name: "when ParseTelemetryRecords with nothing read then returns an error", read: nil, want: []string{}, wantErr: true},
		{name: "when ParseTelemetryRecords with no row then returns no record", read: Present{Content: []byte(`[]`)}, want: []string{}, wantErr: false},
		{name: "when ParseTelemetryRecords with a row that ended by an exit then returns its record", read: Present{Content: []byte(`[{"id":"A1","branch":"add-greeting","change":"c0","check_run":{"started_at_ms":1798506123456,"check_name":"lint","transition":"edit","ended_by":"exit","code":0,"duration_ms":12}}]`)}, want: []string{`{"id":"A1","type":"check-run","change":{"branch":"add-greeting","id":"c0"},"started-at":"2026-12-29T01:02:03.456Z","check":"lint","transition":"edit","outcome":{"exit":0},"duration-ms":12}`}, wantErr: false},
		{name: "when ParseTelemetryRecords with a row that ended by a signal at a whole second then returns its record with the time to the millisecond", read: Present{Content: []byte(`[{"id":"A1","branch":"add-greeting","change":"c0","check_run":{"started_at_ms":1798506123000,"check_name":"lint","transition":"task","ended_by":"signal","code":9,"duration_ms":0}}]`)}, want: []string{`{"id":"A1","type":"check-run","change":{"branch":"add-greeting","id":"c0"},"started-at":"2026-12-29T01:02:03.000Z","check":"lint","transition":"task","outcome":{"signal":9},"duration-ms":0}`}, wantErr: false},
		{name: "when ParseTelemetryRecords with two rows then returns their records in the order of the rows", read: Present{Content: []byte(`[{"id":"B2","check_run":{"ended_by":"exit","code":1}},{"id":"A1","check_run":{"ended_by":"exit","code":0}}]`)}, want: []string{`{"id":"B2","type":"check-run","change":{"branch":"","id":""},"started-at":"1970-01-01T00:00:00.000Z","check":"","transition":"","outcome":{"exit":1},"duration-ms":0}`, `{"id":"A1","type":"check-run","change":{"branch":"","id":""},"started-at":"1970-01-01T00:00:00.000Z","check":"","transition":"","outcome":{"exit":0},"duration-ms":0}`}, wantErr: false},
		{name: "when ParseTelemetryRecords with a row that ended by an unknown word then returns an error with no record of the rows before it", read: Present{Content: []byte(`[{"id":"B2","check_run":{"ended_by":"exit","code":0}},{"id":"A1","check_run":{"ended_by":"timeout","code":5}}]`)}, want: []string{}, wantErr: true},
		{name: "when ParseTelemetryRecords with a row that does not say how it ended then returns an error", read: Present{Content: []byte(`[{"id":"A1","check_run":{}}]`)}, want: []string{}, wantErr: true},
		{name: "when ParseTelemetryRecords with a row of a state entered at a known time then returns its record with both times to the millisecond", read: Present{Content: []byte(`[{"id":"A1","branch":"add-greeting","change":"c0","state_entry":{"state":"Editing","seen_at_ms":1798506123456,"entered_at_ms":1798506123000}}]`)}, want: []string{`{"id":"A1","type":"state-entry","change":{"branch":"add-greeting","id":"c0"},"state":"Editing","seen-at":"2026-12-29T01:02:03.456Z","entered-at":"2026-12-29T01:02:03.000Z"}`}, wantErr: false},
		{name: "when ParseTelemetryRecords with a row of a state entered at an unknown time then returns its record without that time", read: Present{Content: []byte(`[{"id":"A1","branch":"add-greeting","change":"c0","state_entry":{"state":"Merged","seen_at_ms":0,"entered_at_ms":null}}]`)}, want: []string{`{"id":"A1","type":"state-entry","change":{"branch":"add-greeting","id":"c0"},"state":"Merged","seen-at":"1970-01-01T00:00:00.000Z"}`}, wantErr: false},
		{name: "when ParseTelemetryRecords with rows of both kinds then returns their records in the order of the rows", read: Present{Content: []byte(`[{"id":"B2","state_entry":{"state":"Editing"}},{"id":"A1","check_run":{"ended_by":"exit"}},{"id":"C3","state_entry":{"state":"Stuck"}}]`)}, want: []string{`{"id":"B2","type":"state-entry","change":{"branch":"","id":""},"state":"Editing","seen-at":"1970-01-01T00:00:00.000Z"}`, `{"id":"A1","type":"check-run","change":{"branch":"","id":""},"started-at":"1970-01-01T00:00:00.000Z","check":"","transition":"","outcome":{"exit":0},"duration-ms":0}`, `{"id":"C3","type":"state-entry","change":{"branch":"","id":""},"state":"Stuck","seen-at":"1970-01-01T00:00:00.000Z"}`}, wantErr: false},
		{name: "when ParseTelemetryRecords with a row of tokens with all it can tell then returns its record", read: Present{Content: []byte(`[{"id":"A1","branch":"add-greeting","change":"c0","token_usage":{"seen_at_ms":1798506123456,"state":"AgentReview","model":"claude-opus-4-5","used_by":"subagent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":0,"cache-creation-1h":2,"thinking":3}}}]`)}, want: []string{`{"id":"A1","type":"token-usage","change":{"branch":"add-greeting","id":"c0"},"seen-at":"2026-12-29T01:02:03.456Z","state":"AgentReview","model":"claude-opus-4-5","used-by":"subagent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":0,"cache-creation-1h":2,"thinking":3}}`}, wantErr: false},
		{name: "when ParseTelemetryRecords with a row of tokens whose state, model and parts are not known then returns its record without them", read: Present{Content: []byte(`[{"id":"A1","token_usage":{"state":null,"model":null,"used_by":"agent","tokens":{"input":1},"parts":{"cache-creation-5m":null,"cache-creation-1h":null,"thinking":null}}}]`)}, want: []string{`{"id":"A1","type":"token-usage","change":{"branch":"","id":""},"seen-at":"1970-01-01T00:00:00.000Z","used-by":"agent","tokens":{"input":1,"cache-creation":0,"cache-read":0,"output":0}}`}, wantErr: false},
		{name: "when ParseTelemetryRecords with a row of tokens that tells one part then returns its record with that part alone", read: Present{Content: []byte(`[{"id":"A1","token_usage":{"used_by":"agent","tokens":{"input":1},"parts":{"cache-creation-5m":null,"thinking":0}}}]`)}, want: []string{`{"id":"A1","type":"token-usage","change":{"branch":"","id":""},"seen-at":"1970-01-01T00:00:00.000Z","used-by":"agent","tokens":{"input":1,"cache-creation":0,"cache-read":0,"output":0},"parts":{"thinking":0}}`}, wantErr: false},
		{name: "when ParseTelemetryRecords with a row of tokens used by an unknown word then returns an error with no record of the rows before it", read: Present{Content: []byte(`[{"id":"B2","token_usage":{"used_by":"agent","tokens":{"input":1}}},{"id":"A1","token_usage":{"used_by":"nobody","tokens":{"input":1}}}]`)}, want: []string{}, wantErr: true},
		{name: "when ParseTelemetryRecords with a row of tokens that does not say who used them then returns an error", read: Present{Content: []byte(`[{"id":"A1","token_usage":{"tokens":{"input":1}}}]`)}, want: []string{}, wantErr: true},
		{name: "when ParseTelemetryRecords with a row of no known kind then returns an error with no record of the rows before it", read: Present{Content: []byte(`[{"id":"B2","state_entry":{"state":"Editing"}},{"id":"A1","tokens":{}}]`)}, want: []string{}, wantErr: true},
		{name: "when ParseTelemetryRecords with no list then returns an error", read: Present{Content: []byte(`{}`)}, want: []string{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			records, err := ParseTelemetryRecords(tt.read)

			got := []string{}
			for _, record := range records {
				line, err := json.Marshal(record)
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, string(line))
			}
			if !reflect.DeepEqual(got, tt.want) || (err != nil) != tt.wantErr {
				t.Errorf("got %q, %v, want %q, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
