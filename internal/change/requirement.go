package change

import (
	"regexp"
	"slices"
	"strings"
)

//sumtype:decl
type Requirement interface{ requirement() }

type Always struct{}

type Never struct{}

func (Always) requirement() {}
func (Never) requirement()  {}

func ParseRequirement(rules []Rule, diff string) Requirement {
	changed := strings.FieldsFunc(diff, func(r rune) bool { return r == 0 })
	if len(changed) == 0 {
		return Always{}
	}
	for _, path := range changed {
		concerned := false
		for _, r := range rules {
			var paths []*regexp.Regexp
			var humanReview Requirement
			switch rule := r.(type) {
			case Checked:
				paths, humanReview = rule.Paths, rule.HumanReview
			case Unchecked:
				paths, humanReview = rule.Paths, rule.HumanReview
			}
			if len(paths) > 0 && !slices.ContainsFunc(paths, func(pattern *regexp.Regexp) bool { return pattern.MatchString(path) }) {
				continue
			}
			switch humanReview.(type) {
			case Always:
				return Always{}
			case Never:
				concerned = true
			}
		}
		if !concerned || strings.HasPrefix(path, ".shampoo/") || strings.HasPrefix(path, ".github/") {
			return Always{}
		}
	}
	return Never{}
}
