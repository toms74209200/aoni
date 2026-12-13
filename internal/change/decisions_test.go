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

func TestParseDecisionsProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseDecisions with every decision given then returns them", property: func(scope, approach, doneWhen, commitPlan string, first rune) bool {
			want := Decisions{
				Scope:      string(first) + scope,
				DoneWhen:   []string{string(first) + doneWhen},
				Approach:   string(first) + approach,
				CommitPlan: []string{string(first) + commitPlan, string(first)},
			}
			input, err := json.Marshal(map[string]any{"scope": want.Scope, "done_when": want.DoneWhen, "approach": want.Approach, "commit_plan": want.CommitPlan})
			if err != nil {
				return false
			}
			got, err := ParseDecisions(input)
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseDecisions with a key outside the four then returns an error naming it", property: func(first rune, rest string) bool {
			key := "x" + string(first) + rest
			input, err := json.Marshal(map[string]any{"scope": "s", "done_when": []string{"d"}, "approach": "a", "commit_plan": []string{"c"}, key: "v"})
			if err != nil {
				return false
			}
			_, err = ParseDecisions(input)
			return fmt.Sprint(err) == fmt.Sprintf("the decisions hold the unknown key %q", key)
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

func TestParseDecisions(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Decisions
		wantErr string
	}{
		{name: "when ParseDecisions with every decision given then returns them", input: `{"scope": "s", "done_when": ["d1", "d2"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `<nil>`, want: Decisions{Scope: "s", DoneWhen: []string{"d1", "d2"}, Approach: "a", CommitPlan: []string{"c"}}},
		{name: "when ParseDecisions with no input then returns an error", input: ``, wantErr: `the decisions are not one JSON object: `},
		{name: "when ParseDecisions with input that is not JSON then returns an error", input: `scope: s`, wantErr: `the decisions are not one JSON object: `},
		{name: "when ParseDecisions with a JSON array then returns an error", input: `[{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}]`, wantErr: `the decisions are not one JSON object: `},
		{name: "when ParseDecisions with two JSON objects then returns an error", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]} {}`, wantErr: `the decisions are not one JSON object: `},
		{name: "when ParseDecisions with JSON null then returns an error naming the first lacking key", input: `null`, wantErr: `the decisions lack "approach"`},
		{name: "when ParseDecisions with no scope then returns an error naming it", input: `{"done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decisions lack "scope"`},
		{name: "when ParseDecisions with no done_when then returns an error naming it", input: `{"scope": "s", "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decisions lack "done_when"`},
		{name: "when ParseDecisions with no approach then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "commit_plan": ["c"]}`, wantErr: `the decisions lack "approach"`},
		{name: "when ParseDecisions with no commit_plan then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a"}`, wantErr: `the decisions lack "commit_plan"`},
		{name: "when ParseDecisions with a key differing only in case then returns an error naming it", input: `{"Scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decisions hold the unknown key "Scope"`},
		{name: "when ParseDecisions with an empty scope then returns an error naming it", input: `{"scope": "", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "scope" holds an empty or null value`},
		{name: "when ParseDecisions with an empty done_when then returns an error naming it", input: `{"scope": "s", "done_when": [], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when" holds an empty or null value`},
		{name: "when ParseDecisions with an empty approach then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "", "commit_plan": ["c"]}`, wantErr: `the decision "approach" holds an empty or null value`},
		{name: "when ParseDecisions with an empty commit_plan then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": []}`, wantErr: `the decision "commit_plan" holds an empty or null value`},
		{name: "when ParseDecisions with an empty item in done_when then returns an error naming it", input: `{"scope": "s", "done_when": ["d", ""], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when" holds an empty or null value`},
		{name: "when ParseDecisions with an empty item in commit_plan then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["", "c"]}`, wantErr: `the decision "commit_plan" holds an empty or null value`},
		{name: "when ParseDecisions with a null scope then returns an error naming it", input: `{"scope": null, "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "scope" holds an empty or null value`},
		{name: "when ParseDecisions with a null done_when then returns an error naming it", input: `{"scope": "s", "done_when": null, "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when" holds an empty or null value`},
		{name: "when ParseDecisions with a null item in commit_plan then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": [null]}`, wantErr: `the decision "commit_plan" holds an empty or null value`},
		{name: "when ParseDecisions with a number for approach then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": 1, "commit_plan": ["c"]}`, wantErr: `the decision "approach" is of the wrong type: `},
		{name: "when ParseDecisions with a number for done_when then returns an error naming it", input: `{"scope": "s", "done_when": 1, "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when" is of the wrong type: `},
		{name: "when ParseDecisions with a number item in done_when then returns an error naming it", input: `{"scope": "s", "done_when": [1], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when" is of the wrong type: `},
		{name: "when ParseDecisions with a list for scope then returns an error naming it", input: `{"scope": ["s"], "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "scope" is of the wrong type: `},
		{name: "when ParseDecisions with a string for commit_plan then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": "c"}`, wantErr: `the decision "commit_plan" is of the wrong type: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDecisions([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
