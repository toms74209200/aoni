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

func TestParseQuestionProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseQuestion with every part given then returns them", property: func(decision, alternatives, tradeoffs string, first rune) bool {
			want := Question{Decision: Word("w" + string(first) + decision), Alternatives: Word("w" + string(first) + alternatives), Tradeoffs: Word("w" + string(first) + tradeoffs)}
			input, err := json.Marshal(map[string]string{"decision": string(want.Decision), "alternatives": string(want.Alternatives), "tradeoffs": string(want.Tradeoffs)})
			if err != nil {
				return false
			}
			got, err := ParseQuestion(input)
			return err == nil && got == want
		}},
		{name: "when ParseQuestion with a key outside the three then returns an error naming it", property: func(first rune, rest string) bool {
			key := "x" + string(first) + rest
			input, err := json.Marshal(map[string]string{"decision": "d", "alternatives": "a", "tradeoffs": "t", key: "v"})
			if err != nil {
				return false
			}
			_, err = ParseQuestion(input)
			return fmt.Sprint(err) == fmt.Sprintf("the question holds the unknown key %q", key)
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

func TestParseQuestion(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Question
		wantErr string
	}{
		{name: "when ParseQuestion with every part given then returns them", input: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, want: Question{Decision: "d", Alternatives: "a", Tradeoffs: "t"}, wantErr: `<nil>`},
		{name: "when ParseQuestion with no input then returns an error", input: ``, wantErr: `the question is not one JSON object: `},
		{name: "when ParseQuestion with input that is not JSON then returns an error", input: `decision: d`, wantErr: `the question is not one JSON object: `},
		{name: "when ParseQuestion with a JSON array then returns an error", input: `[{"decision": "d", "alternatives": "a", "tradeoffs": "t"}]`, wantErr: `the question is not one JSON object: `},
		{name: "when ParseQuestion with JSON null then returns an error", input: `null`, wantErr: `the question is not one JSON object: null`},
		{name: "when ParseQuestion with no decision then returns an error naming it", input: `{"alternatives": "a", "tradeoffs": "t"}`, wantErr: `the question lacks "decision"`},
		{name: "when ParseQuestion with no alternatives then returns an error naming it", input: `{"decision": "d", "tradeoffs": "t"}`, wantErr: `the question lacks "alternatives"`},
		{name: "when ParseQuestion with no tradeoffs then returns an error naming it", input: `{"decision": "d", "alternatives": "a"}`, wantErr: `the question lacks "tradeoffs"`},
		{name: "when ParseQuestion with a key differing only in case then returns an error naming it", input: `{"Decision": "d", "alternatives": "a", "tradeoffs": "t"}`, wantErr: `the question holds the unknown key "Decision"`},
		{name: "when ParseQuestion with an empty decision then returns an error naming it", input: `{"decision": "", "alternatives": "a", "tradeoffs": "t"}`, wantErr: `the "decision" of the question is empty, null or only white space`},
		{name: "when ParseQuestion with an empty alternatives then returns an error naming it", input: `{"decision": "d", "alternatives": "", "tradeoffs": "t"}`, wantErr: `the "alternatives" of the question is empty, null or only white space`},
		{name: "when ParseQuestion with a null tradeoffs then returns an error naming it", input: `{"decision": "d", "alternatives": "a", "tradeoffs": null}`, wantErr: `the "tradeoffs" of the question is empty, null or only white space`},
		{name: "when ParseQuestion with a decision of only white space then returns an error naming it", input: `{"decision": " \t\n  　", "alternatives": "a", "tradeoffs": "t"}`, wantErr: `the "decision" of the question is empty, null or only white space`},
		{name: "when ParseQuestion with a number for decision then returns an error naming it", input: `{"decision": 1, "alternatives": "a", "tradeoffs": "t"}`, wantErr: `the "decision" of the question is of the wrong type: `},
		{name: "when ParseQuestion with a list for tradeoffs then returns an error naming it", input: `{"decision": "d", "alternatives": "a", "tradeoffs": ["t"]}`, wantErr: `the "tradeoffs" of the question is of the wrong type: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseQuestion([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
