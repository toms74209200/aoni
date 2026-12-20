//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseNoted(t *testing.T) {
	tests := []struct {
		name        string
		decisions   LedgerRead
		directions  []LedgerRead
		rescoped    map[NextDirection]LedgerRead
		answered    Count
		questions   []LedgerRead
		answers     []LedgerRead
		reviews     []LedgerRead
		resolutions map[ReviewIndex][]LedgerRead
		want        Noted
		wantErr     string
	}{
		{name: "when ParseNoted with the decisions and no question or review then returns the decisions alone", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, want: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{}}, Findings: []Listed{}}, wantErr: `<nil>`},
		{name: "when ParseNoted with the decisions of a rescope then returns them in place of those agreed first", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}}, rescoped: map[NextDirection]LedgerRead{0: Present{Content: []byte(`{"scope":"t","done_when":["e"],"approach":"b","commit_plan":["f"],"skip_human_review":true}`)}}, answered: Counted{}, want: Noted{Decided: Decided{Decisions: Decisions{Scope: "t", DoneWhen: []Word{"e"}, Approach: "b", CommitPlan: []Word{"f"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Skipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{{Answer: Answer{Answer: "a"}, Choice: Rescope{}}}}, Findings: []Listed{}}, wantErr: `<nil>`},
		{name: "when ParseNoted with two questions answered then returns them in the order asked", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 2}, questions: []LedgerRead{Present{Content: []byte(`{"decision":"d1","alternatives":"a1","tradeoffs":"t1"}`)}, Present{Content: []byte(`{"decision":"d2","alternatives":"a2","tradeoffs":"t2"}`)}}, answers: []LedgerRead{Present{Content: []byte(`{"answer":"x1"}`)}, Present{Content: []byte(`{"answer":"x2"}`)}}, want: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{{Question: Question{Decision: "d1", Alternatives: "a1", Tradeoffs: "t1"}, Answer: "x1"}, {Question: Question{Decision: "d2", Alternatives: "a2", Tradeoffs: "t2"}, Answer: "x2"}}, Directions: []Direction{}}, Findings: []Listed{}}, wantErr: `<nil>`},
		{name: "when ParseNoted with a review a later one replaced then returns the findings of the later one settled", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"file":"f","line":1}],"evidence":"e","fix":"x"}]}`)}, Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"n"}]}`)}}, resolutions: map[ReviewIndex][]LedgerRead{1: {Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, want: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{}}, Findings: []Listed{{ID: 1, Finding: Nit{Fix: "n"}, Standing: Accepted{}}}}, wantErr: `<nil>`},
		{name: "when ParseNoted with no decisions then returns an error", decisions: Absent{}, answered: Counted{}, wantErr: `the ledger is broken: it holds no decisions of Scoping`},
		{name: "when ParseNoted with the decisions unreadable then returns an error", decisions: Unreadable{Err: errors.New("permission denied")}, answered: Counted{}, wantErr: `cannot read the ledger: permission denied`},
		{name: "when ParseNoted with the answers uncountable then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Uncountable{Err: errors.New("permission denied")}, wantErr: `cannot count the answers in the ledger: permission denied`},
		{name: "when ParseNoted with an answered question absent then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 1}, questions: []LedgerRead{Absent{}}, wantErr: `the ledger is broken: it holds no question 0`},
		{name: "when ParseNoted with a question not in its shape then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 1}, questions: []LedgerRead{Present{Content: []byte(`{}`)}}, wantErr: `the ledger is broken: the question 0: the question lacks "alternatives"`},
		{name: "when ParseNoted with an answer unreadable then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 1}, questions: []LedgerRead{Present{Content: []byte(`{"decision":"d","alternatives":"a","tradeoffs":"t"}`)}}, answers: []LedgerRead{Unreadable{Err: errors.New("permission denied")}}, wantErr: `cannot read the answer 0 in the ledger: permission denied`},
		{name: "when ParseNoted with an answer not in its shape then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 1}, questions: []LedgerRead{Present{Content: []byte(`{"decision":"d","alternatives":"a","tradeoffs":"t"}`)}}, answers: []LedgerRead{Present{Content: []byte(`{}`)}}, wantErr: `the ledger is broken: the answer 0: the answer lacks "answer"`},
		{name: "when ParseNoted with a review not in its shape then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, reviews: []LedgerRead{Present{Content: []byte(`{}`)}}, wantErr: `the ledger is broken: the review 0: the review lacks "findings"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := Facts{
				Decisions: func() LedgerRead { return tt.decisions },
				Directions: func() Count {
					return Counted{Entries: len(tt.directions)}
				},
				Direction: func(index NextDirection) LedgerRead {
					return tt.directions[index]
				},
				Rescope: func(index NextDirection) LedgerRead {
					return tt.rescoped[index]
				},
				Answers: func() Count { return tt.answered },
				Reviews: func() Count {
					return Counted{Entries: len(tt.reviews)}
				},
				Review: func(index ReviewIndex) LedgerRead {
					return tt.reviews[index]
				},
				Resolutions: func(index ReviewIndex) Count {
					return Counted{Entries: len(tt.resolutions[index])}
				},
				Resolution: func(review ReviewIndex, index ResolutionIndex) LedgerRead {
					return tt.resolutions[review][index]
				},
				Dispute: func(ReviewIndex, FindingID) LedgerRead {
					return Absent{}
				},
			}

			got, err := ParseNoted(facts, func(index OpenQuestion) LedgerRead {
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
