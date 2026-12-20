//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseCostVerdict(t *testing.T) {
	tests := []struct {
		name    string
		cost    CostCheck
		branch  string
		exited  Exited
		runErr  error
		want    CostVerdict
		wantErr string
	}{
		{name: "when ParseCostVerdict with no cost check then returns cheap without running anything", cost: Uncosted{}, branch: "add-greeting", exited: Exited{}, runErr: errors.New("ran"), want: Cheap{}, wantErr: `<nil>`},
		{name: "when ParseCostVerdict with a cost check exiting 0 then returns cheap", cost: CostedBy{Check: Check{Name: "costly", Command: "exit 0"}}, branch: "add-greeting", exited: Exited{Code: 0, Output: []byte("fine\n")}, runErr: nil, want: Cheap{}, wantErr: `<nil>`},
		{name: "when ParseCostVerdict with a cost check exiting 1 then returns costly with the change the check and its output", cost: CostedBy{Check: Check{Name: "costly", Command: "exit 1"}}, branch: "add-greeting", exited: Exited{Code: 1, Output: []byte("too costly\n")}, runErr: nil, want: Costly{Change: "add-greeting", Check: "costly", Output: "too costly\n"}, wantErr: `<nil>`},
		{name: "when ParseCostVerdict with a cost check exiting 2 then returns an error with the check and its output", cost: CostedBy{Check: Check{Name: "costly", Command: "exit 2"}}, branch: "add-greeting", exited: Exited{Code: 2, Output: []byte("broken\n")}, runErr: nil, want: nil, wantErr: "the cost check \"costly\" exited 2, which is neither 0 nor 1, so it judged nothing of the change; the change stays Merged, and aoni next runs the check again once it is repaired:\nbroken\n"},
		{name: "when ParseCostVerdict with a cost check exiting 127 then returns an error with the check and its output", cost: CostedBy{Check: Check{Name: "costly", Command: "missing"}}, branch: "add-greeting", exited: Exited{Code: 127, Output: []byte("sh: missing: not found\n")}, runErr: nil, want: nil, wantErr: "the cost check \"costly\" exited 127, which is neither 0 nor 1, so it judged nothing of the change; the change stays Merged, and aoni next runs the check again once it is repaired:\nsh: missing: not found\n"},
		{name: "when ParseCostVerdict with a cost check that cannot be run then returns an error naming it", cost: CostedBy{Check: Check{Name: "costly", Command: "exit 1"}}, branch: "add-greeting", exited: Exited{}, runErr: errors.New("no temporary directory"), want: nil, wantErr: `cannot run the cost check "costly": no temporary directory`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCostVerdict(tt.cost, tt.branch, func(Command) (Exited, error) { return tt.exited, tt.runErr })

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseCostVerdictCommand(t *testing.T) {
	tests := []struct {
		name   string
		cost   CostCheck
		branch string
		want   []Command
	}{
		{name: "when ParseCostVerdict with a cost check then returns its verdict running its command once", cost: CostedBy{Check: Check{Name: "costly", Command: "scripts/costly.sh <records>"}}, branch: "add-greeting", want: []Command{"scripts/costly.sh <records>"}},
		{name: "when ParseCostVerdict with no cost check then returns its verdict running no command", cost: Uncosted{}, branch: "add-greeting", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ran []Command

			_, err := ParseCostVerdict(tt.cost, tt.branch, func(command Command) (Exited, error) {
				ran = append(ran, command)
				return Exited{}, nil
			})

			if !reflect.DeepEqual(ran, tt.want) || err != nil {
				t.Errorf("got %v, %v, want %v, <nil>", ran, err, tt.want)
			}
		})
	}
}

func TestIsZero(t *testing.T) {
	tests := []struct {
		name    string
		verdict CostVerdict
		want    bool
	}{
		{name: "when IsZero with cheap then returns true", verdict: Cheap{}, want: true},
		{name: "when IsZero with costly then returns false", verdict: Costly{Change: "add-greeting", Check: "costly", Output: "too costly\n"}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.verdict.IsZero()

			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
