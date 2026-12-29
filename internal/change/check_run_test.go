//go:build small

package change

import (
	"encoding/json"
	"errors"
	"reflect"
	"syscall"
	"testing"
	"testing/quick"
	"time"
)

func TestParseCheckRun(t *testing.T) {
	tests := []struct {
		name   string
		exited Exited
		want   ShellEnd
	}{
		{name: "when ParseCheckRun with a shell that exited 0 then returns the exit 0", exited: Exited{end: ShellExited{Code: 0}}, want: ShellExited{Code: 0}},
		{name: "when ParseCheckRun with a shell that exited 127 then returns the exit 127", exited: Exited{Code: 127, end: ShellExited{Code: 127}}, want: ShellExited{Code: 127}},
		{name: "when ParseCheckRun with a shell killed by a signal then returns the signal", exited: Exited{Code: -1, end: ShellKilled{Signal: syscall.SIGKILL}}, want: ShellKilled{Signal: syscall.SIGKILL}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(of ChangeName, check string, transition Transition, started int64, took time.Duration) bool {
				tt.exited.Started, tt.exited.Took = time.UnixMilli(started), took
				got := ParseCheckRun(of, check, transition, tt.exited)
				return got == CheckRun{Change: of, Started: time.UnixMilli(started), Check: check, Transition: transition, End: tt.want, Took: took}
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseCheckRuns(t *testing.T) {
	tests := []struct {
		name    string
		read    LedgerRead
		want    []string
		wantErr bool
	}{
		{name: "when ParseCheckRuns with no database then returns no record", read: Absent{}, want: []string{}, wantErr: false},
		{name: "when ParseCheckRuns with a database that cannot be read then returns an error", read: Unreadable{Err: errors.New("disk failure")}, want: []string{}, wantErr: true},
		{name: "when ParseCheckRuns with nothing read then returns an error", read: nil, want: []string{}, wantErr: true},
		{name: "when ParseCheckRuns with no row then returns no record", read: Present{Content: []byte(`[]`)}, want: []string{}, wantErr: false},
		{name: "when ParseCheckRuns with a row that ended by an exit then returns its record", read: Present{Content: []byte(`[{"id":"A1","branch":"add-greeting","change":"c0","started_at_ms":1798506123456,"check_name":"lint","transition":"edit","ended_by":"exit","code":0,"duration_ms":12}]`)}, want: []string{`{"id":"A1","type":"check-run","change":{"branch":"add-greeting","id":"c0"},"started-at":"2026-12-29T01:02:03.456Z","check":"lint","transition":"edit","outcome":{"exit":0},"duration-ms":12}`}, wantErr: false},
		{name: "when ParseCheckRuns with a row that ended by a signal at a whole second then returns its record with the time to the millisecond", read: Present{Content: []byte(`[{"id":"A1","branch":"add-greeting","change":"c0","started_at_ms":1798506123000,"check_name":"lint","transition":"task","ended_by":"signal","code":9,"duration_ms":0}]`)}, want: []string{`{"id":"A1","type":"check-run","change":{"branch":"add-greeting","id":"c0"},"started-at":"2026-12-29T01:02:03.000Z","check":"lint","transition":"task","outcome":{"signal":9},"duration-ms":0}`}, wantErr: false},
		{name: "when ParseCheckRuns with two rows then returns their records in the order of the rows", read: Present{Content: []byte(`[{"id":"B2","ended_by":"exit","code":1},{"id":"A1","ended_by":"exit","code":0}]`)}, want: []string{`{"id":"B2","type":"check-run","change":{"branch":"","id":""},"started-at":"1970-01-01T00:00:00.000Z","check":"","transition":"","outcome":{"exit":1},"duration-ms":0}`, `{"id":"A1","type":"check-run","change":{"branch":"","id":""},"started-at":"1970-01-01T00:00:00.000Z","check":"","transition":"","outcome":{"exit":0},"duration-ms":0}`}, wantErr: false},
		{name: "when ParseCheckRuns with a row that ended by an unknown word then returns an error with no record of the rows before it", read: Present{Content: []byte(`[{"id":"B2","ended_by":"exit","code":0},{"id":"A1","ended_by":"timeout","code":5}]`)}, want: []string{}, wantErr: true},
		{name: "when ParseCheckRuns with a row that does not say how it ended then returns an error", read: Present{Content: []byte(`[{"id":"A1"}]`)}, want: []string{}, wantErr: true},
		{name: "when ParseCheckRuns with no list then returns an error", read: Present{Content: []byte(`{}`)}, want: []string{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			records, err := ParseCheckRuns(tt.read)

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
