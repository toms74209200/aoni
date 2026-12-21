//go:build small

package change

import (
	"encoding/json"
	"testing"
)

func TestOpeningMarshal(t *testing.T) {
	tests := []struct {
		name    string
		opening Opening
		want    string
	}{
		{name: "when Marshal with an Opening approved by the human then returns the decisions with the approval by the human", opening: Opening{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Reasoned("y"), WhyNot: Unreasoned{}, Skip: Skipped{}}, Answers: []DecidedAnswer{}, Approval: RecordedApproval{By: ApprovedByHuman{}}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"why":"y","skip_human_review":true,"answers":[],"approval":{"by":"human"}}`},
		{name: "when Marshal with an Opening approved by the rules then returns the approval naming the rules", opening: Opening{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Reasoned("n"), Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Approval: RecordedApproval{By: ApprovedByRule{Rules: []string{"r"}}}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"why_not":"n","skip_human_review":false,"answers":[],"approval":{"by":"rule","rules":["r"]}}`},
		{name: "when Marshal with an Opening of an unknown approver then returns an empty approval", opening: Opening{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{{Question: Question{Decision: "q", Alternatives: "o", Tradeoffs: "t"}, Answer: "x"}}, Approval: RecordedApproval{By: ApprovedByUnknown{}}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":false,"answers":[{"decision":"q","alternatives":"o","tradeoffs":"t","answer":"x"}],"approval":{}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.opening)

			if err != nil {
				t.Fatalf("got error %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
