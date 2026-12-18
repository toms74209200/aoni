package change

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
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

var tomlBasicString = strings.NewReplacer(
	"\"", `\"`, "\\", `\\`,
	"\x00", `\u0000`, "\x01", `\u0001`, "\x02", `\u0002`, "\x03", `\u0003`,
	"\x04", `\u0004`, "\x05", `\u0005`, "\x06", `\u0006`, "\x07", `\u0007`,
	"\b", `\b`, "\t", `\t`, "\n", `\n`, "\x0b", `\u000b`,
	"\f", `\f`, "\r", `\r`, "\x0e", `\u000e`, "\x0f", `\u000f`,
	"\x10", `\u0010`, "\x11", `\u0011`, "\x12", `\u0012`, "\x13", `\u0013`,
	"\x14", `\u0014`, "\x15", `\u0015`, "\x16", `\u0016`, "\x17", `\u0017`,
	"\x18", `\u0018`, "\x19", `\u0019`, "\x1a", `\u001a`, "\x1b", `\u001b`,
	"\x1c", `\u001c`, "\x1d", `\u001d`, "\x1e", `\u001e`, "\x1f", `\u001f`,
	"\x7f", `\u007f`,
)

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

func (s Setup) Settings() []Setting {
	settings := []Setting{}
	for _, policy := range RecommendedPolicies() {
		settings = append(settings, policy)
	}
	for _, check := range s.Checks {
		transitions := []string{}
		for _, transition := range check.Rule.transitions {
			transitions = append(transitions, `"`+tomlBasicString.Replace(transition)+`"`)
		}
		paths := ""
		if len(check.Paths) > 0 {
			quoted := []string{}
			for _, path := range check.Paths {
				quoted = append(quoted, `"`+tomlBasicString.Replace(path)+`"`)
			}
			paths = "paths = [" + strings.Join(quoted, ", ") + "]\n"
		}
		rule := fmt.Sprintf("rule = \"%s\"\ncheck = \"%s\"\ntransitions = [%s]\n%s\n[judge]\n  [judge.exit]\n    1 = \"task-failure\"\n    other = \"workflow-failure\"\n",
			tomlBasicString.Replace(check.Rule.statement), tomlBasicString.Replace(check.Rule.ID), strings.Join(transitions, ", "), paths)
		command := fmt.Sprintf("command = \"%s\"\nsize = \"%s\"\n", tomlBasicString.Replace(string(check.Command)), check.Size.word())
		settings = append(settings, RuleFile{Name: check.Rule.ID, Content: []byte(rule)}, CheckFile{Name: check.Rule.ID, Content: []byte(command)})
	}
	return settings
}
