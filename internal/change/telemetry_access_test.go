//go:build small

package change

import (
	"errors"
	"io/fs"
	"reflect"
	"testing"
)

func TestParseTelemetryRead(t *testing.T) {
	tests := []struct {
		name     string
		found    error
		database string
		openErr  error
		content  []byte
		readErr  error
		want     LedgerRead
		wantRead []string
	}{
		{name: "when ParseTelemetryRead with no database then returns Absent opening none", found: &fs.PathError{Op: "stat", Path: "telemetry.db", Err: fs.ErrNotExist}, want: Absent{}},
		{name: "when ParseTelemetryRead with a database that cannot be looked for then returns Unreadable opening none", found: errors.New("not a directory"), want: Unreadable{Err: errors.New("not a directory")}},
		{name: "when ParseTelemetryRead with a database that cannot be opened then returns Unreadable reading no handle", openErr: errors.New("no connector"), want: Unreadable{Err: errors.New("no connector")}},
		{name: "when ParseTelemetryRead with a database that fails as it is read then returns Unreadable without what was read", database: "db", content: []byte("[]"), readErr: errors.New("database is locked"), want: Unreadable{Err: errors.New("database is locked")}, wantRead: []string{"db"}},
		{name: "when ParseTelemetryRead with a database that is read then returns Present with what it holds", database: "db", content: []byte("[1]"), want: Present{Content: []byte("[1]")}, wantRead: []string{"db"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var read []string

			got := ParseTelemetryRead(tt.found, func() (string, error) {
				return tt.database, tt.openErr
			}, func(database string) ([]byte, error) {
				read = append(read, database)
				return tt.content, tt.readErr
			})

			if !reflect.DeepEqual(got, tt.want) || !reflect.DeepEqual(read, tt.wantRead) {
				t.Errorf("got %v reading %q, want %v reading %q", got, read, tt.want, tt.wantRead)
			}
		})
	}
}
