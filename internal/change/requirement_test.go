//go:build small

package change

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"regexp"
	"testing"
	"testing/quick"
)

func TestParseRequirementProperties(t *testing.T) {
	skips := map[bool]Skip{true: Skipped{}, false: Unskipped{}}
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseRequirement with a changed file under .shampoo or .github beside files of a never rule then returns Always", property: func(names []string, file string, github bool, skipped bool) bool {
			protected := map[bool]string{false: ".shampoo/", true: ".github/"}[github] + file
			diff := protected + "\x00"
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			return ParseRequirement([]Ruling{ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Never{}}}}, diff, skips[skipped]) == Requirement(Always{})
		}},
		{name: "when ParseRequirement with changed files that only a never rule without paths concerns then returns Waived naming the rule", property: func(first string, names []string, skipped bool) bool {
			diff := "x" + first + "\x00"
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			return reflect.DeepEqual(ParseRequirement([]Ruling{ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Never{}}}}, diff, skips[skipped]), Requirement(Waived{Rules: []string{"dependency-updates"}}))
		}},
		{name: "when ParseRequirement with a never rule whose judge maps the exit of its check to applies then returns Waived naming the rule", property: func(code int, first string, skipped bool) bool {
			rule := Checked{Name: "dependency-updates", HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{code: Applies{}}, Other: WorkflowFailure{}}}}
			return reflect.DeepEqual(ParseRequirement([]Ruling{ByCheck{Rule: rule, Exited: Exited{Code: code}}}, "x"+first+"\x00", skips[skipped]), Requirement(Waived{Rules: []string{"dependency-updates"}}))
		}},
		{name: "when ParseRequirement with a never rule whose judge maps the exit of its check to workflow-failure then returns Always", property: func(code int, first string, skipped bool) bool {
			rule := Checked{Name: "dependency-updates", HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{code: WorkflowFailure{}}, Other: Applies{}}}}
			return ParseRequirement([]Ruling{ByCheck{Rule: rule, Exited: Exited{Code: code}}}, "x"+first+"\x00", skips[skipped]) == Requirement(Always{})
		}},
		{name: "when ParseRequirement with an always rule whose judge maps the exit of its check to not-applies beside a never rule then returns Waived naming the rule", property: func(code int, first string, skipped bool) bool {
			rule := Checked{HumanReview: Always{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{code: NotApplies{}}, Other: Applies{}}}}
			return reflect.DeepEqual(ParseRequirement([]Ruling{ByCheck{Rule: rule, Exited: Exited{Code: code}}, ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Never{}}}}, "x"+first+"\x00", skips[skipped]), Requirement(Waived{Rules: []string{"dependency-updates"}}))
		}},
		{name: "when ParseRequirement with a never rule whose check did not run then returns Always", property: func(first string, skipped bool) bool {
			return ParseRequirement([]Ruling{Unrun{Rule: Checked{Name: "dependency-updates", HumanReview: Never{}}}}, "x"+first+"\x00", skips[skipped]) == Requirement(Always{})
		}},
		{name: "when ParseRequirement with changed files that only an agreed rule without paths concerns with the skip then returns Waived naming the rule", property: func(first string, names []string) bool {
			diff := "x" + first + "\x00"
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			return reflect.DeepEqual(ParseRequirement([]Ruling{ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Agreed{}}}}, diff, Skipped{}), Requirement(Waived{Rules: []string{"dependency-updates"}}))
		}},
		{name: "when ParseRequirement with changed files that only an agreed rule without paths concerns without the skip then returns Always", property: func(first string, names []string) bool {
			diff := "x" + first + "\x00"
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			return ParseRequirement([]Ruling{ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Agreed{}}}}, diff, Unskipped{}) == Requirement(Always{})
		}},
		{name: "when ParseRequirement with a changed file under .shampoo or .github beside files of an agreed rule with the skip then returns Always", property: func(names []string, file string, github bool) bool {
			diff := map[bool]string{false: ".shampoo/", true: ".github/"}[github] + file + "\x00"
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			return ParseRequirement([]Ruling{ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Agreed{}}}}, diff, Skipped{}) == Requirement(Always{})
		}},
		{name: "when ParseRequirement with an agreed rule whose judge maps the exit of its check to applies with the skip then returns Waived naming the rule", property: func(code int, first string) bool {
			rule := Checked{Name: "dependency-updates", HumanReview: Agreed{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{code: Applies{}}, Other: WorkflowFailure{}}}}
			return reflect.DeepEqual(ParseRequirement([]Ruling{ByCheck{Rule: rule, Exited: Exited{Code: code}}}, "x"+first+"\x00", Skipped{}), Requirement(Waived{Rules: []string{"dependency-updates"}}))
		}},
		{name: "when ParseRequirement with an agreed rule whose judge maps the exit of its check to not-applies with the skip then returns Always", property: func(code int, first string) bool {
			rule := Checked{Name: "dependency-updates", HumanReview: Agreed{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{code: NotApplies{}}, Other: Applies{}}}}
			return ParseRequirement([]Ruling{ByCheck{Rule: rule, Exited: Exited{Code: code}}}, "x"+first+"\x00", Skipped{}) == Requirement(Always{})
		}},
		{name: "when ParseRequirement with an agreed rule beside an always rule on the same files with the skip then returns Always", property: func(first string) bool {
			return ParseRequirement([]Ruling{ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Agreed{}}}, ByPaths{Rule: Unchecked{HumanReview: Always{}}}}, "x"+first+"\x00", Skipped{}) == Requirement(Always{})
		}},
		{name: "when ParseRequirement with an agreed rule beside a never rule on the same files with the skip then returns Waived naming both", property: func(first string) bool {
			return reflect.DeepEqual(ParseRequirement([]Ruling{ByPaths{Rule: Unchecked{Name: "lock-files", HumanReview: Never{}}}, ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Agreed{}}}}, "x"+first+"\x00", Skipped{}), Requirement(Waived{Rules: []string{"dependency-updates", "lock-files"}}))
		}},
		{name: "when ParseRequirement with a changed file no agreed rule concerns with the skip then returns Always", property: func(first string) bool {
			rule := Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Agreed{}}
			return ParseRequirement([]Ruling{ByPaths{Rule: rule}}, "go.sum\x00x"+first+"\x00", Skipped{}) == Requirement(Always{})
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
		name    string
		rulings []Ruling
		diff    string
		want    Requirement
	}{
		{name: "when ParseRequirement with a change only to the files of an unchecked never rule then returns Waived naming the rule", rulings: []Ruling{ByPaths{Rule: Unchecked{Name: "dependency-updates", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}}, diff: "go.sum\x00", want: Waived{Rules: []string{"dependency-updates"}}},
		{name: "when ParseRequirement with a change only to the files of a checked never rule judged applies then returns Waived naming the rule", rulings: []Ruling{ByCheck{Rule: Checked{Name: "dependency-updates", Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 0}}}, diff: "go.sum\x00", want: Waived{Rules: []string{"dependency-updates"}}},
		{name: "when ParseRequirement with a checked never rule judged not-applies then returns Always", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 1}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with a checked never rule whose exit falls to other mapped to workflow-failure then returns Always", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 127}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with a checked never rule whose judge command exits to applies then returns Waived naming the rule", rulings: []Ruling{ByCheck{Rule: Checked{Name: "dependency-updates", Check: "dependency-bump", HumanReview: Never{}, Judge: ByCommand{Command: "judge", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 0}}}, diff: "go.sum\x00", want: Waived{Rules: []string{"dependency-updates"}}},
		{name: "when ParseRequirement with a checked never rule judged by default then returns Always", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", HumanReview: Never{}, Judge: ByDefault{}}, Exited: Exited{Code: 0}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with an always rule judged applies beside a never rule then returns Always", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", HumanReview: Always{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 0}}, ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with an unrun rule on another file beside a never rule then returns Waived naming the never rule", rulings: []Ruling{Unrun{Rule: Checked{Check: "lockfile", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, HumanReview: Never{}}}, ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Never{}}}}, diff: "go.sum\x00", want: Waived{Rules: []string{"dependency-updates"}}},
		{name: "when ParseRequirement with a checked always rule judged workflow-failure on another file beside a never rule then returns Waived naming the never rule", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, HumanReview: Always{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 2}}, ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Never{}}}}, diff: "go.sum\x00", want: Waived{Rules: []string{"dependency-updates"}}},
		{name: "when ParseRequirement with no changed file then returns Always", rulings: []Ruling{ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, diff: "", want: Always{}},
		{name: "when ParseRequirement with a changed file no rule concerns then returns Always", rulings: []Ruling{ByPaths{Rule: Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}}, diff: "go.sum\x00greeting.go\x00", want: Always{}},
		{name: "when ParseRequirement with no rule then returns Always", rulings: nil, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with an always rule named before a never rule then returns Always", rulings: []Ruling{ByPaths{Rule: Unchecked{HumanReview: Always{}}}, ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with an always rule on another file beside a never rule then returns Waived naming the never rule", rulings: []Ruling{ByPaths{Rule: Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, HumanReview: Always{}}}, ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Never{}}}}, diff: "go.sum\x00", want: Waived{Rules: []string{"dependency-updates"}}},
		{name: "when ParseRequirement with two never rules on two files then returns Waived naming both in the order of their names", rulings: []Ruling{ByPaths{Rule: Unchecked{Name: "go-modules", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, HumanReview: Never{}}}, ByPaths{Rule: Unchecked{Name: "dependency-updates", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}}, diff: "go.mod\x00go.sum\x00", want: Waived{Rules: []string{"dependency-updates", "go-modules"}}},
		{name: "when ParseRequirement with a never rule on a file the change left unchanged beside a never rule then returns Waived naming the rule of the changed file only", rulings: []Ruling{ByPaths{Rule: Unchecked{Name: "dependency-updates", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}, ByPaths{Rule: Unchecked{Name: "go-modules", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, HumanReview: Never{}}}}, diff: "go.sum\x00", want: Waived{Rules: []string{"dependency-updates"}}},
		{name: "when ParseRequirement with a never rule judged not-applies beside a never rule then returns Waived naming the rule that applies only", rulings: []Ruling{ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Never{}}}, ByCheck{Rule: Checked{Name: "lock-files", Check: "lock", HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: NotApplies{}}}}, Exited: Exited{Code: 1}}}, diff: "go.sum\x00", want: Waived{Rules: []string{"dependency-updates"}}},
		{name: "when ParseRequirement with two never rules on the same changed files then returns Waived naming each once in the order of their names", rulings: []Ruling{ByPaths{Rule: Unchecked{Name: "lock-files", HumanReview: Never{}}}, ByPaths{Rule: Unchecked{Name: "dependency-updates", HumanReview: Never{}}}}, diff: "go.mod\x00go.sum\x00", want: Waived{Rules: []string{"dependency-updates", "lock-files"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := []Requirement{ParseRequirement(tt.rulings, tt.diff, Skipped{}), ParseRequirement(tt.rulings, tt.diff, Unskipped{})}

			if !reflect.DeepEqual(got, []Requirement{tt.want, tt.want}) {
				t.Errorf("got %#v, want %#v under either skip", got, tt.want)
			}
		})
	}
}

