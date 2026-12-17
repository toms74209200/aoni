package change

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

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

type Charges struct{}

func (Passes) judgment()          {}
func (Applies) judgment()         {}
func (NotApplies) judgment()      {}
func (TaskFailure) judgment()     {}
func (WorkflowFailure) judgment() {}
func (Charges) judgment()         {}

type Exit struct {
	Codes map[int]Judgment
	Other Judgment
}

//sumtype:decl
type Judge interface{ exit() Exit }

type ByDefault struct{}

type ByExit struct {
	Rule string
	Exit Exit
}

type ByCommand struct {
	Rule    string
	Command Command
	Exit    Exit
}

func (ByDefault) exit() Exit {
	return Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}
}

func (j ByExit) exit() Exit {
	return j.Exit
}

func (j ByCommand) exit() Exit {
	return j.Exit
}

func (e Exit) judgment(code int) Judgment {
	judgment, mapped := e.Codes[code]
	if !mapped {
		return e.Other
	}
	return judgment
}

type Transition string

const (
	OnEdit      Transition = "edit"
	OnTask      Transition = "task"
	OnPR        Transition = "pr"
	OnMilestone Transition = "milestone"
)

//sumtype:decl
type Rule interface{ rule() }

type Checked struct {
	Name        string
	Check       string
	Transitions []Transition
	Paths       []*regexp.Regexp
	Judge       Judge
	HumanReview Demand
	AtTask      RuleCounting
	AtEdit      RuleCounting
	Exceptions  Exceptions
}

type Unchecked struct {
	Name        string
	Paths       []*regexp.Regexp
	HumanReview Demand
}

func (Checked) rule()   {}
func (Unchecked) rule() {}

func ParseRules(files []RuleFile) ([]Rule, error) {
	requirements := map[string]Demand{"always": Always{}, "agreed": Agreed{}, "never": Never{}}
	judgments := map[string]Judgment{"applies": Applies{}, "not-applies": NotApplies{}, "task-failure": TaskFailure{}, "workflow-failure": WorkflowFailure{}, "budget": Charges{}}
	transitions := []Transition{OnEdit, OnTask, OnPR, OnMilestone}
	rules := make([]Rule, 0, len(files))
	for _, file := range files {
		var fields struct {
			Check       string   `toml:"check"`
			Transitions []string `toml:"transitions"`
			Paths       []string `toml:"paths"`
			HumanReview string   `toml:"human_review"`
			Budget      any      `toml:"budget"`
			Stop        any      `toml:"stop"`
			Exceptions  any      `toml:"exceptions"`
			Judge       struct {
				Command string            `toml:"command"`
				Exit    map[string]string `toml:"exit"`
			} `toml:"judge"`
		}
		meta, err := toml.Decode(string(file.Content), &fields)
		if err != nil {
			return nil, fmt.Errorf("the configuration of the rule %q is not TOML in the shape of a rule: %w", file.Name, err)
		}
		humanReview := Demand(Always{})
		if meta.IsDefined("human_review") {
			requirement, known := requirements[fields.HumanReview]
			if !known {
				return nil, fmt.Errorf("the rule %q has the human_review %q, which is none of always, agreed and never", file.Name, fields.HumanReview)
			}
			humanReview = requirement
		}
		var paths []*regexp.Regexp
		for _, glob := range fields.Paths {
			if glob == "" || strings.ContainsAny(glob, "[]!+") {
				return nil, fmt.Errorf("the rule %q has the path %q, which is empty or holds one of [, ], ! and +", file.Name, glob)
			}
			var expression strings.Builder
			for i := 0; i < len(glob); i++ {
				switch {
				case strings.HasPrefix(glob[i:], "**"):
					expression.WriteString(".*")
					i++
				case glob[i] == '*':
					expression.WriteString("[^/]*")
				case glob[i] == '?':
					expression.WriteString("[^/]?")
				default:
					expression.WriteString(regexp.QuoteMeta(glob[i : i+1]))
				}
			}
			paths = append(paths, regexp.MustCompile("^"+expression.String()+"$"))
		}
		if meta.IsDefined("unchecked") {
			rules = append(rules, Unchecked{Name: file.Name, Paths: paths, HumanReview: humanReview})
			continue
		}
		if fields.Check == "" {
			return nil, fmt.Errorf("the configuration of the rule %q has no check, or an empty one", file.Name)
		}
		rule := Checked{Name: file.Name, Check: fields.Check, Transitions: transitions, Paths: paths, HumanReview: humanReview}
		if meta.IsDefined("transitions") {
			rule.Transitions = make([]Transition, 0, len(fields.Transitions))
		}
		for _, name := range fields.Transitions {
			if !slices.Contains(transitions, Transition(name)) {
				return nil, fmt.Errorf("the rule %q guards %q, which is none of edit, task, pr and milestone", file.Name, name)
			}
			rule.Transitions = append(rule.Transitions, Transition(name))
		}
		limits := map[string]any{}
		for key, value := range map[string]any{"budget": fields.Budget, "stop": fields.Stop, "exceptions": fields.Exceptions} {
			if meta.IsDefined(key) {
				limits[key] = value
			}
		}
		rule.AtTask, rule.AtEdit, err = parseCounting(file.Name, rule.Transitions, limits)
		if err != nil {
			return nil, err
		}
		rule.Exceptions, err = parseExceptions(file.Name, limits)
		if err != nil {
			return nil, err
		}
		exit := Exit{Codes: map[int]Judgment{0: Passes{}}}
		for _, key := range slices.Sorted(maps.Keys(fields.Judge.Exit)) {
			judgment, known := judgments[fields.Judge.Exit[key]]
			if !known {
				return nil, fmt.Errorf("the judge of the rule %q maps the exit %s to %q, which is none of applies, not-applies, task-failure, workflow-failure and budget", file.Name, key, fields.Judge.Exit[key])
			}
			if key == "other" {
				exit.Other = judgment
				continue
			}
			code, err := strconv.Atoi(key)
			if err != nil {
				return nil, fmt.Errorf("the judge of the rule %q maps %q, which is neither an exit code nor other", file.Name, key)
			}
			exit.Codes[code] = judgment
		}
		if exit.Other == nil {
			return nil, fmt.Errorf("the judge of the rule %q maps no other exit", file.Name)
		}
		rule.Judge = ByExit{Rule: file.Name, Exit: exit}
		if meta.IsDefined("judge", "command") {
			if fields.Judge.Command == "" {
				return nil, fmt.Errorf("the judge of the rule %q has an empty command", file.Name)
			}
			rule.Judge = ByCommand{Rule: file.Name, Command: Command(fields.Judge.Command), Exit: exit}
		}
		rules = append(rules, rule)
	}
	return rules, nil
}
