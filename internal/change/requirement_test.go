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
			return ParseRequirement([]Rule{Unchecked{HumanReview: Never{}}}, diff) == Requirement(Always{})
		}},
		{name: "when ParseRequirement with changed files that only a never rule without paths concerns then returns Never", property: func(first string, names []string) bool {
			diff := "x" + first + "\x00"
			for _, name := range names {
				diff += "x" + name + "\x00"
			}
			return ParseRequirement([]Rule{Unchecked{HumanReview: Never{}}}, diff) == Requirement(Never{})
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
		name  string
		rules []Rule
		diff  string
		want  Requirement
	}{
		{name: "when ParseRequirement with a change only to the files of an unchecked never rule then returns Never", rules: []Rule{Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}, diff: "go.sum\x00", want: Never{}},
		{name: "when ParseRequirement with a change only to the files of a checked never rule then returns Never", rules: []Rule{Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}, diff: "go.sum\x00", want: Never{}},
		{name: "when ParseRequirement with no changed file then returns Always", rules: []Rule{Unchecked{HumanReview: Never{}}}, diff: "", want: Always{}},
		{name: "when ParseRequirement with a changed file no rule concerns then returns Always", rules: []Rule{Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}, diff: "go.sum\x00greeting.go\x00", want: Always{}},
		{name: "when ParseRequirement with no rule then returns Always", rules: nil, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with a never rule and an always rule on one file then returns Always", rules: []Rule{Unchecked{HumanReview: Never{}}, Checked{Check: "lockfile", HumanReview: Always{}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with an always rule named before a never rule then returns Always", rules: []Rule{Unchecked{HumanReview: Always{}}, Unchecked{HumanReview: Never{}}}, diff: "go.sum\x00", want: Always{}},
		{name: "when ParseRequirement with an always rule on another file beside a never rule then returns Never", rules: []Rule{Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, HumanReview: Always{}}, Unchecked{HumanReview: Never{}}}, diff: "go.sum\x00", want: Never{}},
		{name: "when ParseRequirement with two never rules on two files then returns Never", rules: []Rule{Unchecked{Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.mod$`)}, HumanReview: Never{}}, Checked{Check: "dependency-bump", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}, diff: "go.mod\x00go.sum\x00", want: Never{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseRequirement(tt.rules, tt.diff)

			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
