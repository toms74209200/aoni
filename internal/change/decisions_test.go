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
				Scope:      Word("w" + string(first) + scope),
				DoneWhen:   []Word{Word("w" + string(first) + doneWhen)},
				Approach:   Word("w" + string(first) + approach),
				CommitPlan: []Word{Word("w" + string(first) + commitPlan), Word("w" + string(first))},
				Why:        Unreasoned{},
				WhyNot:     Unreasoned{},
				Skip:       Unskipped{},
			}
			input, err := json.Marshal(map[string]any{"scope": want.Scope, "done_when": want.DoneWhen, "approach": want.Approach, "commit_plan": want.CommitPlan})
			if err != nil {
				return false
			}
			got, err := ParseDecisions(input, ReasonsOptional{})
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseDecisions with a key outside the four then returns an error naming it", property: func(first rune, rest string) bool {
			key := "x" + string(first) + rest
			input, err := json.Marshal(map[string]any{"scope": "s", "done_when": []string{"d"}, "approach": "a", "commit_plan": []string{"c"}, key: "v"})
			if err != nil {
				return false
			}
			_, err = ParseDecisions(input, ReasonsOptional{})
			return fmt.Sprint(err) == fmt.Sprintf("the decisions hold the unknown key %q", key)
		}},
		{name: "when ParseDecisions with the decisions it returned marshalled then returns them again", property: func(skip bool, why, whyNot string) bool {
			given := map[string]any{"scope": "s", "done_when": []string{"d"}, "approach": "a", "commit_plan": []string{"c"}, "skip_human_review": skip}
			for key, reason := range map[string]string{"why": why, "why_not": whyNot} {
				if strings.TrimSpace(reason) != "" {
					given[key] = reason
				}
			}
			input, err := json.Marshal(given)
			if err != nil {
				return false
			}
			want, err := ParseDecisions(input, ReasonsOptional{})
			if err != nil {
				return false
			}
			again, err := json.Marshal(want)
			if err != nil {
				return false
			}
			got, err := ParseDecisions(again, ReasonsOptional{})
			return err == nil && reflect.DeepEqual(got, want)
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
		unsaid  Unsaid
		want    Decisions
		wantErr string
	}{
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with every decision given then returns them", input: `{"scope": "s", "done_when": ["d1", "d2"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `<nil>`, want: Decisions{Scope: "s", DoneWhen: []Word{"d1", "d2"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with why and why_not then returns them", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, wantErr: `<nil>`, want: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Reasoned("y"), WhyNot: Reasoned("n"), Skip: Unskipped{}}},
		{unsaid: ReasonsRequired{}, name: "when ParseDecisions requiring the reasons with why and why_not then returns them", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, wantErr: `<nil>`, want: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Reasoned("y"), WhyNot: Reasoned("n"), Skip: Unskipped{}}},
		{unsaid: ReasonsRequired{}, name: "when ParseDecisions requiring the reasons with no why then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why_not": "n"}`, wantErr: `the decisions lack "why"`},
		{unsaid: ReasonsRequired{}, name: "when ParseDecisions requiring the reasons with no why_not then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y"}`, wantErr: `the decisions lack "why_not"`},
		{unsaid: ReasonsRequired{}, name: "when ParseDecisions requiring the reasons with neither why nor why_not then returns an error naming why", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decisions lack "why"`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with why alone then returns it and no why_not", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y"}`, wantErr: `<nil>`, want: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Reasoned("y"), WhyNot: Unreasoned{}, Skip: Unskipped{}}},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with an empty why then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": ""}`, wantErr: `the decision "why" is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a why_not of only white space then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why_not": " \t\n  　"}`, wantErr: `the decision "why_not" is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a null why then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": null}`, wantErr: `the decision "why" is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a list for why_not then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why_not": ["n"]}`, wantErr: `the decision "why_not" is of the wrong type: `},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with skip_human_review true then returns the skip", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "skip_human_review": true}`, wantErr: `<nil>`, want: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Skipped{}}},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with skip_human_review false then returns no skip", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "skip_human_review": false}`, wantErr: `<nil>`, want: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with skip_human_review a string then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "skip_human_review": "true"}`, wantErr: `the decision "skip_human_review" is neither true nor false: "true"`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with skip_human_review a number then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "skip_human_review": 1}`, wantErr: `the decision "skip_human_review" is neither true nor false: 1`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with skip_human_review null then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "skip_human_review": null}`, wantErr: `the decision "skip_human_review" is neither true nor false: null`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with skip_human_review a list then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "skip_human_review": [true]}`, wantErr: `the decision "skip_human_review" is neither true nor false: [true]`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with no input then returns an error", input: ``, wantErr: `the decisions are not one JSON object: `},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with input that is not JSON then returns an error", input: `scope: s`, wantErr: `the decisions are not one JSON object: `},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a JSON array then returns an error", input: `[{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}]`, wantErr: `the decisions are not one JSON object: `},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with two JSON objects then returns an error", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]} {}`, wantErr: `the decisions are not one JSON object: `},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with JSON null then returns an error", input: `null`, wantErr: `the decisions are not one JSON object: null`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with no scope then returns an error naming it", input: `{"done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decisions lack "scope"`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with no done_when then returns an error naming it", input: `{"scope": "s", "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decisions lack "done_when"`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with no approach then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "commit_plan": ["c"]}`, wantErr: `the decisions lack "approach"`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with no commit_plan then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a"}`, wantErr: `the decisions lack "commit_plan"`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a key differing only in case then returns an error naming it", input: `{"Scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decisions hold the unknown key "Scope"`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with an empty scope then returns an error naming it", input: `{"scope": "", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "scope" is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with an empty done_when then returns an error naming it", input: `{"scope": "s", "done_when": [], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when" holds no item`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with an empty approach then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "", "commit_plan": ["c"]}`, wantErr: `the decision "approach" is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with an empty commit_plan then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": []}`, wantErr: `the decision "commit_plan" holds no item`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with an empty item in done_when then returns an error naming it", input: `{"scope": "s", "done_when": ["d", ""], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when"[1] is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with an empty item in commit_plan then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["", "c"]}`, wantErr: `the decision "commit_plan"[0] is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a null scope then returns an error naming it", input: `{"scope": null, "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "scope" is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a null done_when then returns an error naming it", input: `{"scope": "s", "done_when": null, "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when" is not a JSON list: null`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a null item in commit_plan then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": [null]}`, wantErr: `the decision "commit_plan"[0] is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a scope of only white space then returns an error naming it", input: `{"scope": " \t\n  　", "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "scope" is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with an item of only white space in done_when then returns an error naming it", input: `{"scope": "s", "done_when": ["d", " \t\n  　"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when"[1] is empty, null or only white space`},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a number for approach then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": 1, "commit_plan": ["c"]}`, wantErr: `the decision "approach" is of the wrong type: `},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a number for done_when then returns an error naming it", input: `{"scope": "s", "done_when": 1, "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when" is not a JSON list: `},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a number item in done_when then returns an error naming it", input: `{"scope": "s", "done_when": [1], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "done_when"[0] is of the wrong type: `},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a list for scope then returns an error naming it", input: `{"scope": ["s"], "done_when": ["d"], "approach": "a", "commit_plan": ["c"]}`, wantErr: `the decision "scope" is of the wrong type: `},
		{unsaid: ReasonsOptional{}, name: "when ParseDecisions with a string for commit_plan then returns an error naming it", input: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": "c"}`, wantErr: `the decision "commit_plan" is not a JSON list: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDecisions([]byte(tt.input), tt.unsaid)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
