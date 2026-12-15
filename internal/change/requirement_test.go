//go:build small

package change

import (
	"regexp"
	"testing"
	"testing/quick"
)

func TestParseRequirementProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseRequirement with a changed file under .shampoo or .github beside files of a never rule then returns Always", property: func(names []string, file string, github bool) bool {
			protected := map[bool]string{false: ".shampoo/", true: ".github/"}[github] + file
			diff := protected + "\x00"
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			return ParseRequirement([]Ruling{ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, diff) == Requirement(Always{})
		}},
		{name: "when ParseRequirement with changed files that only a never rule without paths concerns then returns Never", property: func(first string, names []string) bool {
			diff := "x" + first + "\x00"
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			return ParseRequirement([]Ruling{ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, diff) == Requirement(Never{})
		}},
		{name: "when ParseRequirement with a never rule whose judge maps the exit of its check to applies then returns Never", property: func(code int, first string) bool {
			rule := Checked{HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{code: Applies{}}, Other: WorkflowFailure{}}}}
			return ParseRequirement([]Ruling{ByCheck{Rule: rule, Exited: Exited{Code: code}}}, "x"+first+"\x00") == Requirement(Never{})
		}},
		{name: "when ParseRequirement with a never rule whose judge maps the exit of its check to workflow-failure then returns Always", property: func(code int, first string) bool {
			rule := Checked{HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{code: WorkflowFailure{}}, Other: Applies{}}}}
			return ParseRequirement([]Ruling{ByCheck{Rule: rule, Exited: Exited{Code: code}}}, "x"+first+"\x00") == Requirement(Always{})
		}},
		{name: "when ParseRequirement with an always rule whose judge maps the exit of its check to not-applies beside a never rule then returns Never", property: func(code int, first string) bool {
			rule := Checked{HumanReview: Always{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{code: NotApplies{}}, Other: Applies{}}}}
			return ParseRequirement([]Ruling{ByCheck{Rule: rule, Exited: Exited{Code: code}}, ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, "x"+first+"\x00") == Requirement(Never{})
		}},
		{name: "when ParseRequirement with a never rule whose check did not run then returns Always", property: func(first string) bool {
			return ParseRequirement([]Ruling{Unrun{Rule: Checked{HumanReview: Never{}}}}, "x"+first+"\x00") == Requirement(Always{})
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
		{name: "when ParseRequirement with a change only to the files of an unchecked never rule then returns Never", rulings: []Ruling{ByPaths{Rule: Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}}, diff: "go.sum\x00", want: Never{}},
		{name: "when ParseRequirement with a change only to the files of a checked never rule judged applies then returns Never", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 0}}}, diff: "go.sum\x00", want: Never{}},
		{name: "when ParseRequirement with a checked never rule judged not-applies then returns Always", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 1}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with a checked never rule whose exit falls to other mapped to workflow-failure then returns Always", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", HumanReview: Never{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 127}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with a checked never rule whose judge command exits to applies then returns Never", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", HumanReview: Never{}, Judge: ByCommand{Command: "judge", Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 0}}}, diff: "go.sum\x00", want: Never{}},
		{name: "when ParseRequirement with a checked never rule judged by default then returns Always", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", HumanReview: Never{}, Judge: ByDefault{}}, Exited: Exited{Code: 0}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with an always rule judged applies beside a never rule then returns Always", rulings: []Ruling{ByCheck{Rule: Checked{Check: "dependency-bump", HumanReview: Always{}, Judge: ByExit{Exit: Exit{Codes: map[int]Judgment{0: Applies{}}, Other: WorkflowFailure{}}}}, Exited: Exited{Code: 0}}, ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with an unrun rule on another file beside a never rule then returns Never", rulings: []Ruling{Unrun{Rule: Checked{Check: "lockfile", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, HumanReview: Never{}}}, ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, diff: "go.sum\x00", want: Never{}},
		{name: "when ParseRequirement with no changed file then returns Always", rulings: []Ruling{ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, diff: "", want: Always{}},
		{name: "when ParseRequirement with a changed file no rule concerns then returns Always", rulings: []Ruling{ByPaths{Rule: Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}}, diff: "go.sum\x00greeting.go\x00", want: Always{}},
		{name: "when ParseRequirement with no rule then returns Always", rulings: nil, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with an always rule named before a never rule then returns Always", rulings: []Ruling{ByPaths{Rule: Unchecked{HumanReview: Always{}}}, ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with an always rule on another file beside a never rule then returns Never", rulings: []Ruling{ByPaths{Rule: Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, HumanReview: Always{}}}, ByPaths{Rule: Unchecked{HumanReview: Never{}}}}, diff: "go.sum\x00", want: Never{}},
		{name: "when ParseRequirement with two never rules on two files then returns Never", rulings: []Ruling{ByPaths{Rule: Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, HumanReview: Never{}}}, ByPaths{Rule: Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}}, diff: "go.mod\x00go.sum\x00", want: Never{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseRequirement(tt.rulings, tt.diff)

			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
