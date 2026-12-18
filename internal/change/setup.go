package change

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/BurntSushi/toml"
)

type RecommendedRule struct {
	ID          string
	statement   string
	transitions []string
}

type RecommendedCheck struct {
	Rule    RecommendedRule
	Command Command
	Size    TestSize
	Paths   []string
}

type Setup struct {
	Checks []RecommendedCheck
}

var recommendedRules = map[string]struct {
	statement   string
	transitions []string
}{
	"lint":           {statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}},
	"small-tests":    {statement: "Every small test passes.", transitions: []string{"edit", "task", "pr"}},
	"coverage":       {statement: "Small-test coverage is at least the project's threshold.", transitions: []string{"task", "pr"}},
	"commit-message": {statement: "Every commit message follows the project's format.", transitions: []string{"pr"}},
}

func ParseSetup(input []byte) (Setup, error) {
	var fields struct {
		Checks map[string]struct {
			Command string   `json:"command"`
			Size    *string  `json:"size"`
			Paths   []string `json:"paths"`
		} `json:"checks"`
	}
	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&fields)
	if errors.Is(err, io.EOF) {
		return Setup{}, nil
	}
	if err != nil {
		return Setup{}, fmt.Errorf(`the input of init is not one JSON object {"checks": {"<rule>": {"command", "size", "paths"}}}: %w`, err)
	}
	if decoder.Decode(&json.RawMessage{}) != io.EOF {
		return Setup{}, errors.New(`the input of init holds more than one JSON object {"checks": {"<rule>": {"command", "size", "paths"}}}`)
	}
	setup := Setup{}
	for _, id := range slices.Sorted(maps.Keys(fields.Checks)) {
		given := fields.Checks[id]
		rule, recommended := recommendedRules[id]
		if !recommended {
			return Setup{}, fmt.Errorf("the input of init gives a check to %q, which is not a recommended rule: %q", id, slices.Sorted(maps.Keys(recommendedRules)))
		}
		if given.Command == "" {
			return Setup{}, fmt.Errorf("the input of init gives the rule %q a check with no command, or an empty one", id)
		}
		size := TestSize(Small{})
		if given.Size != nil {
			sized, known := testSizeWords[*given.Size]
			if !known {
				return Setup{}, fmt.Errorf("the input of init gives the check of the rule %q the size %q, which is not small, medium or large", id, *given.Size)
			}
			size = sized
		}
		setup.Checks = append(setup.Checks, RecommendedCheck{Rule: RecommendedRule{ID: id, statement: rule.statement, transitions: rule.transitions}, Command: Command(given.Command), Size: size, Paths: given.Paths})
	}
	return setup, nil
}

func (s Setup) Settings() ([]Setting, error) {
	settings := []Setting{}
	for _, policy := range RecommendedPolicies() {
		settings = append(settings, policy)
	}
	for _, check := range s.Checks {
		var rule, command bytes.Buffer
		err := errors.Join(
			toml.NewEncoder(&rule).Encode(struct {
				Rule        string                       `toml:"rule"`
				Check       string                       `toml:"check"`
				Transitions []string                     `toml:"transitions"`
				Paths       []string                     `toml:"paths,omitempty"`
				Judge       map[string]map[string]string `toml:"judge"`
			}{Rule: check.Rule.statement, Check: check.Rule.ID, Transitions: check.Rule.transitions, Paths: check.Paths, Judge: map[string]map[string]string{"exit": {"1": "task-failure", "other": "workflow-failure"}}}),
			toml.NewEncoder(&command).Encode(struct {
				Command Command  `toml:"command"`
				Size    TestSize `toml:"size"`
			}{Command: check.Command, Size: check.Size}),
		)
		if err != nil {
			return nil, fmt.Errorf("cannot write the rule %q and its check as TOML: %w", check.Rule.ID, err)
		}
		settings = append(settings, RuleFile{Name: check.Rule.ID, Content: rule.Bytes()}, CheckFile{Name: check.Rule.ID, Content: command.Bytes()})
	}
	return settings, nil
}
