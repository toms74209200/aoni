//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestMarshalText(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  string
	}{
		{name: "when MarshalText with Scoping then returns its name", state: Scoping{}, want: "Scoping"},
		{name: "when MarshalText with Editing then returns its name", state: Editing{}, want: "Editing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.state.MarshalText()

			if err != nil || string(got) != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestParseState(t *testing.T) {
	tests := []struct {
		name    string
		read    LedgerRead
		want    State
		wantErr error
	}{
		{name: "when ParseState with no ledger then returns Scoping", read: Absent{}, want: Scoping{}},
		{name: "when ParseState with recorded decisions then returns Editing", read: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, want: Editing{}},
		{name: "when ParseState with a ledger that cannot be read then returns the error", read: Unreadable{Err: errors.New("permission denied")}, wantErr: errors.New("cannot read the ledger: permission denied")},
		{name: "when ParseState with a ledger holding no valid decisions then returns an error", read: Present{Content: []byte(`{}`)}, wantErr: errors.New("the ledger is broken: the decisions lack \"approach\"")},
		{name: "when ParseState with no read then returns an error", read: nil, wantErr: errors.New("the ledger was not read: <nil>")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseState(tt.read)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
