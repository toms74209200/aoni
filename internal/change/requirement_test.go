//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"testing"
	"testing/quick"
)

func TestParseRequirementProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseRequirement with a changed file under .shampoo or .github beside files of an applying never rule then returns Always running nothing", property: func(names []string, file string, github bool) bool {
			protected := map[bool]string{false: ".shampoo/", true: ".github/"}[github] + file
			diff := protected + "\x00"
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			runs := 0
			got, err := ParseRequirement([]Check{{Name: "c", Command: "c"}}, []Rule{Checked{Check: "c", Judge: ByExit{Rule: "r", Exit: Exit{Codes: map[int]Judgment{}, Other: Applies{}}}, HumanReview: Never{}}}, diff, func(Command) (Exited, error) {
				runs++
				return Exited{}, nil
			})
			return err == nil && got == Requirement(Always{}) && runs == 0
		}},
		{name: "when ParseRequirement with changed files that only an applying never rule without paths concerns then returns Never running its check once", property: func(first string, names []string, code int) bool {
			diff := "x" + first + "\x00"
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			runs := 0
			got, err := ParseRequirement([]Check{{Name: "c", Command: "c"}}, []Rule{Checked{Check: "c", Judge: ByExit{Rule: "r", Exit: Exit{Codes: map[int]Judgment{code: Applies{}}, Other: NotApplies{}}}, HumanReview: Never{}}}, diff, func(Command) (Exited, error) {
				runs++
				return Exited{Code: code}, nil
			})
			return err == nil && got == Requirement(Never{}) && runs == 1
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseRequirement(t *testing.T) {
	tests := []struct {
		name     string
		checks   []Check
		rules    []Rule
		diff     string
		exits    map[Command]Exited
		failing  map[Command]error
		want     Requirement
		wantErr  string
		wantRuns []Command
	}{
		{name: "when ParseRequirement with a change only to the files of an applying never rule then returns Never after running its check", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}}, rules: []Rule{Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 0}}, want: Never{}, wantErr: `<nil>`, wantRuns: []Command{"scripts/dependency-bump.sh"}},
		{name: "when ParseRequirement with no changed file then returns Always running nothing", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}}, rules: []Rule{Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}}, diff: "", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 0}}, want: Always{}, wantErr: `<nil>`, wantRuns: nil},
		{name: "when ParseRequirement with a changed file no never rule concerns then returns Always running nothing", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}}, rules: []Rule{Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}}, diff: "go.sum\x00greeting.go\x00", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 0}}, want: Always{}, wantErr: `<nil>`, wantRuns: nil},
		{name: "when ParseRequirement with a never rule whose check finds it does not apply then returns Always", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}}, rules: []Rule{Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 1}}, want: Always{}, wantErr: `<nil>`, wantRuns: []Command{"scripts/dependency-bump.sh"}},
		{name: "when ParseRequirement with an exit the judge maps only through other to applies then returns Never", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}}, rules: []Rule{Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{1: NotApplies{}}, Other: Applies{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 7}}, want: Never{}, wantErr: `<nil>`, wantRuns: []Command{"scripts/dependency-bump.sh"}},
		{name: "when ParseRequirement with an applying never rule and an applying always rule on one file then returns Always", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}, {Name: "lockfile", Command: "scripts/lockfile.sh"}}, rules: []Rule{Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}, Checked{Check: "lockfile", Judge: ByExit{Rule: "lockfile-review", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Always{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 0}, "scripts/lockfile.sh": {Code: 0}}, want: Always{}, wantErr: `<nil>`, wantRuns: []Command{"scripts/dependency-bump.sh", "scripts/lockfile.sh"}},
		{name: "when ParseRequirement with an applying always rule named before an applying never rule then returns Always", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}, {Name: "lockfile", Command: "scripts/lockfile.sh"}}, rules: []Rule{Checked{Check: "lockfile", Judge: ByExit{Rule: "lockfile-review", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Always{}}, Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 0}, "scripts/lockfile.sh": {Code: 0}}, want: Always{}, wantErr: `<nil>`, wantRuns: []Command{"scripts/lockfile.sh"}},
		{name: "when ParseRequirement with an applying never rule and an always rule that does not apply then returns Never", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}, {Name: "lockfile", Command: "scripts/lockfile.sh"}}, rules: []Rule{Checked{Check: "lockfile", Judge: ByExit{Rule: "lockfile-review", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}, HumanReview: Always{}}, Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 0}, "scripts/lockfile.sh": {Code: 1}}, want: Never{}, wantErr: `<nil>`, wantRuns: []Command{"scripts/lockfile.sh", "scripts/dependency-bump.sh"}},
		{name: "when ParseRequirement with two never rules sharing a check on two files then returns Never running the check once", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}}, rules: []Rule{Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, Judge: ByExit{Rule: "module-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}, Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}}, diff: "go.mod\x00go.sum\x00", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 0}}, want: Never{}, wantErr: `<nil>`, wantRuns: []Command{"scripts/dependency-bump.sh"}},
		{name: "when ParseRequirement with a never rule judged by a command mapping its exit to applies then returns Never after running the check and the judge", checks: []Check{{Name: "test", Command: "go test ./..."}}, rules: []Rule{Checked{Check: "test", Judge: ByCommand{Rule: "coverage", Command: "scripts/judge-coverage.sh", Exit: Exit{Codes: map[int]Judgment{3: Applies{}}, Other: NotApplies{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"go test ./...": {Code: 0}, "scripts/judge-coverage.sh": {Code: 3}}, want: Never{}, wantErr: `<nil>`, wantRuns: []Command{"go test ./...", "scripts/judge-coverage.sh"}},
		{name: "when ParseRequirement with a never rule judged by default then returns Always as it never applies", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}}, rules: []Rule{Checked{Check: "dependency-bump", Judge: ByDefault{}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 0}}, want: Always{}, wantErr: `<nil>`, wantRuns: []Command{"scripts/dependency-bump.sh"}},
		{name: "when ParseRequirement with a never rule pointing to a check not configured then returns Always running nothing", checks: []Check{{Name: "lint", Command: "scripts/lint.sh"}}, rules: []Rule{Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"scripts/lint.sh": {Code: 0}}, want: Always{}, wantErr: `<nil>`, wantRuns: nil},
		{name: "when ParseRequirement with an unchecked rule beside an applying never rule then returns Never", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}}, rules: []Rule{Unchecked{}, Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"scripts/dependency-bump.sh": {Code: 0}}, want: Never{}, wantErr: `<nil>`, wantRuns: []Command{"scripts/dependency-bump.sh"}},
		{name: "when ParseRequirement with a check that cannot run then returns an error naming the check", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh"}}, rules: []Rule{Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", failing: map[Command]error{"scripts/dependency-bump.sh": errors.New("exec: \"sh\": executable file not found in $PATH")}, want: nil, wantErr: `cannot run the check "dependency-bump": exec: "sh": executable file not found in $PATH`, wantRuns: []Command{"scripts/dependency-bump.sh"}},
		{name: "when ParseRequirement with a judge command that cannot run then returns an error naming the rule", checks: []Check{{Name: "test", Command: "go test ./..."}}, rules: []Rule{Checked{Check: "test", Judge: ByCommand{Rule: "coverage", Command: "scripts/judge-coverage.sh", Exit: Exit{Codes: map[int]Judgment{3: Applies{}}, Other: NotApplies{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"go test ./...": {Code: 0}}, failing: map[Command]error{"scripts/judge-coverage.sh": errors.New("exec: \"sh\": executable file not found in $PATH")}, want: nil, wantErr: `cannot run the judge of the rule "coverage": exec: "sh": executable file not found in $PATH`, wantRuns: []Command{"go test ./...", "scripts/judge-coverage.sh"}},
		{name: "when ParseRequirement with an applying never rule whose check needs a failing check then returns Never running the needed check first", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh", Needs: []string{"build"}}, {Name: "build", Command: "go build ./..."}}, rules: []Rule{Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", exits: map[Command]Exited{"go build ./...": {Code: 1}, "scripts/dependency-bump.sh": {Code: 0}}, want: Never{}, wantErr: `<nil>`, wantRuns: []Command{"go build ./...", "scripts/dependency-bump.sh"}},
		{name: "when ParseRequirement with two never rules on two files whose checks need one check then returns Never running the needed check once", checks: []Check{{Name: "module-bump", Command: "scripts/module-bump.sh", Needs: []string{"build"}}, {Name: "dependency-bump", Command: "scripts/dependency-bump.sh", Needs: []string{"build"}}, {Name: "build", Command: "go build ./..."}}, rules: []Rule{Checked{Check: "module-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, Judge: ByExit{Rule: "module-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}, HumanReview: Never{}}, Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}, HumanReview: Never{}}}, diff: "go.mod\x00go.sum\x00", exits: map[Command]Exited{"go build ./...": {Code: 0}, "scripts/module-bump.sh": {Code: 0}, "scripts/dependency-bump.sh": {Code: 0}}, want: Never{}, wantErr: `<nil>`, wantRuns: []Command{"go build ./...", "scripts/module-bump.sh", "scripts/dependency-bump.sh"}},
		{name: "when ParseRequirement with a never rule whose check needs a check not configured then returns an error naming both", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh", Needs: []string{"build"}}}, rules: []Rule{Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", want: nil, wantErr: `the check "dependency-bump" needs the check "build", which is not configured`, wantRuns: nil},
		{name: "when ParseRequirement with a never rule whose needed check cannot run then returns an error naming the needed check", checks: []Check{{Name: "dependency-bump", Command: "scripts/dependency-bump.sh", Needs: []string{"build"}}, {Name: "build", Command: "go build ./..."}}, rules: []Rule{Checked{Check: "dependency-bump", Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}, HumanReview: Never{}}}, diff: "go.sum\x00", failing: map[Command]error{"go build ./...": errors.New("exec: \"sh\": executable file not found in $PATH")}, want: nil, wantErr: `cannot run the check "build": exec: "sh": executable file not found in $PATH`, wantRuns: []Command{"go build ./..."}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var runs []Command
			run := func(command Command) (Exited, error) {
				runs = append(runs, command)
				return tt.exits[command], tt.failing[command]
			}

			got, err := ParseRequirement(tt.checks, tt.rules, tt.diff, run)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(runs, tt.wantRuns) {
				t.Errorf("got %#v, %v, runs %q, want %#v, %v, runs %q", got, err, runs, tt.want, tt.wantErr, tt.wantRuns)
			}
		})
	}
}
