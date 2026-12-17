//go:build small

package change

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseDisputeProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseDispute with a reason that is not blank then returns the dispute of the reason", property: func(reason string) bool {
			input, err := json.Marshal(map[string]string{"reason": "r" + reason})
			if err != nil {
				return false
			}
			got, err := ParseDispute(input)
			return err == nil && got == Dispute{Reason: Word("r" + reason)}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseDispute(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Dispute
		wantErr string
	}{
		{name: "when ParseDispute with a reason then returns the dispute", input: `{"reason": "greet parses the name"}`, want: Dispute{Reason: "greet parses the name"}, wantErr: `<nil>`},
		{name: "when ParseDispute with no input then returns an error", input: ``, wantErr: `the dispute is not one JSON object: `},
		{name: "when ParseDispute with input that is not JSON then returns an error", input: `reason: r`, wantErr: `the dispute is not one JSON object: `},
		{name: "when ParseDispute with a JSON list then returns an error", input: `["r"]`, wantErr: `the dispute is not one JSON object: `},
		{name: "when ParseDispute with null then returns an error", input: `null`, wantErr: `the dispute is not one JSON object: null`},
		{name: "when ParseDispute with no reason then returns an error naming it", input: `{}`, wantErr: `the dispute lacks "reason"`},
		{name: "when ParseDispute with an empty reason then returns an error naming it", input: `{"reason": ""}`, wantErr: `reason is empty, null or only white space`},
		{name: "when ParseDispute with a reason of white space then returns an error naming it", input: `{"reason": " 　 "}`, wantErr: `reason is empty, null or only white space`},
		{name: "when ParseDispute with a reason that is not a string then returns an error naming it", input: `{"reason": 1}`, wantErr: `reason is of the wrong type: `},
		{name: "when ParseDispute with an unknown key then returns an error naming it", input: `{"reason": "r", "fix": "f"}`, wantErr: `fix is not a field of a dispute`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDispute([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
