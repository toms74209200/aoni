//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseDirection(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Direction
		wantErr string
	}{
		{name: "when ParseDirection with an answer and no choice then returns a redirect", input: `{"answer": "a"}`, want: Direction{Answer: Answer{Answer: "a"}, Choice: Redirect{}}, wantErr: `<nil>`},
		{name: "when ParseDirection with the choice to rescope then returns a rescope", input: `{"answer": "a", "choice": "rescope"}`, want: Direction{Answer: Answer{Answer: "a"}, Choice: Rescope{}}, wantErr: `<nil>`},
		{name: "when ParseDirection with an unknown choice then returns an error naming the choice", input: `{"answer": "a", "choice": "restart"}`, wantErr: `the "choice" of the answer is "restart", which is not one of "abandon", "rescope"`},
		{name: "when ParseDirection with the choice to abandon then returns an abandon", input: `{"answer": "a", "choice": "abandon"}`, want: Direction{Answer: Answer{Answer: "a"}, Choice: Abandon{}}, wantErr: `<nil>`},
		{name: "when ParseDirection with a null choice then returns an error naming the choice", input: `{"answer": "a", "choice": null}`, wantErr: `the "choice" of the answer is not a string: null`},
		{name: "when ParseDirection with a choice that is a list then returns an error naming the choice", input: `{"answer": "a", "choice": ["rescope"]}`, wantErr: `the "choice" of the answer is not a string: ["rescope"]`},
		{name: "when ParseDirection with a choice and no answer then returns an error naming the answer", input: `{"choice": "rescope"}`, wantErr: `the answer lacks "answer"`},
		{name: "when ParseDirection with a key besides the answer and the choice then returns an error naming it", input: `{"answer": "a", "why": "w"}`, wantErr: `the answer holds the unknown key "why"`},
		{name: "when ParseDirection with input that is not JSON then returns an error", input: `answer: a`, wantErr: `the answer is not one JSON object: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDirection([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestDirectionMarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
		want      string
		wantErr   string
	}{
		{name: "when MarshalJSON with a redirect then returns the answer alone", direction: Direction{Answer: Answer{Answer: "a"}, Choice: Redirect{}}, want: `{"answer":"a"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a rescope then returns the answer with the choice to rescope", direction: Direction{Answer: Answer{Answer: "a"}, Choice: Rescope{}}, want: `{"answer":"a","choice":"rescope"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an abandon then returns the answer with the choice to abandon", direction: Direction{Answer: Answer{Answer: "a"}, Choice: Abandon{}}, want: `{"answer":"a","choice":"abandon"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with no choice then returns an error", direction: Direction{Answer: Answer{Answer: "a"}}, want: ``, wantErr: `the direction holds no choice: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.direction.MarshalJSON()

			if string(got) != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseAbandon(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Direction
		wantErr string
	}{
		{name: "when ParseAbandon with the choice to abandon then returns an abandon", input: `{"answer": "a", "choice": "abandon"}`, want: Direction{Answer: Answer{Answer: "a"}, Choice: Abandon{}}, wantErr: `<nil>`},
		{name: "when ParseAbandon with an answer and no choice then returns an error naming HumanReview", input: `{"answer": "a"}`, wantErr: `the change is in HumanReview, where aoni answer takes only an answer whose "choice" is "abandon"`},
		{name: "when ParseAbandon with the choice to rescope then returns an error naming HumanReview", input: `{"answer": "a", "choice": "rescope"}`, wantErr: `the change is in HumanReview, where aoni answer takes only an answer whose "choice" is "abandon"`},
		{name: "when ParseAbandon with an unknown choice then returns an error naming the choice", input: `{"answer": "a", "choice": "restart"}`, wantErr: `the "choice" of the answer is "restart", which is not one of "abandon", "rescope"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAbandon([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
