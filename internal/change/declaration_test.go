//go:build small

package change

import (
	"errors"
	"fmt"
	"testing"
	"testing/quick"
)

func TestDeclaredRoundsProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when declaredRounds with the work undeclared in the legacy record then returns the rounds declared done", property: func(declarations uint16) bool {
			got, err := declaredRounds(Counted{Entries: int(declarations)}, Undeclared{})
			return err == nil && got == int(declarations)
		}},
		{name: "when declaredRounds with the work declared done in the legacy record then returns it as one more round", property: func(declarations uint16) bool {
			got, err := declaredRounds(Counted{Entries: int(declarations)}, Declared{})
			return err == nil && got == int(declarations)+1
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

func TestDeclaredRounds(t *testing.T) {
	tests := []struct {
		name         string
		declarations Count
		done         Declaration
		want         int
		wantErr      string
	}{
		{name: "when declaredRounds with declarations that cannot be counted then returns the error", declarations: Uncountable{Err: errors.New("permission denied")}, done: Undeclared{}, want: 0, wantErr: `cannot count the rounds declared done in the ledger: permission denied`},
		{name: "when declaredRounds with declarations that were not counted then returns an error", declarations: nil, done: Undeclared{}, want: 0, wantErr: `the rounds declared done in the ledger were not counted: <nil>`},
		{name: "when declaredRounds with a legacy done record that cannot be read then returns the error", declarations: Counted{}, done: Unknowable{Err: errors.New("permission denied")}, want: 0, wantErr: `cannot read the done record in the ledger: permission denied`},
		{name: "when declaredRounds with a legacy done record that was not read then returns an error", declarations: Counted{}, done: nil, want: 0, wantErr: `the done record in the ledger was not read: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := declaredRounds(tt.declarations, tt.done)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %d, %v, want %d, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
