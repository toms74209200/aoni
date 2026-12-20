//go:build small

package change

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestGuidingMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		guiding Guiding
		want    map[string]any
	}{
		{name: "when MarshalJSON with a guide then returns the human-review action with a prompt naming the change, the decisions, the findings, the guide and the commands of the threads", guiding: Guiding{Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Span{From: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", To: "0000000000000000000000000000000000000001"}, Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{}}, Findings: []Listed{}}, Guide: "Open difit"}, want: map[string]any{
			"state":     "HumanReview",
			"action":    "human-review",
			"threads":   []any{},
			"tasks":     []any{},
			"change":    map[string]any{"from": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "to": "0000000000000000000000000000000000000001"},
			"findings":  []any{},
			"decisions": map[string]any{"scope": "s", "done_when": []any{"d"}, "approach": "a", "commit_plan": []any{"c"}, "skip_human_review": false, "answers": []any{}, "directions": []any{}},
			"prompt":    "Guide the human through the change, `git diff 4b825dc642cb6eb9a060e54bf8d69288fbee4904 0000000000000000000000000000000000000001`, given as the \"change\" beside this prompt. Read the \"decisions\" beside it, whose \"why\" and \"why_not\" say why the change is made so and not otherwise, and the \"findings\" of the agent review, each with how it was settled.\n\nOpen difit\n\nBring what the human says into the threads with `aoni answer`: a comment on lines of the change opens a thread, and an answer in a thread goes on in it. Reply in every thread whose last entry is the human's with `aoni review --reply <thread>`.\n",
		}},
		{name: "when MarshalJSON with a guide and views then returns a prompt with the views after the guide", guiding: Guiding{Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Span{From: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", To: "0000000000000000000000000000000000000001"}, Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{}}, Findings: []Listed{}}, Guide: "Open difit", Showing: "\n\nShow the change to the human in each of these views:\n- diff in difit"}, want: map[string]any{
			"state":     "HumanReview",
			"action":    "human-review",
			"threads":   []any{},
			"tasks":     []any{},
			"change":    map[string]any{"from": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "to": "0000000000000000000000000000000000000001"},
			"findings":  []any{},
			"decisions": map[string]any{"scope": "s", "done_when": []any{"d"}, "approach": "a", "commit_plan": []any{"c"}, "skip_human_review": false, "answers": []any{}, "directions": []any{}},
			"prompt":    "Guide the human through the change, `git diff 4b825dc642cb6eb9a060e54bf8d69288fbee4904 0000000000000000000000000000000000000001`, given as the \"change\" beside this prompt. Read the \"decisions\" beside it, whose \"why\" and \"why_not\" say why the change is made so and not otherwise, and the \"findings\" of the agent review, each with how it was settled.\n\nOpen difit\n\nShow the change to the human in each of these views:\n- diff in difit\n\nBring what the human says into the threads with `aoni answer`: a comment on lines of the change opens a thread, and an answer in a thread goes on in it. Reply in every thread whose last entry is the human's with `aoni review --reply <thread>`.\n",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := tt.guiding.MarshalJSON()

			got := map[string]any{}
			if unmarshalErr := json.Unmarshal(raw, &got); err != nil || unmarshalErr != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, %v, %v, want %v", got, err, unmarshalErr, tt.want)
			}
		})
	}
}
