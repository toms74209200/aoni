package change

import (
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/BurntSushi/toml"
)

type RuleFile struct {
	Name    string
	Content []byte
}

//sumtype:decl
type Judgment interface{ judgment() }

type Passes struct{}

type Applies struct{}

type NotApplies struct{}

type TaskFailure struct{}

type WorkflowFailure struct{}

func (Passes) judgment()          {}
func (Applies) judgment()         {}
func (NotApplies) judgment()      {}
func (TaskFailure) judgment()     {}
func (WorkflowFailure) judgment() {}

type Judge struct {
	Codes map[int]Judgment
	Other Judgment
}

type Rule struct {
	Name  string
	Check string
	Judge Judge
}

func ParseRules(files []RuleFile) ([]Rule, error) {
	judgments := map[string]Judgment{"applies": Applies{}, "not-applies": NotApplies{}, "workflow-failure": WorkflowFailure{}}
	rules := make([]Rule, 0, len(files))
	for _, file := range files {
		var fields struct {
			Check string `toml:"check"`
			Judge struct {
				Exit map[string]string `toml:"exit"`
			} `toml:"judge"`
		}
		if _, err := toml.Decode(string(file.Content), &fields); err != nil {
			return nil, fmt.Errorf("the configuration of the rule %q is not TOML in the shape of a rule: %w", file.Name, err)
		}
		if fields.Check == "" {
			return nil, fmt.Errorf("the configuration of the rule %q has no check, or an empty one", file.Name)
		}
		judge := Judge{Codes: map[int]Judgment{}}
		for _, key := range slices.Sorted(maps.Keys(fields.Judge.Exit)) {
			judgment, known := judgments[fields.Judge.Exit[key]]
			if !known {
				return nil, fmt.Errorf("the judge of the rule %q maps the exit %s to %q, which is none of applies, not-applies and workflow-failure", file.Name, key, fields.Judge.Exit[key])
			}
			if key == "other" {
				judge.Other = judgment
				continue
			}
			code, err := strconv.Atoi(key)
			if err != nil {
				return nil, fmt.Errorf("the judge of the rule %q maps %q, which is neither an exit code nor other", file.Name, key)
			}
			judge.Codes[code] = judgment
		}
		if judge.Other == nil {
			return nil, fmt.Errorf("the judge of the rule %q maps no other exit", file.Name)
		}
		rules = append(rules, Rule{Name: file.Name, Check: fields.Check, Judge: judge})
	}
	return rules, nil
}
