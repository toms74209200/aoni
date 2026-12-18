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
		wantErr string
	}{
		{name: "when json.Marshal with the decisions and no answer then returns the decisions in the ledger's shape and no answers", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":false,"answers":[]}`, wantErr: `<nil>`},
		{name: "when json.Marshal with the decisions of a skip then returns skip_human_review true", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Skip: Skipped{}}, Answers: []DecidedAnswer{}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":true,"answers":[]}`, wantErr: `<nil>`},
		{name: "when json.Marshal with two answers then returns each question beside its answer in order", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Skip: Unskipped{}}, Answers: []DecidedAnswer{{Question: Question{Decision: "d1", Alternatives: "a1", Tradeoffs: "t1"}, Answer: "x1"}, {Question: Question{Decision: "d2", Alternatives: "a2", Tradeoffs: "t2"}, Answer: "x2"}}}, want: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":false,"answers":[{"decision":"d1","alternatives":"a1","tradeoffs":"t1","answer":"x1"},{"decision":"d2","alternatives":"a2","tradeoffs":"t2","answer":"x2"}]}`, wantErr: `<nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.decided)

			if fmt.Sprint(err) != tt.wantErr {
				t.Fatalf("err = %v, want %s", err, tt.wantErr)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestParseDecided(t *testing.T) {
	tests := []struct {
		name      string
		decisions LedgerRead
		answered  Count
		questions []LedgerRead
		answers   []LedgerRead
		want      Decided
		wantErr   string
	}{
		{name: "when ParseDecided with the decisions and no question then returns the decisions and no answers", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, want: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}}, wantErr: `<nil>`},
		{name: "when ParseDecided with one question answered then returns its answer beside its question", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 1}, questions: []LedgerRead{Present{Content: []byte(`{"decision":"d1","alternatives":"a1","tradeoffs":"t1"}`)}}, answers: []LedgerRead{Present{Content: []byte(`{"answer":"x1"}`)}}, want: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Skip: Unskipped{}}, Answers: []DecidedAnswer{{Question: Question{Decision: "d1", Alternatives: "a1", Tradeoffs: "t1"}, Answer: "x1"}}}, wantErr: `<nil>`},
		{name: "when ParseDecided with no decisions then returns an error", decisions: Absent{}, answered: Counted{}, wantErr: `the ledger is broken: it holds no decisions of Scoping`},
		{name: "when ParseDecided with the answers uncountable then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Uncountable{Err: errors.New("permission denied")}, wantErr: `cannot count the answers in the ledger: permission denied`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := Facts{
				Decisions: func() LedgerRead { return tt.decisions },
				Directions: func() Count {
					return Counted{}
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
