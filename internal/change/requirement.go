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

type concern struct {
	paths       []*regexp.Regexp
	humanReview Requirement
}

//sumtype:decl
type Ruling interface{ ruling() }

type ByPaths struct {
	Rule Unchecked
}

type ByCheck struct {
	Rule   Checked
	Exited Exited
}

type Unrun struct {
	Rule Checked
}

func (ByPaths) ruling() {}
func (ByCheck) ruling() {}
func (Unrun) ruling()   {}

func ParseRequirement(rulings []Ruling, diff string) Requirement {
	changed := strings.FieldsFunc(diff, func(r rune) bool { return r == 0 })
	if len(changed) == 0 {
		return Always{}
	}
	concerns := []concern{}
	for _, r := range rulings {
		switch ruling := r.(type) {
		case ByPaths:
			concerns = append(concerns, concern{paths: ruling.Rule.Paths, humanReview: ruling.Rule.HumanReview})
		case ByCheck:
			switch ruling.Rule.Judge.exit().judgment(ruling.Exited.Code).(type) {
			case Applies:
				concerns = append(concerns, concern{paths: ruling.Rule.Paths, humanReview: ruling.Rule.HumanReview})
			case WorkflowFailure:
				concerns = append(concerns, concern{paths: ruling.Rule.Paths, humanReview: Always{}})
			case Passes, NotApplies, TaskFailure, Charges:
			}
		case Unrun:
			concerns = append(concerns, concern{paths: ruling.Rule.Paths, humanReview: Always{}})
		}
	}
	for _, path := range changed {
		concerned := false
		for _, c := range concerns {
			if len(c.paths) > 0 && !slices.ContainsFunc(c.paths, func(pattern *regexp.Regexp) bool { return pattern.MatchString(path) }) {
				continue
			}
			switch c.humanReview.(type) {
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
