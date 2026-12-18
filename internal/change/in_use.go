package change

import (
	"errors"
	"fmt"
	"slices"

	"github.com/BurntSushi/toml"
)

type InUse struct {
	severities []Severity
}

//sumtype:decl
type Grading interface {
	grading()
}

type Ungraded struct{}

type Graded struct {
	severities []said
}

func (Ungraded) grading() {}
func (Graded) grading()   {}

var severities = []Severity{
	{Severity: "must", Fields: []string{"policy", "at", "evidence", "fix"}, meaning: "the change breaks a policy. `at` lists where in the change: lines of a file, {\"file\": \"<path>\", \"line\": <n>} (with \"side\": \"old\" for a removed line), or commits, {\"commit\": \"<sha>\"} (with \"body-line\": <n> for a line of its body). What lies outside the change is not a must finding, unless the change causes it: then `caused_by` lists the locations in the change that cause it, like those of `at`"},
	{Severity: "task", Fields: []string{"title", "cases"}, meaning: "a case outside what makes the task done"},
	{Severity: "imo", Fields: []string{"alternative", "tradeoff"}, meaning: "another design"},
	{Severity: "nit", Fields: []string{"fix"}, meaning: "wording or layout"},
}

func ParseInUse(settings []byte) (InUse, error) {
	var fields struct {
		StateMachine struct {
			Review struct {
				Severities any `toml:"severities"`
			} `toml:"review"`
		} `toml:"state-machine"`
	}
	every := make([]any, 0, len(severities))
	for _, severity := range severities {
		every = append(every, severity.Severity)
	}
	fields.StateMachine.Review.Severities = every
	if _, err := toml.Decode(string(settings), &fields); err != nil {
		return InUse{}, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review] a table: %w", err)
	}
	items, array := fields.StateMachine.Review.Severities.([]any)
	if !array {
		return InUse{}, errors.New("[state-machine.review] severities of .shampoo/settings.toml is not an array")
	}
	names := make([]string, 0, len(items))
	for _, item := range items {
		name, known := item.(string)
		if !known || !slices.ContainsFunc(severities, func(s Severity) bool { return s.Severity == name }) {
			return InUse{}, fmt.Errorf("[state-machine.review] severities of .shampoo/settings.toml holds %v, none of %v", item, every)
		}
		if slices.Contains(names, name) {
			return InUse{}, fmt.Errorf("[state-machine.review] severities of .shampoo/settings.toml holds %s more than once", name)
		}
		names = append(names, name)
	}
	if !slices.Contains(names, "must") {
		return InUse{}, errors.New("[state-machine.review] severities of .shampoo/settings.toml does not hold must")
	}
	return InUse{severities: slices.DeleteFunc(slices.Clone(severities), func(s Severity) bool { return !slices.Contains(names, s.Severity) })}, nil
}

func (u InUse) Judge(graded Graded) Violations {
	names := make([]string, 0, len(u.severities))
	for _, s := range u.severities {
		names = append(names, s.Severity)
	}
	var violations Violations
	for _, severity := range graded.severities {
		if !slices.Contains(names, string(severity.word)) {
			violations = append(violations, violation{order: severity.order, err: fmt.Errorf("%s %q is not in use; give one of the severities in use %q of [state-machine.review] of .shampoo/settings.toml", severity.path, severity.word, names)})
		}
	}
	return violations
}
