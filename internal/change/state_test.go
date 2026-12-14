//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestMarshalText(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  string
	}{
		{name: "when MarshalText with Scoping then returns its name", state: Scoping{}, want: "Scoping"},
		{name: "when MarshalText with Editing then returns its name", state: Editing{}, want: "Editing"},
		{name: "when MarshalText with Asking from Editing then returns its own name", state: Asking{From: FromEditing{}}, want: "Asking"},
		{name: "when MarshalText with AgentReview then returns its name", state: AgentReview{}, want: "AgentReview"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.state.MarshalText()

			if err != nil || string(got) != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		name string
		from AskedFrom
		want string
	}{
		{name: "when String with FromScoping then returns the name of Scoping", from: FromScoping{}, want: "Scoping"},
		{name: "when String with FromEditing then returns the name of Editing", from: FromEditing{}, want: "Editing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.from.String()

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReview(t *testing.T) {
	tests := []struct {
		name    string
		from    AskedFrom
		want    State
		wantErr error
	}{
		{name: "when Review with FromEditing then returns AgentReview", from: FromEditing{}, want: AgentReview{}},
		{name: "when Review with FromScoping then returns an error", from: FromScoping{}, wantErr: errors.New("the ledger is broken: it records the work done before the scope was agreed")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.from.Review()

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestSettleProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Settle with FromScoping then returns Scoping with the next question", property: func(next uint16) bool {
			return FromScoping{}.Settle(NextQuestion(next)) == Scoping{Next: NextQuestion(next)}
		}},
		{name: "when Settle with FromEditing then returns Editing with the next question", property: func(next uint16) bool {
			return FromEditing{}.Settle(NextQuestion(next)) == Editing{Next: NextQuestion(next)}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseStateProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseState with as many answers as questions then returns Scoping with the next question after the answers", property: func(answers uint16) bool {
			got, err := ParseState(Absent{}, Absent{}, Counted{Entries: int(answers)}, Counted{Entries: int(answers)})
			return err == nil && reflect.DeepEqual(got, Scoping{Next: NextQuestion(answers)})
		}},
		{name: "when ParseState with one question more than answers then returns Asking with the open question after the answers", property: func(answers uint16) bool {
			got, err := ParseState(Absent{}, Absent{}, Counted{Entries: int(answers) + 1}, Counted{Entries: int(answers)})
			return err == nil && reflect.DeepEqual(got, Asking{From: FromScoping{}, Question: OpenQuestion(answers)})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseState(t *testing.T) {
	tests := []struct {
		name      string
		decisions LedgerRead
		declared  LedgerRead
		asked     Count
		answered  Count
		want      State
		wantErr   error
	}{
		{name: "when ParseState with no ledger then returns Scoping", decisions: Absent{}, declared: Absent{}, asked: Counted{}, answered: Counted{}, want: Scoping{}},
		{name: "when ParseState with recorded decisions then returns Editing", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, declared: Absent{}, asked: Counted{}, answered: Counted{}, want: Editing{}},
		{name: "when ParseState with recorded decisions and an open question then returns Asking from Editing with the open question after the answers", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, declared: Absent{}, asked: Counted{Entries: 3}, answered: Counted{Entries: 2}, want: Asking{From: FromEditing{}, Question: 2}},
		{name: "when ParseState with no decisions and an open question then returns Asking from Scoping", decisions: Absent{}, declared: Absent{}, asked: Counted{Entries: 1}, answered: Counted{}, want: Asking{From: FromScoping{}}},
		{name: "when ParseState with two questions more than answers then returns an error", decisions: Absent{}, declared: Absent{}, asked: Counted{Entries: 2}, answered: Counted{}, wantErr: errors.New("the ledger is broken: it holds 2 questions but 0 answers")},
		{name: "when ParseState with more answers than questions then returns an error", decisions: Absent{}, declared: Absent{}, asked: Counted{Entries: 1}, answered: Counted{Entries: 2}, wantErr: errors.New("the ledger is broken: it holds 1 questions but 2 answers")},
		{name: "when ParseState with a ledger that cannot be read then returns the error", decisions: Unreadable{Err: errors.New("permission denied")}, declared: Absent{}, asked: Counted{}, answered: Counted{}, wantErr: errors.New("cannot read the ledger: permission denied")},
		{name: "when ParseState with a ledger holding no valid decisions then returns an error", decisions: Present{Content: []byte(`{}`)}, declared: Absent{}, asked: Counted{}, answered: Counted{}, wantErr: errors.New("the ledger is broken: the decisions lack \"approach\"")},
		{name: "when ParseState with no read then returns an error", decisions: nil, declared: Absent{}, asked: Counted{}, answered: Counted{}, wantErr: errors.New("the ledger was not read: <nil>")},
		{name: "when ParseState with recorded decisions and the work declared done then returns AgentReview", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, declared: Present{Content: []byte(`{}`)}, asked: Counted{}, answered: Counted{}, want: AgentReview{}},
		{name: "when ParseState with recorded decisions, an answered question and the work declared done then returns AgentReview", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, declared: Present{Content: []byte(`{}`)}, asked: Counted{Entries: 1}, answered: Counted{Entries: 1}, want: AgentReview{}},
		{name: "when ParseState with the work declared done but no decisions then returns an error", decisions: Absent{}, declared: Present{Content: []byte(`{}`)}, asked: Counted{}, answered: Counted{}, wantErr: errors.New("the ledger is broken: it records the work done before the scope was agreed")},
		{name: "when ParseState with recorded decisions, the work declared done and an open question then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, declared: Present{Content: []byte(`{}`)}, asked: Counted{Entries: 2}, answered: Counted{Entries: 1}, wantErr: errors.New("the ledger is broken: it records the work done with 2 questions but 1 answers")},
		{name: "when ParseState with a done record that cannot be read then returns the error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, declared: Unreadable{Err: errors.New("permission denied")}, asked: Counted{}, answered: Counted{}, wantErr: errors.New("cannot read the done record in the ledger: permission denied")},
		{name: "when ParseState with no read of the done record then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, declared: nil, asked: Counted{}, answered: Counted{}, wantErr: errors.New("the done record in the ledger was not read: <nil>")},
		{name: "when ParseState with questions that cannot be counted then returns the error", decisions: Absent{}, declared: Absent{}, asked: Uncountable{Err: errors.New("permission denied")}, answered: Counted{}, wantErr: errors.New("cannot count the questions in the ledger: permission denied")},
		{name: "when ParseState with answers that cannot be counted then returns the error", decisions: Absent{}, declared: Absent{}, asked: Counted{}, answered: Uncountable{Err: errors.New("permission denied")}, wantErr: errors.New("cannot count the answers in the ledger: permission denied")},
		{name: "when ParseState with no count of the answers then returns an error", decisions: Absent{}, declared: Absent{}, asked: Counted{}, answered: nil, wantErr: errors.New("the answers in the ledger were not counted: <nil>")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseState(tt.decisions, tt.declared, tt.asked, tt.answered)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
