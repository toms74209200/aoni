package change

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

//sumtype:decl
type Requirement interface{ requirement() }

type Always struct{}

type Waived struct {
	Rules []string
}

func (Always) requirement() {}
func (Waived) requirement() {}

//sumtype:decl
type Demand interface{ demand() }

type Agreed struct{}

type Never struct{}

func (Always) demand() {}
func (Agreed) demand() {}
func (Never) demand()  {}

type concern struct {
	rule        string
	paths       []*regexp.Regexp
	humanReview Demand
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
	Err  error
}

func (ByPaths) ruling() {}
func (ByCheck) ruling() {}
func (Unrun) ruling()   {}

//sumtype:decl
type Attempt interface{ attempt() }

type Unrunnable struct {
	Err error
}

func (Exited) attempt()     {}
func (Unrunnable) attempt() {}

func ParseAttempt(exited Exited, err error) Attempt {
	if err != nil {
		return Unrunnable{Err: err}
	}
	return exited
}

func ParseRulings(checks []Check, rules []Rule, checked map[string]Attempt, judged map[string]Attempt) []Ruling {
	named := map[string]Check{}
	for _, check := range checks {
		named[check.Name] = check
	}
	rulings := make([]Ruling, 0, len(rules))
	for _, r := range rules {
		switch rule := r.(type) {
		case Unchecked:
			rulings = append(rulings, ByPaths{Rule: rule})
		case Checked:
			rulings = append(rulings, parseRuling(rule, named, checked, judged))
		}
	}
	return rulings
}

func parseRuling(rule Checked, named map[string]Check, checked map[string]Attempt, judged map[string]Attempt) Ruling {
	check, configured := named[rule.Check]
	if !configured {
		return Unrun{Rule: rule, Err: fmt.Errorf("the check %q is not configured", rule.Check)}
	}
	needs := slices.Clone(check.Needs)
	for len(needs) > 0 {
		exited, ran := checked[needs[0]].(Exited)
		if !ran || (ByDefault{}).exit().judgment(exited.Code) != Judgment(Passes{}) {
			return Unrun{Rule: rule, Err: fmt.Errorf("the check %q needs the check %q, which did not pass", rule.Check, needs[0])}
		}
		needs = append(needs[1:], named[needs[0]].Needs...)
	}
	switch attempt := checked[rule.Check].(type) {
	case Unrunnable:
		return Unrun{Rule: rule, Err: fmt.Errorf("cannot run the check %q: %w", rule.Check, attempt.Err)}
	case Exited:
		switch j := rule.Judge.(type) {
		case ByCommand:
			switch verdict := judged[j.Rule].(type) {
			case Unrunnable:
				return Unrun{Rule: rule, Err: fmt.Errorf("cannot run the judge after the check %q: %w", rule.Check, verdict.Err)}
			case Exited:
				return ByCheck{Rule: rule, Exited: verdict}
			}
		case ByExit, ByDefault:
			return ByCheck{Rule: rule, Exited: attempt}
		}
	}
	return Unrun{Rule: rule, Err: fmt.Errorf("the check %q did not run", rule.Check)}
}

func ParseRequirement(rulings []Ruling, diff string, skip Skip) Requirement {
	changed := strings.FieldsFunc(diff, func(r rune) bool { return r == 0 })
	if len(changed) == 0 {
		return Always{}
	}
	concerns := []concern{}
	for _, r := range rulings {
		switch ruling := r.(type) {
		case ByPaths:
			concerns = append(concerns, concern{rule: ruling.Rule.Name, paths: ruling.Rule.Paths, humanReview: ruling.Rule.HumanReview})
		case ByCheck:
			switch ruling.Rule.Judge.exit().judgment(ruling.Exited.Code).(type) {
			case Applies:
				concerns = append(concerns, concern{rule: ruling.Rule.Name, paths: ruling.Rule.Paths, humanReview: ruling.Rule.HumanReview})
			case WorkflowFailure:
				concerns = append(concerns, concern{paths: ruling.Rule.Paths, humanReview: Always{}})
			case Passes, NotApplies, TaskFailure, Charges:
			}
		case Unrun:
			concerns = append(concerns, concern{paths: ruling.Rule.Paths, humanReview: Always{}})
		}
	}
	named := []string{}
	for _, path := range changed {
		concerned := false
		for _, c := range concerns {
			if len(c.paths) > 0 && !slices.ContainsFunc(c.paths, func(pattern *regexp.Regexp) bool { return pattern.MatchString(path) }) {
				continue
			}
			switch c.humanReview.(type) {
			case Always:
				return Always{}
			case Agreed:
				switch skip.(type) {
				case Unskipped:
					return Always{}
				case Skipped:
					concerned, named = true, append(named, c.rule)
				}
			case Never:
				concerned, named = true, append(named, c.rule)
			}
		}
		if !concerned || strings.HasPrefix(path, ".shampoo/") || strings.HasPrefix(path, ".github/") {
			return Always{}
		}
	}
	slices.Sort(named)
	return Waived{Rules: slices.Compact(named)}
}