func TestParseRulings(t *testing.T) {
	tests := []struct {
		name    string
		checks  []Check
		rules   []Rule
		checked map[string]Attempt
		judged  map[string]Attempt
		want    []Ruling
	}{
		{name: "when ParseRulings with an unchecked rule then returns it ruled by its paths", checks: nil, rules: []Rule{Unchecked{HumanReview: Never{}}}, checked: nil, judged: nil, want: []Ruling{ByPaths{Rule: Unchecked{HumanReview: Never{}}}}},
		{name: "when ParseRulings with a rule whose check is not configured then returns it unrun naming the check", checks: []Check{{Name: "lint"}}, rules: []Rule{Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}}, checked: map[string]Attempt{"lint": Exited{Code: 0}}, judged: nil, want: []Ruling{Unrun{Rule: Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}, Err: errors.New(`the check "bump" is not configured`)}}},
		{name: "when ParseRulings with a rule whose check needs passed then returns it ruled by the exit of its check", checks: []Check{{Name: "bump", Needs: []string{"build"}}, {Name: "build", Needs: []string{"fetch"}}, {Name: "fetch"}}, rules: []Rule{Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}}, checked: map[string]Attempt{"bump": Exited{Code: 3}, "build": Exited{Code: 0}, "fetch": Exited{Code: 0}}, judged: nil, want: []Ruling{ByCheck{Rule: Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}, Exited: Exited{Code: 3}}}},
		{name: "when ParseRulings with a rule whose check needs a check that needs a failing one then returns it unrun naming the failing need", checks: []Check{{Name: "bump", Needs: []string{"build"}}, {Name: "build", Needs: []string{"fetch"}}, {Name: "fetch"}}, rules: []Rule{Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}}, checked: map[string]Attempt{"bump": Exited{Code: 0}, "build": Exited{Code: 0}, "fetch": Exited{Code: 1}}, judged: nil, want: []Ruling{Unrun{Rule: Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}, Err: errors.New(`the check "bump" needs the check "fetch", which did not pass`)}}},
		{name: "when ParseRulings with a rule whose check needs a check that could not run then returns it unrun naming the need", checks: []Check{{Name: "bump", Needs: []string{"build"}}, {Name: "build"}}, rules: []Rule{Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}}, checked: map[string]Attempt{"bump": Exited{Code: 0}, "build": Unrunnable{Err: fs.ErrPermission}}, judged: nil, want: []Ruling{Unrun{Rule: Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}, Err: errors.New(`the check "bump" needs the check "build", which did not pass`)}}},
		{name: "when ParseRulings with a rule whose check could not run then returns it unrun with the error", checks: []Check{{Name: "bump"}}, rules: []Rule{Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}}, checked: map[string]Attempt{"bump": Unrunnable{Err: fs.ErrPermission}}, judged: nil, want: []Ruling{Unrun{Rule: Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}, Err: errors.New(`cannot run the check "bump": permission denied`)}}},
		{name: "when ParseRulings with a rule whose check did not run then returns it unrun", checks: []Check{{Name: "bump"}}, rules: []Rule{Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}}, checked: nil, judged: nil, want: []Ruling{Unrun{Rule: Checked{Name: "dependency-updates", Check: "bump", HumanReview: Never{}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Other: Applies{}}}}, Err: errors.New(`the check "bump" did not run`)}}},
		{name: "when ParseRulings with a rule judged by a command then returns it ruled by the exit of the judge", checks: []Check{{Name: "bump"}}, rules: []Rule{Checked{Name: "patch-updates", Check: "bump", HumanReview: Never{}, Judge: ByCommand{Rule: "patch-updates", Command: "scripts/judge.sh", Exit: Exit{Other: Applies{}}}}}, checked: map[string]Attempt{"bump": Exited{Code: 0}}, judged: map[string]Attempt{"patch-updates": Exited{Code: 4}}, want: []Ruling{ByCheck{Rule: Checked{Name: "patch-updates", Check: "bump", HumanReview: Never{}, Judge: ByCommand{Rule: "patch-updates", Command: "scripts/judge.sh", Exit: Exit{Other: Applies{}}}}, Exited: Exited{Code: 4}}}},
		{name: "when ParseRulings with a rule whose judge command could not run then returns it unrun with the error", checks: []Check{{Name: "bump"}}, rules: []Rule{Checked{Name: "patch-updates", Check: "bump", HumanReview: Never{}, Judge: ByCommand{Rule: "patch-updates", Command: "scripts/judge.sh", Exit: Exit{Other: Applies{}}}}}, checked: map[string]Attempt{"bump": Exited{Code: 0}}, judged: map[string]Attempt{"patch-updates": Unrunnable{Err: fs.ErrPermission}}, want: []Ruling{Unrun{Rule: Checked{Name: "patch-updates", Check: "bump", HumanReview: Never{}, Judge: ByCommand{Rule: "patch-updates", Command: "scripts/judge.sh", Exit: Exit{Other: Applies{}}}}, Err: errors.New(`cannot run the judge after the check "bump": permission denied`)}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseRulings(tt.checks, tt.rules, tt.checked, tt.judged)

			if fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
