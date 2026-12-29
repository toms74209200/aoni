//go:build small

package change

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestDecidedMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		decided Decided
		want    string
	}{
		{name: "when json.Marshal with the decisions and no answer then returns the decisions in the ledger's shape and no answers", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":false,"answers":[],"directions":[]}`},
		{name: "when json.Marshal with the decisions of a skip then returns skip_human_review true", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Skipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":true,"answers":[],"directions":[]}`},
		{name: "when json.Marshal with two answers then returns each question beside its answer in order", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{{Question: Question{Decision: "d1", Alternatives: "a1", Tradeoffs: "t1"}, Answer: "x1"}, {Question: Question{Decision: "d2", Alternatives: "a2", Tradeoffs: "t2"}, Answer: "x2"}}, Directions: []Direction{}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":false,"answers":[{"decision":"d1","alternatives":"a1","tradeoffs":"t1","answer":"x1"},{"decision":"d2","alternatives":"a2","tradeoffs":"t2","answer":"x2"}],"directions":[]}`},
		{name: "when json.Marshal with a direction then returns it in the ledger's shape", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{{Answer: Answer{Answer: "x"}, Choice: Redirect{}}}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":false,"answers":[],"directions":[{"answer":"x"}]}`},
		{name: "when json.Marshal with a direction to rescope then returns it with the choice to rescope", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{{Answer: Answer{Answer: "x"}, Choice: Rescope{}}}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":false,"answers":[],"directions":[{"answer":"x","choice":"rescope"}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.decided)

			if err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestParseDecided(t *testing.T) {
	tests := []struct {
		name       string
		decisions  LedgerRead
		directed   Count
		directions []LedgerRead
		rescoped   map[NextDirection]LedgerRead
		answered   Count
		questions  []LedgerRead
		answers    []LedgerRead
		want       Decided
		wantErr    string
	}{
		{name: "when ParseDecided with the decisions and no question then returns the decisions and no answers", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, directed: Counted{}, answered: Counted{}, want: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{}}, wantErr: `<nil>`},
		{name: "when ParseDecided with one question answered then returns its answer beside its question", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, directed: Counted{}, answered: Counted{Entries: 1}, questions: []LedgerRead{Present{Content: []byte(`{"decision":"d1","alternatives":"a1","tradeoffs":"t1"}`)}}, answers: []LedgerRead{Present{Content: []byte(`{"answer":"x1"}`)}}, want: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{{Question: Question{Decision: "d1", Alternatives: "a1", Tradeoffs: "t1"}, Answer: "x1"}}, Directions: []Direction{}}, wantErr: `<nil>`},
		{name: "when ParseDecided with two directions then returns them in the ledger's order", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, directed: Counted{Entries: 2}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"x1"}`)}, Present{Content: []byte(`{"answer":"x2"}`)}}, answered: Counted{}, want: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{{Answer: Answer{Answer: "x1"}, Choice: Redirect{}}, {Answer: Answer{Answer: "x2"}, Choice: Redirect{}}}}, wantErr: `<nil>`},
		{name: "when ParseDecided with a direction to rescope then returns it beside the decisions agreed after it", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"x","choice":"rescope"}`)}}, rescoped: map[NextDirection]LedgerRead{0: Present{Content: []byte(`{"scope":"t","done_when":["e"],"approach":"b","commit_plan":["f"]}`)}}, answered: Counted{}, want: Decided{Decisions: Decisions{Scope: "t", DoneWhen: []Word{"e"}, Approach: "b", CommitPlan: []Word{"f"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{{Answer: Answer{Answer: "x"}, Choice: Rescope{}}}}, wantErr: `<nil>`},
		{name: "when ParseDecided with no decisions then returns an error", decisions: Absent{}, directed: Counted{}, answered: Counted{}, wantErr: `the ledger is broken: it holds no decisions of Scoping`},
		{name: "when ParseDecided with the answers uncountable then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, directed: Counted{}, answered: Uncountable{Err: errors.New("permission denied")}, wantErr: `cannot count the answers in the ledger: permission denied`},
		{name: "when ParseDecided with a direction that cannot be read then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, directed: Counted{Entries: 1}, directions: []LedgerRead{Unreadable{Err: errors.New("permission denied")}}, answered: Counted{}, wantErr: `cannot read the direction 0 in the ledger: permission denied`},
		{name: "when ParseDecided with the directions uncountable then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, directed: Uncountable{Err: errors.New("permission denied")}, answered: Counted{}, wantErr: `cannot count the directions in the ledger: permission denied`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := Facts{
				Decisions: func() LedgerRead { return tt.decisions },
				Directions: func() Count {
					return tt.directed
				},
				Direction: func(index NextDirection) LedgerRead {
					return tt.directions[index]
				},
				Rescope: func(index NextDirection) LedgerRead {
					return tt.rescoped[index]
				},
				Answers: func() Count { return tt.answered },
			}

			got, err := ParseDecided(facts, func(index OpenQuestion) LedgerRead {
				return tt.questions[index]
			}, func(index OpenQuestion) LedgerRead {
				return tt.answers[index]
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
