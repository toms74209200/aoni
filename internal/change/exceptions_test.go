//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseExceptions(t *testing.T) {
	tests := []struct {
		name    string
		written []Written
		judged  []Judged
		want    Excepting
		wantErr error
	}{
		{name: "when ParseExceptions with no exceptions then returns the judged as they are", written: nil, judged: []Judged{DefaultJudged{Check: "build", Exited: Exited{Code: 0}}, ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Excepting{Judged: []Judged{DefaultJudged{Check: "build", Exited: Exited{Code: 0}}, ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, Exceeded: []Exceeded{}}, wantErr: nil},
		{name: "when ParseExceptions with exceptions at their limit then returns none exceeded", written: []Written{{Check: "lint", Exceptions: RuleExceptions{Rule: "linter", Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 3}}, Read: Present{Content: []byte("a\nb\nc\n")}}}, judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Excepting{Judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, Exceeded: []Exceeded{}}, wantErr: nil},
		{name: "when ParseExceptions with exceptions over their limit then returns them exceeded", written: []Written{{Check: "lint", Exceptions: RuleExceptions{Rule: "linter", Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 3}}, Read: Present{Content: []byte("a\nb\nc\nd")}}}, judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Excepting{Judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, Exceeded: []Exceeded{{Rule: "linter", File: "out/lint.txt", Exceptions: 4, Limit: 3}}}, wantErr: nil},
		{name: "when ParseExceptions with empty lines then returns them not counted", written: []Written{{Check: "lint", Exceptions: RuleExceptions{Rule: "linter", Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 3}}, Read: Present{Content: []byte("a\n\nb\n \nc\n\n")}}}, judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Excepting{Judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, Exceeded: []Exceeded{}}, wantErr: nil},
		{name: "when ParseExceptions with one exception under a limit of 0 then returns it exceeded", written: []Written{{Check: "lint", Exceptions: RuleExceptions{Rule: "linter", Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 0}}, Read: Present{Content: []byte("a\n")}}}, judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Excepting{Judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, Exceeded: []Exceeded{{Rule: "linter", File: "out/lint.txt", Exceptions: 1, Limit: 0}}}, wantErr: nil},
		{name: "when ParseExceptions with an empty file under a limit of 0 then returns none exceeded", written: []Written{{Check: "lint", Exceptions: RuleExceptions{Rule: "linter", Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 0}}, Read: Present{Content: []byte{}}}}, judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Excepting{Judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, Exceeded: []Exceeded{}}, wantErr: nil},
		{name: "when ParseExceptions with a file not written then returns the judgment of its rule replaced", written: []Written{{Check: "lint", Exceptions: RuleExceptions{Rule: "linter", Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 3}}, Read: Absent{}}}, judged: []Judged{DefaultJudged{Check: "build", Exited: Exited{Code: 0}}, ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}, ExitJudged{Check: "lint", Judge: ByExit{Rule: "mocks", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Excepting{Judged: []Judged{DefaultJudged{Check: "build", Exited: Exited{Code: 0}}, UnwrittenJudged{Check: "lint", Rule: "linter", File: "out/lint.txt"}, ExitJudged{Check: "lint", Judge: ByExit{Rule: "mocks", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, Exceeded: []Exceeded{}}, wantErr: nil},
		{name: "when ParseExceptions with a file not written for a rule with a judge command then returns its judgment replaced", written: []Written{{Check: "lint", Exceptions: RuleExceptions{Rule: "linter", Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 3}}, Read: Absent{}}}, judged: []Judged{CommandJudged{Check: "lint", Judge: ByCommand{Rule: "linter", Command: "judge.sh", Exit: Exit{Other: WorkflowFailure{}}}, Verdict: Exited{Code: 0}}}, want: Excepting{Judged: []Judged{UnwrittenJudged{Check: "lint", Rule: "linter", File: "out/lint.txt"}}, Exceeded: []Exceeded{}}, wantErr: nil},
		{name: "when ParseExceptions with a file that cannot be read then returns the error", written: []Written{{Check: "lint", Exceptions: RuleExceptions{Rule: "linter", Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 3}}, Read: Unreadable{Err: errors.New("permission denied")}}}, judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Excepting{}, wantErr: errors.New("cannot read \"out/lint.txt\", the exceptions file of the rule \"linter\": permission denied")},
		{name: "when ParseExceptions with a file not read then returns an error", written: []Written{{Check: "lint", Exceptions: RuleExceptions{Rule: "linter", Exceptions: ExceptionsFile{File: "out/lint.txt", Limit: 3}}, Read: nil}}, judged: []Judged{ExitJudged{Check: "lint", Judge: ByExit{Rule: "linter", Exit: Exit{Codes: map[int]Judgment{1: TaskFailure{}}, Other: WorkflowFailure{}}}, Exited: Exited{Code: 1}}}, want: Excepting{}, wantErr: errors.New("\"out/lint.txt\", the exceptions file of the rule \"linter\", was not read: <nil>")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseExceptions(tt.written, tt.judged)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
