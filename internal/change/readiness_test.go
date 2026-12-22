//go:build small

package change

import (
	"testing"
)

func TestParseReadiness(t *testing.T) {
	exit := Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}, 3: Charges{}}, Other: WorkflowFailure{}}
	tests := []struct {
		name   string
		check  Check
		judged []Judged
		want   Readiness
	}{
		{name: "when ParseReadiness with nothing judged then returns Ready", check: Check{Name: "acceptance", Needs: []string{"build"}}, judged: nil, want: Ready{}},
		{name: "when ParseReadiness with a failed check not needed then returns Ready", check: Check{Name: "acceptance", Needs: []string{"build"}}, judged: []Judged{DefaultJudged{Check: "build"}, DefaultJudged{Check: "lint", Exited: Exited{Code: 1}}}, want: Ready{}},
		{name: "when ParseReadiness with a skipped check not needed then returns Ready", check: Check{Name: "acceptance", Needs: []string{"build"}}, judged: []Judged{DefaultJudged{Check: "lint", Exited: Exited{Code: 1}}, SkippedCheck{Check: "image", Failed: "lint"}, DefaultJudged{Check: "build"}}, want: Ready{}},
		{name: "when ParseReadiness with a needed check judged by default exiting 1 then returns SkippedCheck for it", check: Check{Name: "acceptance", Needs: []string{"build"}}, judged: []Judged{DefaultJudged{Check: "build", Exited: Exited{Code: 1}}}, want: SkippedCheck{Check: "acceptance", Failed: "build"}},
		{name: "when ParseReadiness with a needed check that misbehaved then returns SkippedCheck for it", check: Check{Name: "acceptance", Needs: []string{"build"}}, judged: []Judged{ExitJudged{Check: "build", Judge: ByExit{Rule: "compiles", Exit: exit}, Exited: Exited{Code: 2}}}, want: SkippedCheck{Check: "acceptance", Failed: "build"}},
		{name: "when ParseReadiness with a needed check charging a budget then returns Ready", check: Check{Name: "acceptance", Needs: []string{"build"}}, judged: []Judged{ExitJudged{Check: "build", Judge: ByExit{Rule: "compiles", Exit: exit}, Exited: Exited{Code: 3}}}, want: Ready{}},
		{name: "when ParseReadiness with a needed check that only its second rule fails then returns SkippedCheck for it", check: Check{Name: "acceptance", Needs: []string{"build"}}, judged: []Judged{ExitJudged{Check: "build", Judge: ByExit{Rule: "compiles", Exit: exit}}, CommandJudged{Check: "build", Judge: ByCommand{Rule: "coverage", Exit: exit}, Verdict: Exited{Code: 1}}}, want: SkippedCheck{Check: "acceptance", Failed: "build"}},
		{name: "when ParseReadiness with a needed check that did not write its exceptions file then returns SkippedCheck for it", check: Check{Name: "acceptance", Needs: []string{"build"}}, judged: []Judged{UnwrittenJudged{Check: "build", Rule: "compiles", File: "out/build.txt"}}, want: SkippedCheck{Check: "acceptance", Failed: "build"}},
		{name: "when ParseReadiness with a needed check skipped then returns SkippedCheck for the check that failed", check: Check{Name: "acceptance", Needs: []string{"image"}}, judged: []Judged{DefaultJudged{Check: "build", Exited: Exited{Code: 1}}, SkippedCheck{Check: "image", Failed: "build"}}, want: SkippedCheck{Check: "acceptance", Failed: "build"}},
		{name: "when ParseReadiness with two needed checks failed then returns SkippedCheck for the first to run", check: Check{Name: "acceptance", Needs: []string{"lint", "build"}}, judged: []Judged{DefaultJudged{Check: "build", Exited: Exited{Code: 1}}, DefaultJudged{Check: "lint", Exited: Exited{Code: 1}}}, want: SkippedCheck{Check: "acceptance", Failed: "build"}},
		{name: "when ParseReadiness with a needed check skipped for a check run before a needed failed one then returns SkippedCheck for the first to run", check: Check{Name: "acceptance", Needs: []string{"lint", "image"}}, judged: []Judged{DefaultJudged{Check: "build", Exited: Exited{Code: 1}}, DefaultJudged{Check: "lint", Exited: Exited{Code: 1}}, SkippedCheck{Check: "image", Failed: "build"}}, want: SkippedCheck{Check: "acceptance", Failed: "build"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseReadiness(tt.check, tt.judged)

			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
