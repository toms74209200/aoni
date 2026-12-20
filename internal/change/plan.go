package change

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

type Step struct {
	Check      Check
	Judges     []Judge
	Exceptions []RuleExceptions
}

type RuleExceptions struct {
	Rule       string
	Exceptions ExceptionsFile
}

func ParsePlan(checks []Check, rules []Rule, transition Transition, diff string, costed func() (CostCheck, error)) ([]Step, error) {
	changed := strings.FieldsFunc(diff, func(r rune) bool { return r == 0 })
	judges := map[string][]Judge{}
	excepted := map[string][]RuleExceptions{}
	pointed := map[string]bool{}
	for _, r := range rules {
		switch rule := r.(type) {
		case Checked:
			pointed[rule.Check] = true
			covered := len(rule.Paths) == 0 && len(changed) > 0 || slices.ContainsFunc(changed, func(path string) bool {
				return slices.ContainsFunc(rule.Paths, func(pattern *regexp.Regexp) bool { return pattern.MatchString(path) })
			})
			if covered && slices.Contains(rule.Transitions, transition) {
				judges[rule.Check] = append(judges[rule.Check], rule.Judge)
				switch e := rule.Exceptions.(type) {
				case ExceptionsFile:
					excepted[rule.Check] = append(excepted[rule.Check], RuleExceptions{Rule: rule.Name, Exceptions: e})
				case Unexcepted:
				}
			}
		case Unchecked:
		}
	}
	unruled := map[Transition][]Judge{OnTask: {ByDefault{}}}[transition]
	unpointed := slices.DeleteFunc(slices.Clone(checks), func(check Check) bool { return pointed[check.Name] })
	if len(unruled) > 0 && len(unpointed) > 0 {
		cost, err := costed()
		if err != nil {
			return nil, err
		}
		for _, check := range unpointed {
			switch c := cost.(type) {
			case CostedBy:
				if c.Check.Name == check.Name {
					continue
				}
			case Uncosted:
			}
			judges[check.Name] = unruled
		}
	}
	steps, err := orderSteps(checks, judges)
	for i := range steps {
		steps[i].Exceptions = excepted[steps[i].Check.Name]
	}
	return steps, err
}

func ParseReviewPlan(checks []Check, rules []Rule) ([]Step, error) {
	judges := map[string][]Judge{}
	for _, r := range rules {
		switch rule := r.(type) {
		case Checked:
			judges[rule.Check] = append(judges[rule.Check], rule.Judge)
		case Unchecked:
		}
	}
	return orderSteps(checks, judges)
}

func orderSteps(checks []Check, judges map[string][]Judge) ([]Step, error) {
	named := map[string]Check{}
	wanted := []string{}
	for _, check := range checks {
		named[check.Name] = check
		if len(judges[check.Name]) > 0 {
			wanted = append(wanted, check.Name)
		}
	}
	running := map[string]bool{}
	for len(wanted) > 0 {
		name := wanted[0]
		wanted = wanted[1:]
		if running[name] {
			continue
		}
		running[name] = true
		for _, need := range named[name].Needs {
			if _, configured := named[need]; !configured {
				return nil, fmt.Errorf("the check %q needs the check %q, which is not configured", name, need)
			}
			wanted = append(wanted, need)
		}
	}
	steps := []Step{}
	placed := map[string]bool{}
	for len(placed) < len(running) {
		before := len(placed)
		for _, check := range checks {
			if running[check.Name] && !placed[check.Name] && !slices.ContainsFunc(check.Needs, func(need string) bool { return !placed[need] }) {
				steps = append(steps, Step{Check: check, Judges: judges[check.Name]})
				placed[check.Name] = true
			}
		}
		if len(placed) == before {
			waiting := []string{}
			for _, check := range checks {
				if running[check.Name] && !placed[check.Name] {
					waiting = append(waiting, fmt.Sprintf("%q", check.Name))
				}
			}
			return nil, fmt.Errorf("the checks %s need each other in a cycle", strings.Join(waiting, ", "))
		}
	}
	return steps, nil
}
