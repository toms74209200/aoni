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

func TestParseAnswerProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseAnswer with an answer given then returns it", property: func(answer string, first rune) bool {
			want := Answer{Answer: Word("w" + string(first) + answer)}
			input, err := json.Marshal(map[string]string{"answer": string(want.Answer)})
			if err != nil {
				return false
			}
			got, err := ParseAnswer(input)
			return err == nil && got == want
		}},
		{name: "when ParseAnswer with a key besides the answer then returns an error naming it", property: func(first rune, rest string) bool {
			key := "x" + string(first) + rest
			input, err := json.Marshal(map[string]string{"answer": "a", key: "v"})
			if err != nil {
				return false
			}
			_, err = ParseAnswer(input)
			return fmt.Sprint(err) == fmt.Sprintf("the answer holds the unknown key %q", key)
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

func TestParseAnswer(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Answer
		wantErr string
	}{
		{name: "when ParseAnswer with an answer given then returns it", input: `{"answer": "a"}`, want: Answer{Answer: "a"}, wantErr: `<nil>`},
		{name: "when ParseAnswer with no input then returns an error", input: ``, wantErr: `the answer is not one JSON object: `},
		{name: "when ParseAnswer with input that is not JSON then returns an error", input: `answer: a`, wantErr: `the answer is not one JSON object: `},
		{name: "when ParseAnswer with a JSON array then returns an error", input: `[{"answer": "a"}]`, wantErr: `the answer is not one JSON object: `},
		{name: "when ParseAnswer with an empty JSON object then returns an error naming the answer", input: `{}`, wantErr: `the answer lacks "answer"`},
		{name: "when ParseAnswer with an empty answer then returns an error", input: `{"answer": ""}`, wantErr: `the "answer" of the answer is empty, null or only white space`},
		{name: "when ParseAnswer with a null answer then returns an error", input: `{"answer": null}`, wantErr: `the "answer" of the answer is empty, null or only white space`},
		{name: "when ParseAnswer with an answer of only white space then returns an error", input: `{"answer": " \t\n  　"}`, wantErr: `the "answer" of the answer is empty, null or only white space`},
		{name: "when ParseAnswer with a number for the answer then returns an error", input: `{"answer": 1}`, wantErr: `the "answer" of the answer is of the wrong type: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAnswer([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
