//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseChangeProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseChange with as many answers as questions then returns the state agreed so far with the answers counted", property: func(answers uint16) bool {
			got, err := ParseChange(Absent{}, Counted{Entries: int(answers)}, Counted{Entries: int(answers)})
			return err == nil && reflect.DeepEqual(got, Change{State: Scoping{}, Answered: int(answers)})
		}},
		{name: "when ParseChange with one question more than answers then returns Asking with the answers counted", property: func(answers uint16) bool {
			got, err := ParseChange(Absent{}, Counted{Entries: int(answers) + 1}, Counted{Entries: int(answers)})
			return err == nil && reflect.DeepEqual(got, Change{State: Asking{From: Scoping{}}, Answered: int(answers)})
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

func TestParseChange(t *testing.T) {
	tests := []struct {
		name      string
		decisions LedgerRead
		asked     Count
		answered  Count
		want      Change
		wantErr   error
	}{
		{name: "when ParseChange with no ledger then returns Scoping", decisions: Absent{}, asked: Counted{}, answered: Counted{}, want: Change{State: Scoping{}}},
		{name: "when ParseChange with recorded decisions then returns Editing", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, asked: Counted{}, answered: Counted{}, want: Change{State: Editing{}}},
		{name: "when ParseChange with recorded decisions and an open question then returns Asking from Editing", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, asked: Counted{Entries: 3}, answered: Counted{Entries: 2}, want: Change{State: Asking{From: Editing{}}, Answered: 2}},
		{name: "when ParseChange with no decisions and an open question then returns Asking from Scoping", decisions: Absent{}, asked: Counted{Entries: 1}, answered: Counted{}, want: Change{State: Asking{From: Scoping{}}}},
		{name: "when ParseChange with two questions more than answers then returns an error", decisions: Absent{}, asked: Counted{Entries: 2}, answered: Counted{}, wantErr: errors.New("the ledger is broken: it holds 2 questions but 0 answers")},
		{name: "when ParseChange with more answers than questions then returns an error", decisions: Absent{}, asked: Counted{Entries: 1}, answered: Counted{Entries: 2}, wantErr: errors.New("the ledger is broken: it holds 1 questions but 2 answers")},
		{name: "when ParseChange with a ledger that cannot be read then returns the error", decisions: Unreadable{Err: errors.New("permission denied")}, asked: Counted{}, answered: Counted{}, wantErr: errors.New("cannot read the ledger: permission denied")},
		{name: "when ParseChange with a ledger holding no valid decisions then returns an error", decisions: Present{Content: []byte(`{}`)}, asked: Counted{}, answered: Counted{}, wantErr: errors.New("the ledger is broken: the decisions lack \"approach\"")},
		{name: "when ParseChange with no read then returns an error", decisions: nil, asked: Counted{}, answered: Counted{}, wantErr: errors.New("the ledger was not read: <nil>")},
		{name: "when ParseChange with questions that cannot be counted then returns the error", decisions: Absent{}, asked: Uncountable{Err: errors.New("permission denied")}, answered: Counted{}, wantErr: errors.New("cannot count the questions in the ledger: permission denied")},
		{name: "when ParseChange with answers that cannot be counted then returns the error", decisions: Absent{}, asked: Counted{}, answered: Uncountable{Err: errors.New("permission denied")}, wantErr: errors.New("cannot count the answers in the ledger: permission denied")},
		{name: "when ParseChange with no count of the answers then returns an error", decisions: Absent{}, asked: Counted{}, answered: nil, wantErr: errors.New("the answers in the ledger were not counted: <nil>")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseChange(tt.decisions, tt.asked, tt.answered)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
