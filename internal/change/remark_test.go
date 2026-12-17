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
		{name: "when ParseRemark with a thread then returns the answer in it", input: `{"answer":"a","thread":3}`, want: Following{Thread: 3, Turn: ThreadAnswer{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}, wantErr: `<nil>`},
		{name: "when ParseRemark with a thread and the choice to resolve then returns its resolution", input: `{"answer":"a","thread":2,"choice":"resolve"}`, want: Following{Thread: 2, Turn: Resolve{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}, wantErr: `<nil>`},
		{name: "when ParseRemark with a thread and a severity then returns the answer in it read as the severity", input: `{"answer":"a","thread":1,"severity":"task"}`, want: Following{Thread: 1, Turn: ThreadAnswer{Answer: "a", Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}}, wantErr: `<nil>`},
		{name: "when ParseRemark with a thread and shift right then returns the answer in it marked shift right", input: `{"answer":"a","thread":4,"shift-right":true}`, want: Following{Thread: 4, Turn: ThreadAnswer{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: ShiftedRight{}}}}, wantErr: `<nil>`},
		{name: "when ParseRemark with a thread and the severity blocker then returns an error naming it", input: `{"answer":"a","thread":1,"severity":"blocker"}`, wantErr: `severity "blocker" is none of "must", "imo", "nit" and "task"`},
		{name: "when ParseRemark with a thread and a shift right that is not true or false then returns an error naming it", input: `{"answer":"a","thread":1,"shift-right":"yes"}`, wantErr: `shift-right "yes" is neither true nor false`},
		{name: "when ParseRemark with a position and a severity then returns an error naming the severity", input: `{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"severity":"must"}`, wantErr: `severity is not a field of a comment`},
		{name: "when ParseRemark with a position and shift right then returns an error naming the shift right", input: `{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"shift-right":true}`, wantErr: `shift-right is not a field of a comment`},
		{name: "when ParseRemark with the choice to abandon and a severity then returns an error naming the severity", input: `{"answer":"a","choice":"abandon","severity":"nit"}`, wantErr: `severity is not a field of an abandon`},
		{name: "when ParseRemark with a severity alone then returns an error naming what HumanReview takes", input: `{"answer":"a","severity":"nit"}`, wantErr: `the answer holds the keys ["answer"], but`},
		{name: "when ParseRemark with a resolution that reads the thread as must then returns the resolution read as must", input: `{"answer":"a","thread":2,"choice":"resolve","severity":"must"}`, want: Following{Thread: 2, Turn: Resolve{Answer: "a", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}}}, wantErr: `<nil>`},
		{name: "when ParseRemark with an answer in a thread of must that names a policy then returns the answer breaking the policy", input: `{"answer":"a","thread":1,"severity":"must","policy":"tests"}`, want: Following{Thread: 1, Turn: ThreadAnswer{Answer: "a", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}}, wantErr: `<nil>`},
		{name: "when ParseRemark with an answer in a thread of a policy beside the severity imo then returns an error naming both", input: `{"answer":"a","thread":1,"severity":"imo","policy":"tests"}`, wantErr: `policy is given beside the severity "imo"`},
		{name: "when ParseRemark with a resolution of a policy and no severity then returns an error naming the policy", input: `{"answer":"a","thread":1,"choice":"resolve","policy":"tests"}`, wantErr: `policy is given with no severity`},
		{name: "when ParseRemark with a position and a policy then returns an error naming the policy", input: `{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"policy":"tests"}`, wantErr: `policy is not a field of a comment`},
		{name: "when ParseRemark with a resolution that unmarks shift right then returns the resolution not marked", input: `{"answer":"a","thread":3,"choice":"resolve","shift-right":false}`, want: Following{Thread: 3, Turn: Resolve{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: NotShiftedRight{}}}}, wantErr: `<nil>`},
		{name: "when ParseRemark with a resolution of a shift right that is not true or false then returns an error naming it", input: `{"answer":"a","thread":1,"choice":"resolve","shift-right":"yes"}`, wantErr: `shift-right "yes" is neither true nor false`},
		{name: "when ParseRemark with input that is not JSON then returns an error", input: `answer: a`, wantErr: `the answer is not one JSON object: `},
		{name: "when ParseRemark with an answer alone then returns an error naming what HumanReview takes", input: `{"answer":"a"}`, wantErr: `the answer holds the keys ["answer"], but in HumanReview aoni answer takes an "answer" with an "at" to open a thread, with a "thread" to answer in it, with a "thread" and the "choice" "resolve" to resolve it, or with the "choice" "abandon"`},
		{name: "when ParseRemark with a position and a thread then returns an error naming the keys", input: `{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1},"thread":1}`, wantErr: `the answer holds the keys ["answer" "at" "thread"], but`},
		{name: "when ParseRemark with a position and no answer then returns an error naming the keys", input: `{"at":{"file":"f","side":"new","start":1,"end":1}}`, wantErr: `the answer holds the keys ["at"], but`},
		{name: "when ParseRemark with the choice to rescope then returns an error naming the choice", input: `{"answer":"a","choice":"rescope"}`, wantErr: `choice "rescope" is not "abandon"`},
		{name: "when ParseRemark with the choice to resolve and no thread then returns an error naming the choice", input: `{"answer":"a","choice":"resolve"}`, wantErr: `choice "resolve" is not "abandon"`},
		{name: "when ParseRemark with a thread and the choice to abandon then returns an error naming the choice", input: `{"answer":"a","thread":1,"choice":"abandon"}`, wantErr: `choice "abandon" is not "resolve"`},
		{name: "when ParseRemark with an abandon of an empty answer then returns an error", input: `{"answer":"","choice":"abandon"}`, wantErr: `answer is empty, null or only white space`},
		{name: "when ParseRemark with a comment of an empty answer then returns an error", input: `{"answer":"","at":{"file":"f","side":"new","start":1,"end":1}}`, wantErr: `answer is empty, null or only white space`},
		{name: "when ParseRemark with a comment of no file then returns an error", input: `{"answer":"a","at":{"side":"new","start":1,"end":1}}`, wantErr: `at lacks "file"`},
		{name: "when ParseRemark with an empty answer in a thread then returns an error", input: `{"answer":"","thread":1}`, wantErr: `answer is empty, null or only white space`},
		{name: "when ParseRemark with a resolution of an answer of only white space then returns an error", input: `{"answer":" \t\n  　","thread":1,"choice":"resolve"}`, wantErr: `answer is empty, null or only white space`},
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
