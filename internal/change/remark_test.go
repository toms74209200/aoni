//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseRemark(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Remark
		wantErr string
	}{
		{name: "when ParseRemark with the choice to abandon then returns an abandon", input: `{"answer":"a","choice":"abandon"}`, want: Abandoning{Answer: Answer{Answer: "a"}}, wantErr: `<nil>`},
		{name: "when ParseRemark with a position then returns a comment on it", input: `{"answer":"a","at":{"file":"f","side":"old","start":1,"end":2}}`, want: Commenting{Comment: Comment{Answer: "a", At: Position{File: "f", Side: OldSide{}, Start: 1, End: 2}}}, wantErr: `<nil>`},
		{name: "when ParseRemark with a thread then returns the answer in it", input: `{"answer":"a","thread":3}`, want: Following{Thread: 3, Turn: Answer{Answer: "a"}}, wantErr: `<nil>`},
		{name: "when ParseRemark with a thread and the choice to resolve then returns its resolution", input: `{"answer":"a","thread":2,"choice":"resolve"}`, want: Following{Thread: 2, Turn: Resolve{Answer: "a"}}, wantErr: `<nil>`},
		{name: "when ParseRemark with input that is not JSON then returns an error", input: `answer: a`, wantErr: `the answer is not one JSON object: `},
		{name: "when ParseRemark with an answer alone then returns an error naming what HumanReview takes", input: `{"answer":"a"}`, wantErr: `the answer holds the keys ["answer"], but in HumanReview aoni answer takes an "answer" with an "at" to open a thread, with a "thread" to answer in it, with a "thread" and the "choice" "resolve" to resolve it, or with the "choice" "abandon"`},
		{name: "when ParseRemark with a position and a thread then returns an error naming the keys", input: `{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"thread":1}`, wantErr: `the answer holds the keys ["answer" "at" "thread"], but`},
		{name: "when ParseRemark with a position and no answer then returns an error naming the keys", input: `{"at":{"file":"f","side":"new","start":1,"end":1}}`, wantErr: `the answer holds the keys ["at"], but`},
		{name: "when ParseRemark with the choice to rescope then returns an error naming the choice", input: `{"answer":"a","choice":"rescope"}`, wantErr: `choice "rescope" is not "abandon"`},
		{name: "when ParseRemark with the choice to resolve and no thread then returns an error naming the choice", input: `{"answer":"a","choice":"resolve"}`, wantErr: `choice "resolve" is not "abandon"`},
		{name: "when ParseRemark with a thread and the choice to abandon then returns an error naming the choice", input: `{"answer":"a","thread":1,"choice":"abandon"}`, wantErr: `choice "abandon" is not "resolve"`},
		{name: "when ParseRemark with an abandon of an empty answer then returns an error", input: `{"answer":"","choice":"abandon"}`, wantErr: `answer is empty or null`},
		{name: "when ParseRemark with a comment of an empty answer then returns an error", input: `{"answer":"","at":{"file":"f","side":"new","start":1,"end":1}}`, wantErr: `answer is empty or null`},
		{name: "when ParseRemark with a comment of no file then returns an error", input: `{"answer":"a","at":{"side":"new","start":1,"end":1}}`, wantErr: `at lacks "file"`},
		{name: "when ParseRemark with an empty answer in a thread then returns an error", input: `{"answer":"","thread":1}`, wantErr: `answer is empty or null`},
		{name: "when ParseRemark with a thread of 0 then returns an error", input: `{"answer":"a","thread":0}`, wantErr: `thread is 0, not a thread number from 1`},
		{name: "when ParseRemark with a thread that is not a number then returns an error", input: `{"answer":"a","thread":"1"}`, wantErr: `thread is of the wrong type: `},
		{name: "when ParseRemark with a resolution of a thread of 0 then returns an error", input: `{"answer":"a","thread":0,"choice":"resolve"}`, wantErr: `thread is 0, not a thread number from 1`},
		{name: "when ParseRemark with a choice that is not a string then returns an error", input: `{"answer":"a","choice":["abandon"]}`, wantErr: `choice is of the wrong type: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRemark([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
