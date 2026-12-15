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

type Never struct{}

func (Always) requirement() {}
func (Never) requirement()  {}

func ParseRequirement(checks []Check, rules []Rule, diff string, run func(Command) (Exited, error)) (Requirement, error) {
	changed := strings.FieldsFunc(diff, func(r rune) bool { return r == 0 })
	if len(changed) == 0 {
		return Always{}, nil
	}
	commands := map[string]Command{}
	for _, check := range checks {
		commands[check.Name] = check.Command
	}
	concerning := map[string][]Checked{}
	for _, r := range rules {
		switch rule := r.(type) {
		case Checked:
			_, configured := commands[rule.Check]
			for _, path := range changed {
				if configured && (len(rule.Paths) == 0 || slices.ContainsFunc(rule.Paths, func(pattern *regexp.Regexp) bool { return pattern.MatchString(path) })) {
					concerning[path] = append(concerning[path], rule)
				}
			}
		case Unchecked:
		}
	}
	for _, path := range changed {
		skippable := slices.ContainsFunc(concerning[path], func(rule Checked) bool {
			_, never := rule.HumanReview.(Never)
			return never
		})
		if !skippable || strings.HasPrefix(path, ".shampoo/") || strings.HasPrefix(path, ".github/") {
			return Always{}, nil
		}
	}
	exits := map[Command]Exited{}
	exited := func(command Command) (Exited, error) {
		if _, ran := exits[command]; !ran {
			result, err := run(command)
			if err != nil {
				return Exited{}, err
			}
			exits[command] = result
		}
		return exits[command], nil
	}
	for _, path := range changed {
		requirement := Requirement(Always{})
		for _, rule := range concerning[path] {
			steps, err := parseSteps(checks, map[string][]Judge{rule.Check: {rule.Judge}})
			if err != nil {
				return nil, err
			}
			for _, step := range steps {
				verdict, err := exited(step.Check.Command)
				if err != nil {
					return nil, fmt.Errorf("cannot run the check %q: %w", step.Check.Name, err)
				}
				for _, judge := range step.Judges {
					var exit Exit
					switch j := judge.(type) {
					case ByDefault:
						continue
					case ByExit:
						exit = j.Exit
					case ByCommand:
						exit = j.Exit
						verdict, err = exited(j.Command)
						if err != nil {
							return nil, fmt.Errorf("cannot run the judge of the rule %q: %w", j.Rule, err)
						}
					}
					judgment, mapped := exit.Codes[verdict.Code]
					if !mapped {
						judgment = exit.Other
					}
					if _, applies := judgment.(Applies); applies {
						switch rule.HumanReview.(type) {
						case Always:
							return Always{}, nil
						case Never:
							requirement = Never{}
						}
					}
				}
			}
		}
		if _, always := requirement.(Always); always {
			return Always{}, nil
		}
	}
	return Never{}, nil
}
